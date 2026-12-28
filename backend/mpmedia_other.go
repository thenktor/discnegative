//go:build (!darwin && !windows && !linux) || ios

package backend

import (
	"errors"
)

type MPMediaHandler struct{}

func (mp *MPMediaHandler) Close() {}

func InitMPMediaHandler(playbackManager *PlaybackManager, artURLLookup func(trackID string) (string, error)) (*MPMediaHandler, error) {
	// MPMediaHandler only supports macOS.
	return nil, errors.New("unsupported platform")
}
