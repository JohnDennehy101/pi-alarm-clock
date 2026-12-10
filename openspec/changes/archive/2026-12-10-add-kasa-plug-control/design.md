# Design

## Context

The server's device integrations follow one shape: a thin client package
under `internal/` wrapping the physical protocol, a service in
`internal/app` holding connection state behind a mutex, an init call in
`services.go` at startup, per-alarm settings validated in `app/alarm.go`,
and an executor step in `alarm_executor.go` that runs the action in a
goroutine and only logs failures. Hue (`internal/hue` + `app/hue.go`) is the
closest analogue and the template for this change. Device APIs live under
`/api/v1/devices/<integration>` in `internal/api/router.go`.

Kasa smart plugs are controlled over the local network with TP-Link's
"legacy" Kasa protocol: discovery by UDP broadcast to port 9999 (the
XOR-obscured JSON payload with no length framing), commands over TCP 9999
(the same XOR with a 4-byte big-endian length prefix). No cloud account is
involved. The user's plugs — an HS100 and an HS110, both on firmware 1.2.6
(2020) — are legacy-only devices: they never gained KLAP, do not listen on
UDP 20002, and answer correctly-formed legacy requests immediately. (An
earlier revision of this design concluded the plug required KLAP; that was
a misdiagnosis — the original hand-rolled probe framed its UDP discovery
payload with the TCP length header, which legacy plugs silently ignore.
Live unicast probes confirmed legacy works on both plugs; see Risks.)

## Goals / Non-Goals

**Goals:**

- A thin Kasa adapter in `server/internal/kasa` (discovery, list plugs,
  switch on/off) delegating to the `cB-Sigma/tplink` library's legacy
  transport.
- Per-alarm plug selection with the same validation style as Hue settings.
- Plug failures isolated: one unreachable plug never blocks the others or
  the alarm's audio/display actions.

**Non-Goals:**

- Bulbs, dimming, brightness ramps, colour — plugs only, on/off only.
- Energy monitoring (the HS110 has an emeter; unused), grouping, or plug
  scheduling outside the alarm flow.
- Turning plugs off when an alarm is dismissed (future change if wanted).
- Tapo or KLAP device support (the library speaks them; unused — current
  plugs are legacy-only).
- Hand-rolling the wire protocol ourselves (see Decisions).

## Decisions

**1. Keep `github.com/cB-Sigma/tplink`; `internal/kasa` is a thin adapter
over its legacy transport.** The library was adopted when the plug was
(mis)believed to require KLAP; it stays now that legacy is confirmed,
because the adapter already exists and is tested, and the library also
implements the legacy protocol correctly — `KasaDiscover` (UDP 9999,
headerless), `KasaConn` (TCP 9999), the XOR codec, and typed
`KasaDevice` helpers (`Sysinfo`, `SetRelay`). The original
no-dependency rationale (a ~200-line protocol) was defensible, but the
hand-rolled client is deleted and was the source of the framing bug that
misled task 1.1; rewriting it would re-take that risk for no gain. The
library is Apache-2.0, pure Go (standard library plus its own small
broadcast helper, no cgo), CI-tested and actively maintained (v0.4.0,
October 2026), with a companion device simulator (`tplink-sim`) that
serves the legacy protocol for offline tests. Its KLAP v1/v2, AES and
TPAP support covers any future plug purchase, where current-generation
Kasa hardware speaks only those. If a local fix is ever needed, the
module vendors under `third_party/` the way `go-chromecast` did.

**2. Discovery: the library's `KasaDiscover`, broadcast to
`255.255.255.255:9999` and the host's interface broadcast address.**
Answers carry the full `system.get_sysinfo` — `deviceId`, `alias`,
`model`, and `relay_state` — so no per-plug session is needed during
discovery. The stable identifier stored in alarm settings is `deviceId`;
the responding IP is kept for commands. On-demand rediscovery mirrors
`POST /api/v1/devices/hue/connect`.

**3. Command transport: per-command TCP connection to `plug:9999` through
the library's `KasaConn` and `KasaDevice` helpers.** No persistent
connection to manage; plugs are touched only at alarm fire and manual
control, so connection setup cost is irrelevant. Switching uses
`system.set_relay_state` with `state: 1|0`.

**4. `KasaSettings` on the alarm struct, mirroring `HueSettings`:**

```go
type KasaSettings struct {
    Enabled  bool     `json:"enabled"`
    PlugIDs  []string `json:"plugIds,omitempty"`
}
```

Validation in `app/alarm.go`: enabled requires at least one non-empty plug
ID (same shape as `validateHueLights`); disabled ignores the list.
Persistence mirrors Hue exactly: two new columns on `alarms`
(`kasa_enabled`, `kasa_plug_ids` with the IDs JSON-encoded like
`hue_light_ids`), wired through the repository's column lists and added
by a golang-migrate migration — not a JSON blob column, so the
repository's explicit-column contract (alarmColumns/scanAlarm order,
INSERT, UPDATE) stays the pattern.

**5. Executor wiring: `StartPlugControl(ctx, alarm)` in
`AlarmExecutor`,** called alongside `StartLighting` and `StartBoardDisplay`.
It switches each selected plug on sequentially, logging per-plug errors and
returning success regardless — matching how per-light Hue errors are
tolerated during wake-up lighting.

**6. API surface, following the Hue pattern:**

- `GET  /api/v1/devices/kasa` — service status
- `POST /api/v1/devices/kasa/connect` — rediscover
- `GET  /api/v1/devices/kasa/plugs` — discovered plugs
- `POST /api/v1/devices/kasa/plugs/on` — switch a plug on (body: plug ID)
- `POST /api/v1/devices/kasa/plugs/off` — switch a plug off

**7. Config: none required.** Hue needs `HUE_API_KEY` because the bridge
enforces auth; legacy Kasa plugs on the LAN accept local commands without
credentials, so no env var is introduced.

## Risks / Trade-offs

- [A malformed protocol probe looks identical to unsupported firmware] →
  Materialized: the original task-1.1 probe framed its UDP discovery
  payload with the TCP length header; plugs ignored it, and the change
  pivoted to KLAP on a false negative. Lesson: before concluding anything
  about firmware, verify with a known-good client (the library's own
  functions) or a unicast probe against the device. Recorded so the next
  integration does not repeat it.
- [Wi-Fi power-saving plugs can sleep through broadcast discovery or ARP
  sweeps entirely] → Observed: the HS100 sometimes does not answer ARP at
  all. Discovery broadcasts more than once inside its window (the library
  re-probes); the connect endpoint gives a manual retry; discovery failure
  surfaces in the status endpoint rather than as an empty plug list.
- [A future plug purchase speaks only KLAP or TPAP] → The library already
  implements them; the adapter would then grow a credentials config and a
  transport switch, not a rewrite.
- [Third-party library goes stale or breaks on a firmware change] →
  Apache-2.0 and pure Go, so it can be vendored under `third_party/` and
  patched locally, the `go-chromecast` precedent; `tplink-sim` keeps unit
  tests running without hardware.
- [UDP broadcast discovery can fail on multi-interface hosts (the dev Mac
  over VPN/bridged networks)] → Discovery tries the interface broadcast
  address as well as `255.255.255.255`; failures surface in the status
  endpoint rather than being silently swallowed.
- [Plug identifiers stored in alarms go stale if a plug is factory-reset]
  → A stale ID fails at fire time, logged per-plug without blocking
  others; the app re-fetches the plug list each time selection is edited.
- [Plugs on a different VLAN than the server are undiscoverable] → Out of
  scope; deployment assumes the Pi and plugs share the LAN (already true for
  Sonos/Chromecast/Hue).

## Migration Plan

The `alarms` table gains two columns via migration `000007_alarm_kasa`
(`kasa_enabled` and `kasa_plug_ids`, both NOT NULL with defaults —
the `000004_alarm_chromecast` precedent), so "no stored alarm changes
shape" applies to requests only, not the schema. The columns are
additive: existing rows keep their defaults (plug control off, empty
list), and rolling the code back while the columns remain is harmless —
the repository enumerates columns explicitly, so older builds neither
write nor read them. No existing request changes shape; the new
endpoints and the `kasa` JSON field on alarm create/update are additive.
Full rollback of the schema is the migration's down file (drop the two
columns).

## Open Questions

- None — live probes confirmed both plug families' sysinfo shapes (HS100
  and HS110, firmware 1.2.6): `deviceId`, `alias`, `model`, `relay_state`
  all present at the top level of `get_sysinfo`.
