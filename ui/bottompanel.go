package ui

import (
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/backend/mediaprovider"
	"github.com/thenktor/discnegative/ui/controller"
	"github.com/thenktor/discnegative/ui/layouts"
	"github.com/thenktor/discnegative/ui/util"
	"github.com/thenktor/discnegative/ui/widgets"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type BottomPanel struct {
	widget.BaseWidget

	imageLoader util.ThumbnailLoader

	NowPlaying  *widgets.NowPlayingCard
	Controls    *widgets.PlayerControls
	AuxControls *widgets.AuxControls

	container *fyne.Container

	cfg     *backend.Config
	canRate bool
}

var _ fyne.Widget = (*BottomPanel)(nil)

func NewBottomPanel(pm *backend.PlaybackManager, im *backend.ImageManager, contr *controller.Controller, cfg *backend.Config) *BottomPanel {
	bp := &BottomPanel{cfg: cfg}
	bp.ExtendBaseWidget(bp)

	pm.OnSongChange(bp.onSongChange)
	pm.OnRadioMetadataChange(bp.onRadioMetadataChange)
	pm.OnPlayTimeUpdate(func(cur, total float64, _ bool) {
		fyne.Do(func() {
			if !pm.IsSeeking() {
				bp.Controls.UpdatePlayTime(cur, total)
			}
		})
	})

	pm.OnPaused(util.FyneDoFunc(func() { bp.Controls.SetPlaying(false) }))
	pm.OnPlaying(util.FyneDoFunc(func() { bp.Controls.SetPlaying(true) }))
	pm.OnStopped(util.FyneDoFunc(func() {
		bp.Controls.SetPlaying(false)
		bp.Controls.UpdatePlayTime(0, 0)
	}))

	bp.NowPlaying = widgets.NewNowPlayingCard()
	bp.NowPlaying.ShowAlbumYear = cfg.AlbumsPage.ShowYears
	bp.NowPlaying.DisableFavorite = cfg.Application.DisableFavoriteButton
	bp.updateNowPlayingDisabledFeatures()
	bp.NowPlaying.OnCoverTapped = func() {
		contr.NavigateTo(controller.NowPlayingRoute())
	}
	bp.NowPlaying.OnSetFavorite = func(fav bool) {
		if tr, ok := pm.NowPlaying().(*mediaprovider.Track); ok {
			contr.SetTrackFavorites([]string{tr.ID}, fav)
		}
	}
	bp.NowPlaying.OnSetRating = func(rating int) {
		if tr, ok := pm.NowPlaying().(*mediaprovider.Track); ok {
			contr.SetTrackRatings([]string{tr.ID}, rating)
		}
	}
	bp.NowPlaying.OnAddToPlaylist = func() {
		if tr, ok := pm.NowPlaying().(*mediaprovider.Track); ok {
			contr.DoAddTracksToPlaylistWorkflow([]string{tr.ID})
		}
	}
	bp.NowPlaying.OnAlbumNameTapped = func(albumID string) {
		contr.NavigateTo(controller.AlbumRoute(albumID))
	}
	bp.NowPlaying.OnArtistNameTapped = func(artistID string) {
		contr.NavigateTo(controller.ArtistRoute(artistID))
	}
	bp.NowPlaying.OnTrackNameTapped = func() {
		contr.NavigateTo(controller.NowPlayingRoute())
	}
	bp.NowPlaying.OnShowTrackInfo = func() {
		if tr, ok := pm.NowPlaying().(*mediaprovider.Track); ok {
			contr.ShowTrackInfoDialog(tr)
		}
	}
	bp.NowPlaying.OnShare = func() {
		if tr, ok := pm.NowPlaying().(*mediaprovider.Track); ok {
			contr.ShowShareDialog(tr.ID)
		}
	}
	bp.Controls = widgets.NewPlayerControls(false, pm.GetLoopMode(), pm.IsShuffle())
	bp.Controls.OnPlayPause(func() {
		pm.PlayPause()
	})
	bp.Controls.OnSeekNext(func() {
		pm.SeekNext()
	})
	bp.Controls.OnSeekPrevious(func() {
		pm.SeekBackOrPrevious()
	})
	bp.Controls.OnSeek(func(f float64) {
		pm.SeekFraction(f)
	})
	bp.Controls.OnChangeLoopMode(func() {
		pm.SetNextLoopMode()
	})
	bp.Controls.OnChangeShuffle = func(shuffle bool) {
		pm.SetShuffle(shuffle)
	}
	pm.OnLoopModeChange(func(lm backend.LoopMode) {
		fyne.Do(func() { bp.Controls.SetLoopMode(lm) })
	})
	pm.OnShuffleChange(func(sh bool) {
		fyne.Do(func() { bp.Controls.SetShuffle(sh) })
	})

	bp.AuxControls = widgets.NewAuxControls(pm.Volume(), pm.IsEndlessPlay())
	pm.OnVolumeChange(func(vol int) {
		fyne.Do(func() { bp.AuxControls.VolumeControl.SetVolume(vol) })
	})

	bp.AuxControls.VolumeControl.OnSetVolume = func(v int) {
		pm.SetVolume(v)
	}
	bp.AuxControls.OnChangeEndlessPlay = func(endlessPlay bool) {
		pm.SetEndlessPlay(endlessPlay)
	}

	bp.imageLoader = util.NewThumbnailLoader(im, bp.NowPlaying.SetImage)

	bp.container = container.New(layouts.NewLeftMiddleRightLayout(300, 0.4),
		bp.NowPlaying, bp.Controls, bp.AuxControls)
	return bp
}

func (bp *BottomPanel) onSongChange(song mediaprovider.MediaItem, _ *mediaprovider.Track) {
	fyne.Do(func() {
		if song == nil {
			bp.NowPlaying.Update(nil)
			bp.imageLoader.Load("")
		} else {
			bp.NowPlaying.Update(song)
			bp.imageLoader.Load(song.Metadata().CoverArtID)
		}
	})
}

func (bp *BottomPanel) onRadioMetadataChange(radioName, title, artist string) {
	fyne.Do(func() {
		bp.NowPlaying.Update(&mediaprovider.Track{
			Title:       title,
			ArtistNames: []string{artist},
			Album:       radioName,
		})
	})
}

// SetCanRate records whether the connected server supports track ratings and
// updates the now playing card accordingly. Called on (re)connect to a server.
func (bp *BottomPanel) SetCanRate(canRate bool) {
	bp.canRate = canRate
	bp.updateNowPlayingDisabledFeatures()
}

func (bp *BottomPanel) updateNowPlayingDisabledFeatures() {
	bp.NowPlaying.DisableRating = !bp.canRate || bp.cfg.Application.DisableRatings
	bp.NowPlaying.DisableFavorite = bp.cfg.Application.DisableFavoriteButton
}

func (bp *BottomPanel) Refresh() {
	bp.NowPlaying.ShowAlbumYear = bp.cfg.AlbumsPage.ShowYears
	bp.updateNowPlayingDisabledFeatures()
	bp.BaseWidget.Refresh()
}

func (bp *BottomPanel) CreateRenderer() fyne.WidgetRenderer {
	bp.ExtendBaseWidget(bp)
	return widget.NewSimpleRenderer(bp.container)
}
