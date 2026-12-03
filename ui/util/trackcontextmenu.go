package util

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	myTheme "github.com/thenktor/discnegative/ui/theme"
)

type TrackContextMenu struct {
	ratingSubmenu      *fyne.MenuItem
	shareMenuItem      *fyne.MenuItem
	songRadioMenuItem  *fyne.MenuItem
	infoMenuItem       *fyne.MenuItem
	favoriteMenuItem   *fyne.MenuItem
	unfavoriteMenuItem *fyne.MenuItem

	// items that can be hidden entirely when the feature is disabled
	leadingItems    []*fyne.MenuItem // items before the favorite/rating section
	auxItems        []*fyne.MenuItem
	disableRating   bool
	disableFavorite bool

	OnPlay          func(shuffle bool)
	OnAddToQueue    func(next bool)
	OnPlaySongRadio func()
	OnAddToPlaylist func()
	OnShowInfo      func()
	OnShare         func()
	OnFavorite      func(fav bool)
	OnSetRating     func(rating int)

	menu *fyne.Menu
}

func NewTrackContextMenu(disablePlaybackMenu bool, auxItems []*fyne.MenuItem) *TrackContextMenu {
	tcm := &TrackContextMenu{}

	tcm.menu = fyne.NewMenu("")
	tcm.auxItems = auxItems
	tcm.songRadioMenuItem = fyne.NewMenuItem(lang.L("Play song radio"), func() {
		if tcm.OnPlaySongRadio != nil {
			tcm.OnPlaySongRadio()
		}
	})
	tcm.songRadioMenuItem.Icon = myTheme.RadioIcon
	if !disablePlaybackMenu {
		play := fyne.NewMenuItem(lang.L("Play"), func() {
			if tcm.OnPlay != nil {
				tcm.OnPlay(false)
			}
		})
		play.Icon = theme.MediaPlayIcon()
		shuffle := fyne.NewMenuItem(lang.L("Shuffle"), func() {
			if tcm.OnPlay != nil {
				tcm.OnPlay(true)
			}
		})
		shuffle.Icon = myTheme.ShuffleIcon
		playNext := fyne.NewMenuItem(lang.L("Play next"), func() {
			if tcm.OnAddToQueue != nil {
				tcm.OnAddToQueue(true)
			}
		})
		playNext.Icon = myTheme.PlayNextIcon
		add := fyne.NewMenuItem(lang.L("Add to queue"), func() {
			if tcm.OnAddToQueue != nil {
				tcm.OnAddToQueue(false)
			}
		})
		add.Icon = theme.ContentAddIcon()
		tcm.leadingItems = append(tcm.leadingItems,
			play, shuffle, playNext, add, tcm.songRadioMenuItem)
	}
	playlist := fyne.NewMenuItem(lang.L("Add to playlist")+"...", func() {
		if tcm.OnAddToPlaylist != nil {
			tcm.OnAddToPlaylist()
		}
	})
	playlist.Icon = myTheme.PlaylistIcon
	tcm.infoMenuItem = fyne.NewMenuItem(lang.L("Show info")+"...", func() {
		if tcm.OnShowInfo != nil {
			tcm.OnShowInfo()
		}
	})
	tcm.infoMenuItem.Icon = theme.InfoIcon()
	favorite := fyne.NewMenuItem(lang.L("Set favorite"), func() {
		if tcm.OnFavorite != nil {
			tcm.OnFavorite(true)
		}
	})
	favorite.Icon = myTheme.FavoriteIcon
	unfavorite := fyne.NewMenuItem(lang.L("Unset favorite"), func() {
		if tcm.OnFavorite != nil {
			tcm.OnFavorite(false)
		}
	})
	unfavorite.Icon = myTheme.NotFavoriteIcon
	tcm.favoriteMenuItem = favorite
	tcm.unfavoriteMenuItem = unfavorite
	tcm.leadingItems = append(tcm.leadingItems,
		fyne.NewMenuItemSeparator(), playlist, tcm.infoMenuItem)
	tcm.shareMenuItem = fyne.NewMenuItem(lang.L("Share")+"...", func() {
		if tcm.OnShare != nil {
			tcm.OnShare()
		}
	})
	tcm.shareMenuItem.Icon = myTheme.ShareIcon
	tcm.leadingItems = append(tcm.leadingItems, tcm.shareMenuItem)
	if disablePlaybackMenu {
		tcm.leadingItems = append(tcm.leadingItems, tcm.songRadioMenuItem)
	}
	tcm.ratingSubmenu = NewRatingSubmenu(func(rating int) {
		if tcm.OnSetRating != nil {
			tcm.OnSetRating(rating)
		}
	})
	tcm.rebuildItems()

	return tcm
}

// rebuildItems (re)builds the menu item list, omitting the favorite and
// rating entries entirely while those features are disabled.
func (tcm *TrackContextMenu) rebuildItems() {
	items := make([]*fyne.MenuItem, 0, len(tcm.leadingItems)+4+len(tcm.auxItems))
	items = append(items, tcm.leadingItems...)
	if !tcm.disableFavorite || !tcm.disableRating {
		items = append(items, fyne.NewMenuItemSeparator())
	}
	if !tcm.disableFavorite {
		items = append(items, tcm.favoriteMenuItem, tcm.unfavoriteMenuItem)
	}
	if !tcm.disableRating {
		items = append(items, tcm.ratingSubmenu)
	}
	if len(tcm.auxItems) > 0 {
		items = append(items, fyne.NewMenuItemSeparator())
		items = append(items, tcm.auxItems...)
	}
	tcm.menu.Items = items
}

// SetRatingVisible sets whether the rating entries are shown in the menu.
func (tcm *TrackContextMenu) SetRatingVisible(visible bool) {
	if tcm.disableRating == !visible {
		return
	}
	tcm.disableRating = !visible
	tcm.rebuildItems()
}

// SetFavoriteVisible sets whether the favorite entries are shown in the menu.
func (tcm *TrackContextMenu) SetFavoriteVisible(visible bool) {
	if tcm.disableFavorite == !visible {
		return
	}
	tcm.disableFavorite = !visible
	tcm.rebuildItems()
}

func (tcm *TrackContextMenu) SetShareDisabled(disabled bool) {
	tcm.shareMenuItem.Disabled = disabled
}

func (tcm *TrackContextMenu) SetInfoDisabled(disabled bool) {
	tcm.infoMenuItem.Disabled = disabled
}

func (tcm *TrackContextMenu) ShowAtPosition(pos fyne.Position, canvas fyne.Canvas) {
	widget.ShowPopUpMenuAtPosition(tcm.menu, canvas, pos)
}
