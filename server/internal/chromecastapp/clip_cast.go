package chromecastapp

import (
	"context"
	"errors"
)

// clipCast is the cast-side behaviour behind the calendar clip cast: it
// resolves the paired device and plays the finished clip on it. The
// service depends on this interface instead of the concrete adapter so
// API tests run without hardware; the production backend dials the
// device and loads the clip through the chromecast adapter — the
// connect-and-load pattern the board cast uses.
type clipCast interface {
	// CastClip plays videoURL on the paired device and returns the
	// targeted device's ID for the caller's answer.
	CastClip(ctx context.Context, videoURL string) (string, error)
}

// CastVideo plays a finished clip on the paired Chromecast device and
// returns the targeted device's ID. The cast goes through the injected
// clip-cast backend; the production backend connects to the device and
// loads the clip, so a clip cast never double-encodes or stalls a
// session.
func (s *ChromecastService) CastVideo(
	ctx context.Context,
	videoURL string,
) (string, error) {
	s.mu.Lock()
	cast := s.clipCast
	s.mu.Unlock()

	return cast.CastClip(ctx, videoURL)
}

// serviceClipCast casts clips through the chromecast adapter: it dials
// the paired device and loads the clip, mirroring the board cast's
// connect-and-load pattern.
type serviceClipCast struct {
	service *ChromecastService
}

var _ clipCast = serviceClipCast{}

func (c serviceClipCast) CastClip(
	ctx context.Context,
	videoURL string,
) (string, error) {
	s := c.service

	deviceID := s.pairedClipDevice()
	if deviceID == "" {
		return "", errors.New("no Chromecast device is paired")
	}

	client, err := s.connectBoard(ctx, deviceID)
	if err != nil {
		return "", err
	}

	// Client.Close maps to go-chromecast's Close(false): it disconnects
	// without stopping the receiver, so the clip keeps playing after
	// the session ends.
	defer func() { _ = client.Close() }()

	if err := client.LoadVideo(ctx, castURL(videoURL)); err != nil {
		return "", err
	}

	return deviceID, nil
}

// pairedClipDevice resolves the device a clip cast targets: the
// selected device, then the first discovered one — the app only holds a
// server-side selection after a Connect, so a cast before any Connect
// still reaches a discovered device instead of failing.
func (s *ChromecastService) pairedClipDevice() string {
	if deviceID := s.SelectedDevice(); deviceID != "" {
		return deviceID
	}

	if devices := s.Devices(); len(devices) > 0 {
		return devices[0].ID
	}

	return ""
}
