//go:build (darwin && !ios) || windows || linux

package backend

import (
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/thenktor/discnegative/backend/mediaprovider"
	"github.com/thenktor/discnegative/backend/player"
)

type nowPlayingController interface {
	Set(mygo.NowPlayingInfo)
	SetPlayback(mygo.PlaybackState, time.Duration)
	Clear()
	OnCommand(func(mygo.MediaCommand, time.Duration)) func()
}

type mediaPlaybackManager interface {
	PlaybackStatus() PlaybackStatus
	OnSongChange(func(mediaprovider.MediaItem, *mediaprovider.Track))
	OnRadioMetadataChange(func(string, string, string))
	OnStopped(func())
	OnSeek(func())
	OnPaused(func())
	OnPlaying(func())
	Pause()
	Continue()
	Stop()
	PlayPause()
	SeekNext()
	SeekBackOrPrevious()
	SeekSeconds(float64)
}

// MPMediaHandler connects PlaybackManager to MyGo's native Now Playing module.
type MPMediaHandler struct {
	playbackManager mediaPlaybackManager
	artURLLookup    func(string) (string, error)
	nowPlaying      nowPlayingController
	generation      atomic.Uint64
	closed          atomic.Bool
	commandOff      func()
}

// InitMPMediaHandler creates a macOS media handler backed by mygo.NowPlaying.
func InitMPMediaHandler(playbackManager *PlaybackManager, artURLLookup func(trackID string) (string, error)) (*MPMediaHandler, error) {
	return newMPMediaHandler(playbackManager, artURLLookup, mygo.NowPlaying).init()
}

func newMPMediaHandler(playbackManager mediaPlaybackManager, artURLLookup func(string) (string, error), nowPlaying nowPlayingController) *MPMediaHandler {
	return &MPMediaHandler{
		playbackManager: playbackManager,
		artURLLookup:    artURLLookup,
		nowPlaying:      nowPlaying,
	}
}

func (mp *MPMediaHandler) init() (*MPMediaHandler, error) {
	if mp.playbackManager == nil || mp.nowPlaying == nil {
		return nil, errors.New("media handler is not initialized")
	}
	mp.commandOff = mp.nowPlaying.OnCommand(mp.onCommand)
	mp.playbackManager.OnSongChange(func(item mediaprovider.MediaItem, _ *mediaprovider.Track) {
		mp.updateMetadataAsync(mediaItemMetadata(item))
	})
	mp.playbackManager.OnRadioMetadataChange(func(radioName, title, artist string) {
		meta := &mediaprovider.MediaItemMetadata{
			Type:  mediaprovider.MediaItemTypeRadioStation,
			Album: radioName,
		}
		if title != "" {
			meta.Name = title
			meta.Artists = []string{artist}
		} else {
			meta.Name = radioName
		}
		mp.updateMetadataAsync(meta)
	})
	mp.playbackManager.OnStopped(func() {
		mp.generation.Add(1)
		mp.syncPlayback()
	})
	mp.playbackManager.OnSeek(mp.syncPlayback)
	mp.playbackManager.OnPaused(mp.syncPlayback)
	mp.playbackManager.OnPlaying(mp.syncPlayback)
	return mp, nil
}

// Close unregisters system commands and invalidates pending artwork updates.
func (mp *MPMediaHandler) Close() {
	if mp.closed.Swap(true) {
		return
	}
	mp.generation.Add(1)
	if mp.commandOff != nil {
		mp.commandOff()
		mp.commandOff = nil
	}
	if mp.nowPlaying != nil {
		mp.nowPlaying.Clear()
	}
}

func mediaItemMetadata(item mediaprovider.MediaItem) *mediaprovider.MediaItemMetadata {
	if item == nil {
		return nil
	}
	meta := item.Metadata()
	if station, ok := item.(*mediaprovider.RadioStation); ok && meta.Album == "" {
		meta.Album = station.StationName
	}
	return &meta
}

func (mp *MPMediaHandler) updateMetadataAsync(meta *mediaprovider.MediaItemMetadata) {
	if mp.closed.Load() {
		return
	}
	generation := mp.generation.Add(1)
	go mp.updateMetadata(meta, generation)
}

func (mp *MPMediaHandler) updateMetadata(meta *mediaprovider.MediaItemMetadata, generation uint64) {
	if mp.closed.Load() {
		return
	}
	if meta == nil {
		if generation == mp.generation.Load() {
			mp.nowPlaying.Clear()
		}
		return
	}

	var artwork []byte
	if meta.ID != "" && meta.CoverArtID != "" && mp.artURLLookup != nil {
		artURL, err := mp.artURLLookup(meta.CoverArtID)
		if err == nil {
			artwork, err = readMPMediaArtwork(artURL)
		}
		if err != nil {
			log.Printf("error fetching art for Now Playing: %v", err)
		}
	}
	if mp.closed.Load() || generation != mp.generation.Load() {
		return
	}

	status := mp.playbackManager.PlaybackStatus()
	mp.nowPlaying.Set(mygo.NowPlayingInfo{
		Title:    meta.Name,
		Artist:   strings.Join(meta.Artists, ", "),
		Artists:  append([]string(nil), meta.Artists...),
		Album:    meta.Album,
		Artwork:  artwork,
		Duration: meta.Duration,
		Position: mediaPosition(status.TimePos),
		Rate:     1,
		State:    mygoPlaybackState(status.State),
		Commands: mygoMediaCommands(meta.Duration),
	})
}

func readMPMediaArtwork(rawURL string) ([]byte, error) {
	if rawURL == "" {
		return nil, nil
	}
	path := rawURL
	if strings.HasPrefix(rawURL, "file://") {
		u, err := url.Parse(rawURL)
		if err != nil {
			return nil, err
		}
		if u.Host != "" && u.Host != "localhost" {
			return nil, fmt.Errorf("unsupported artwork host %q", u.Host)
		}
		path = u.Path
		if runtime.GOOS == "windows" && len(path) >= 3 && path[0] == '/' && path[2] == ':' {
			path = path[1:]
		}
	}
	if path == "" {
		return nil, errors.New("empty artwork path")
	}
	return os.ReadFile(filepath.FromSlash(path))
}

func mediaPosition(seconds float64) time.Duration {
	if seconds <= 0 {
		return 0
	}
	return time.Duration(seconds * float64(time.Second))
}

func mygoPlaybackState(state player.State) mygo.PlaybackState {
	switch state {
	case player.Playing:
		return mygo.PlaybackPlaying
	case player.Paused:
		return mygo.PlaybackPaused
	default:
		return mygo.PlaybackStopped
	}
}

func mygoMediaCommands(duration time.Duration) mygo.MediaCommand {
	commands := mygo.MediaPlay | mygo.MediaPause | mygo.MediaStop | mygo.MediaNext | mygo.MediaPrevious
	if duration > 0 {
		commands |= mygo.MediaSeek
	}
	return commands
}

func (mp *MPMediaHandler) syncPlayback() {
	if mp.closed.Load() {
		return
	}
	status := mp.playbackManager.PlaybackStatus()
	mp.nowPlaying.SetPlayback(mygoPlaybackState(status.State), mediaPosition(status.TimePos))
}

func (mp *MPMediaHandler) onCommand(command mygo.MediaCommand, position time.Duration) {
	if mp.closed.Load() {
		return
	}
	switch command {
	case mygo.MediaPlay:
		mp.OnCommandPlay()
	case mygo.MediaPause:
		mp.OnCommandPause()
	case mygo.MediaStop:
		mp.OnCommandStop()
	case mygo.MediaNext:
		mp.OnCommandNextTrack()
	case mygo.MediaPrevious:
		mp.OnCommandPreviousTrack()
	case mygo.MediaSeek:
		mp.OnCommandSeek(position.Seconds())
	default:
		log.Printf("unknown OS command received: %v", command)
	}
}

// Handle incoming OS commands.
func (mp *MPMediaHandler) OnCommandPause() {
	if mp == nil || mp.playbackManager == nil {
		return
	}
	mp.playbackManager.Pause()
}

func (mp *MPMediaHandler) OnCommandPlay() {
	if mp == nil || mp.playbackManager == nil {
		return
	}
	mp.playbackManager.Continue()
}

func (mp *MPMediaHandler) OnCommandStop() {
	if mp == nil || mp.playbackManager == nil {
		return
	}
	mp.playbackManager.Stop()
}

func (mp *MPMediaHandler) OnCommandTogglePlayPause() {
	if mp == nil || mp.playbackManager == nil {
		return
	}
	mp.playbackManager.PlayPause()
}

func (mp *MPMediaHandler) OnCommandNextTrack() {
	if mp == nil || mp.playbackManager == nil {
		return
	}
	mp.playbackManager.SeekNext()
}

func (mp *MPMediaHandler) OnCommandPreviousTrack() {
	if mp == nil || mp.playbackManager == nil {
		return
	}
	mp.playbackManager.SeekBackOrPrevious()
}

func (mp *MPMediaHandler) OnCommandSeek(positionSeconds float64) {
	if mp == nil || mp.playbackManager == nil {
		return
	}
	mp.playbackManager.SeekSeconds(positionSeconds)
}
