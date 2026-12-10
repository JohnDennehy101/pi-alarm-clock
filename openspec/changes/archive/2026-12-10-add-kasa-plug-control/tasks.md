# Tasks

## 1. Kasa client package (`server/internal/kasa`)

> History: the original tasks 1.2–1.4 (hand-rolled XOR codec, UDP-9999
> discovery, TCP-9999 command transport) were implemented and unit-tested,
> but the task-1.1 probe found nothing and the change pivoted to the
> `cB-Sigma/tplink` library on the belief that the plug's firmware
> required KLAP. That was a misdiagnosis: the probe's discovery datagrams
> carried the TCP-style 4-byte length header, which legacy UDP ignores —
> live unicast probes (2026-12-10) confirmed both plugs (HS100 "Christmas
> Lights", HS110 "Bedroom TV") answer legacy 9999 immediately and do not
> answer 20002 at all. The library stays, but its legacy transport
> replaces the KLAP one; no account credentials are involved.

- [x] 1.1 Add a probe command `server/cmd/kasa/probe` that UDP-discovers
      Kasa plugs on the LAN and prints each device's ID, alias, model, IP,
      and relay state. Verify by running `go run ./cmd/kasa/probe` with a
      real plug powered on and seeing it listed — this confirms the user's
      plug firmware still speaks the legacy port-9999 protocol before the
      client is built (stop and report if it does not). **Outcome (as
      reported at the time): no plugs answered; believed to mean the
      firmware dropped legacy. Outcome (corrected 2026-12-10): the probe's
      UDP payload was malformed — the TCP length header does not belong on
      a discovery datagram. The plugs speak legacy; the stop-and-report
      worked as designed but its verdict was wrong.**
- [x] 1.2 Add `github.com/cB-Sigma/tplink` to `server/go.mod` and rework
      `internal/kasa` into a thin adapter over it: keep the package's
      `Plug` struct and discover/switch surface, delete the hand-rolled
      codec, UDP-9999 discovery, and TCP-9999 command client, and remove
      the stray compiled `server/cmd/kasa/probe/probe` binary (gitignored).
      Implemented against the library's KLAP transport (`TapoDiscover` on
      20002, `KLAPClient`) because the plug was then believed to require
      KLAP; task 1.3 switches it to the legacy transport the plugs
      actually speak. Verified with `go build ./...` and unit tests
      against `tplink-sim` (`go test ./internal/kasa/`)
- [x] 1.3 Switch the adapter to the library's legacy transport:
      `KasaDiscover` (UDP 9999 broadcast to `255.255.255.255` and the
      interface broadcast address) for discovery, `KasaConn` (TCP 9999)
      plus the `KasaDevice` helpers for sysinfo and `set_relay_state`;
      drop the KLAP credential fields (`Client.Email`, `Client.Password`)
      and `Plug.Base` (legacy plugs are addressed by IP), since legacy
      needs no account and no session. Verify with `go build ./...` and
      unit tests against a simulated legacy plug (`tplink-sim` serves the
      legacy protocol) (`go test ./internal/kasa/`)
- [x] 1.4 Rework the probe command onto the adapter and verify against
      the real plugs: `go run ./cmd/kasa/probe` with both plugs powered on
      lists each with its ID, alias, model, IP, and relay state (no
      credentials involved). This is the hardware gate before the
      service is built (stop and report if a plug does not answer)

## 2. App service (`server/internal/app/kasa.go`)

- [x] 2.1 Define the client-facing behaviour behind an interface
      (discovery and switching) so the service can be tested without
      hardware; verify the interface compiles against both the real
      adapter and a test fake (`go build ./...`)
- [x] 2.2 Implement `KasaService` mirroring `HueService`: mutex-held
      discovered-plug cache, `Discover(ctx)` (replacing the cache and
      clearing or setting `lastError`), `Status()` (available, connected,
      error), `Plugs()`, and `SwitchOn(ctx, plugID)` / `SwitchOff(ctx,
      plugID)` that fail with a clear error for unknown IDs. Verify with
      service tests using a fake client covering: discovery success,
      discovery failure leaving status unavailable with the error, switch
      on unknown plug returning not-found (`go test ./internal/app/`)

## 3. Alarm settings and executor

- [x] 3.1 Add `KasaSettings` (Enabled bool, PlugIDs []string) to the alarm
      struct and per-alarm validation in `app/alarm.go` shaped like the
      Hue validators: enabled requires at least one non-empty plug ID,
      disabled ignores the list. Verify with table-driven validation tests
      in `internal/app` covering enabled/empty, enabled/with IDs, and
      disabled/with IDs (`go test ./internal/app/`)
- [x] 3.2 Add `StartPlugControl(ctx, alarm)` to `AlarmExecutor`: switch on
      each selected plug sequentially, log per-plug failures, never return
      an error that blocks other alarm actions. Wire it at the same call
      site as `StartLighting`. Verify with executor tests using a fake
      service: all plugs switched when enabled, no interaction when
      disabled, and one failing plug does not prevent the others from
      switching (`go test ./internal/app/`)
- [x] 3.3 Wire the service into `Services` and startup in `services.go`
      following `initHue` (discover at startup, log unavailability without
      exiting). Verify `go build ./...` passes and a manual startup log
      shows discovery attempted
- [x] 3.4 Persist Kasa settings: add migration `000007_alarm_kasa`
      adding `kasa_enabled INTEGER NOT NULL DEFAULT 0 CHECK (kasa_enabled
      IN (0, 1))` and `kasa_plug_ids TEXT NOT NULL DEFAULT '[]'` to the
      alarms table (the `000004_alarm_chromecast` precedent), and wire
      them through `alarm_repository.go` the way the Hue columns are
      wired: `alarmColumns`, `scanAlarm` (keeping the scan order in step
      with the column list), `alarmValues` with the plug IDs JSON-encoded
      like `hue_light_ids`, and the INSERT and UPDATE statements. Verify
      with repository round-trip tests in `internal/database` covering
      enabled/disabled and a plug list surviving save/load
      (`go test ./internal/database/`)

## 4. Device API (`server/internal/api`)

- [x] 4.1 Add handlers and routes mirroring the Hue set:
      `GET /api/v1/devices/kasa` (status), `POST /api/v1/devices/kasa/connect`
      (rediscover), `GET /api/v1/devices/kasa/plugs` (list),
      `POST /api/v1/devices/kasa/plugs/on` and `.../off` (body: plug ID).
      Verify with httptest-based handler tests: status shape, plug list
      from the service, on/off dispatched to the service, and unknown plug
      returning 404 (`go test ./internal/api/`)

## 5. Integration verification

- [x] 5.1 Run `cd server && go build ./... && go test ./...` and confirm
      the whole suite is green
- [x] 5.2 End-to-end on the LAN: start the API, hit the kasa connect and
      plugs endpoints to confirm both real plugs are listed, create a
      one-minute alarm with a plug selected, and observe the plug switch
      on at fire time

## Workflow follow-up

- After implementation, review the diff, then run the archive workflow
  (`openspec-archive-change`) to move this change into `openspec/specs/`.
