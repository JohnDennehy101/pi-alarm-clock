# Design

## Context

The server exposes every stop and control the app needs: `POST
/api/v1/audio/stop`, sonos group stop/volume/play/radio, hue lights
on/off/brightness, kasa plugs on/off, chromecast display/stop, and the
per-service status and connect endpoints. The app's home feature
(`lib/features/home/`) already renders device status sections and the
next alarm; it is the natural home for the stop control. There is no
services feature module yet. The user decided the app composes the stops
itself — no new server endpoint.

## Goals / Non-Goals

**Goals:**

- One stop control for a firing alarm, composing the existing stops.
- A services screen with manual control, status, and reconnect for
  Sonos, Hue, Kasa, Chromecast, and audio.

**Non-Goals:**

- A server-side composite stop endpoint (decided against; revisit if the
  composed stop proves flaky).
- Board timeline content and calendar management — later change
  (`add-board-and-calendar-management`).
- Alarm editing — the prior change (`complete-alarm-management`).

## Decisions

**1. Stop composes per-service stops, driven by the alarm's own
settings.** The stop control stops what the firing alarm enabled:
Sonos (the alarm's group via the group stop endpoint), Hue lights off,
the alarm's selected Kasa plugs off, Chromecast stop, and audio stop as
the backstop (audio plays through the server's audio service when an
alarm has no Sonos group). Calls run concurrently; each failure is
collected and reported without aborting the rest — mirroring the
server's own per-plug failure isolation. The control is expandable: one
row per service the alarm controls, each row dispatching the same call
the stop-all control makes for that service, so a single service can be
stopped while the others keep running.

**2. Knowing an alarm is firing.** The home screen already computes the
next alarm; the stop control appears when the current time falls inside
any enabled alarm's fire window (time matches and the alarm's actions
are live). The window is conservative: it lasts from fire time until the
longest action duration (audio fade, hue brightness duration, chromecast
display duration) or 30 minutes, whichever the alarm's settings imply.
This is app-side display logic only — no server state is changed.

**3. One services feature module.** `lib/features/services/` follows the
app's established feature layout (domain models, infra API service,
application controller, presentation screens/widgets) and gets a
navigation tab. Per-service sections are independent widgets so a failed
status or control cannot break the others; status polling refreshes when
the screen is visible.

**4. Volume and brightness are acknowledge-based.** Sliders send the
endpoint's PUT and settle to the acknowledged response, not optimistic
local state — the services are shared with other household users, and
optimistic UI lies when someone else changes the speaker.

## Risks / Trade-offs

- [The app cannot know exactly what the server started] → The composed
  stop errs on stopping everything the alarm references, including the
  audio backstop; worst case it stops playback another household member
  started. Accepted given the decision against a server stop endpoint.
- [Alarm fire-window heuristics drift from the scheduler's logic] → The
  window is display-only; the stop control can also be reached from the
  services screen at any time.

## Migration Plan

App-side only; additive screens and a tab. No server, schema, or stored
changes. Rollback is reverting the app.

## Open Questions

- The Sonos group to stop is the alarm's configured group; if that group
  no longer exists (speaker renamed), the stop control falls back to
  audio/stop alone and shows the failure — acceptable unless testing
  reveals a better fallback.
