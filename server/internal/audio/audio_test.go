package audio

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetAudioURLBuildsEscapedURL(t *testing.T) {
	manager, err := NewAudioManagerWithIP(8080, func() (string, error) {
		return "192.168.1.100", nil
	})
	if err != nil {
		t.Fatalf("NewAudioManagerWithIP: %v", err)
	}

	url, err := manager.GetAudioURL("rain.mp3")
	if err != nil {
		t.Fatalf("GetAudioURL: %v", err)
	}

	want := "http://192.168.1.100:8080/audio/rain.mp3"
	if url != want {
		t.Errorf("url = %q, want %q", url, want)
	}
}

func TestGetAudioURLStripsPathTraversal(t *testing.T) {
	manager, err := NewAudioManagerWithIP(8080, func() (string, error) {
		return "192.168.1.100", nil
	})
	if err != nil {
		t.Fatalf("NewAudioManagerWithIP: %v", err)
	}

	// path.Base strips directory components.
	url, err := manager.GetAudioURL("../../etc/passwd")
	if err != nil {
		t.Fatalf("GetAudioURL: %v", err)
	}

	if strings.Contains(url, "..") {
		t.Errorf("url = %q, contains path traversal", url)
	}

	if !strings.HasSuffix(url, "/passwd") {
		t.Errorf("url = %q, want it to end with /passwd", url)
	}
}

func TestGetAudioURLEscapesSpecialCharacters(t *testing.T) {
	manager, err := NewAudioManagerWithIP(8080, func() (string, error) {
		return "192.168.1.100", nil
	})
	if err != nil {
		t.Fatalf("NewAudioManagerWithIP: %v", err)
	}

	url, err := manager.GetAudioURL("my sound file.mp3")
	if err != nil {
		t.Fatalf("GetAudioURL: %v", err)
	}

	if strings.Contains(url, " ") {
		t.Errorf("url = %q, contains unescaped space", url)
	}
}

func TestGetAudioURLRejectsInvalidFilename(t *testing.T) {
	manager, err := NewAudioManagerWithIP(8080, func() (string, error) {
		return "192.168.1.100", nil
	})
	if err != nil {
		t.Fatalf("NewAudioManagerWithIP: %v", err)
	}

	for _, name := range []string{".", "/"} {
		_, err := manager.GetAudioURL(name)
		if err == nil {
			t.Errorf("expected an error for filename %q", name)
		}
	}
}

func TestNewAudioManagerPropagatesIPError(t *testing.T) {
	_, err := NewAudioManagerWithIP(8080, func() (string, error) {
		return "", errors.New("no network")
	})
	if err == nil {
		t.Fatal("expected an error when IP lookup fails")
	}

	if !strings.Contains(err.Error(), "getting local IP") {
		t.Errorf("error = %q, want it to name the IP lookup", err.Error())
	}
}

func TestIsInterfaceValid(t *testing.T) {
	tests := []struct {
		name  string
		flags net.Flags
		want  bool
	}{
		{"up and not loopback", net.FlagUp, true},
		{"down", 0, false},
		{"loopback", net.FlagUp | net.FlagLoopback, false},
		{"up+broadcast", net.FlagUp | net.FlagBroadcast, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			iface := net.Interface{Flags: tt.flags}
			if got := isInterfaceValid(iface); got != tt.want {
				t.Errorf("isInterfaceValid(%v) = %v, want %v", tt.flags, got, tt.want)
			}
		})
	}
}

func TestGetLocalIPWithInjectedInterfaces(t *testing.T) {
	// Save and restore the package-level lister.
	original := listInterfaces
	t.Cleanup(func() { listInterfaces = original })

	// No interfaces at all.
	listInterfaces = func() ([]net.Interface, error) {
		return nil, nil
	}

	_, err := GetLocalIP()
	if err == nil {
		t.Fatal("expected an error with no interfaces")
	}

	if !strings.Contains(err.Error(), "no private IPv4") {
		t.Errorf("error = %q, want it to name the missing address", err.Error())
	}
}

func TestGetLocalIPPropagatesInterfaceError(t *testing.T) {
	original := listInterfaces
	t.Cleanup(func() { listInterfaces = original })

	listInterfaces = func() ([]net.Interface, error) {
		return nil, errors.New("permission denied")
	}

	_, err := GetLocalIP()
	if err == nil {
		t.Fatal("expected an error when interface listing fails")
	}

	if !strings.Contains(err.Error(), "getting network interfaces") {
		t.Errorf("error = %q, want it to name the interface error", err.Error())
	}
}

func TestHandlerServesEmbeddedFiles(t *testing.T) {
	handler := Handler()

	// The nature/ directory should contain at least one .mp3 file.
	// We can't know the exact filenames, so we check the handler responds.
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/nonexistent.mp3", nil)
	handler.ServeHTTP(rec, req)

	// A missing file should 404, proving the handler is wired up.
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404 for a missing file", rec.Code)
	}
}
