package audio

import (
	"errors"
	"fmt"
	"net/url"
	"path"
)

type AudioManager struct {
	baseURL string
}

func NewAudioManager(port int) (*AudioManager, error) {
	return NewAudioManagerWithIP(port, GetLocalIP)
}

// NewAudioManagerWithIP constructs an AudioManager with an injectable
// local-IP lookup, so tests can avoid depending on the host network.
func NewAudioManagerWithIP(port int, ipLookup func() (string, error)) (*AudioManager, error) {
	ip, err := ipLookup()
	if err != nil {
		return nil, fmt.Errorf("getting local IP: %w", err)
	}

	return &AudioManager{
		baseURL: fmt.Sprintf("http://%s:%d/audio", ip, port),
	}, nil
}

func (a *AudioManager) GetAudioURL(filename string) (string, error) {
	filename = path.Base(filename)

	if filename == "." || filename == "/" {
		return "", errors.New("invalid audio filename")
	}

	return a.baseURL + "/" + url.PathEscape(filename), nil
}
