package dialogs

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/thenktor/discnegative/backend/mediaprovider"
	myTheme "github.com/thenktor/discnegative/ui/theme"
	"github.com/thenktor/discnegative/ui/util"
)

type QuickSearch struct {
	SearchDialog *SearchDialog
	results      []*mediaprovider.SearchResult
	mp           mediaprovider.MediaProvider

	DisableRating   bool
	DisableFavorite bool

	OnPlay          func(t mediaprovider.ContentType, id string, item any, shuffle bool)
	OnAddToQueue    func(t mediaprovider.ContentType, id string, item any, next bool)
	OnAddToPlaylist func(t mediaprovider.ContentType, id string, item any)
	OnSetFavorite   func(trackID string, fav bool)
	OnSetRating     func(trackID string, rating int)
	OnShare         func(trackID string)
	OnPlaySongRadio func(track *mediaprovider.Track)
	OnShowTrackInfo func(track *mediaprovider.Track)
}

func NewQuickSearch(mp mediaprovider.MediaProvider, im util.ImageFetcher) *QuickSearch {
	q := &QuickSearch{mp: mp}
	q.SearchDialog = NewSearchDialog(im, lang.L("Search Everywhere"), lang.L("Close"), q.onSearched)
	q.SearchDialog.OnShowContextMenu = q.showMenu
	return q
}

func (q *QuickSearch) onSearched(query string) []*mediaprovider.SearchResult {
	if query != "" {
		if res, err := q.mp.SearchAll(query, 50); err != nil {
			q.results = nil
			log.Printf("Error searching: %s", err.Error())
		} else {
			q.results = res
		}
	}
	return q.results
}

func (q *QuickSearch) showMenu(idx int, pos fyne.Position) {
	cType := q.results[idx].Type
	id := q.results[idx].ID
	item := q.results[idx].Item

	canvas := fyne.CurrentApp().Driver().CanvasForObject(q.SearchDialog)

	switch cType {
	case mediaprovider.ContentTypeTrack:
		menu := util.NewTrackContextMenu(false, nil)
		menu.SetRatingVisible(!q.DisableRating)
		menu.SetFavoriteVisible(!q.DisableFavorite)
		menu.OnPlay = func(shuffle bool) {
			q.OnPlay(cType, id, item, shuffle)
		}
		menu.OnAddToQueue = func(next bool) {
			q.OnAddToQueue(cType, id, item, next)
		}
		menu.OnAddToPlaylist = func() {
			q.OnAddToPlaylist(cType, id, item)
		}
		menu.OnFavorite = func(fav bool) {
			q.OnSetFavorite(id, fav)
		}
		menu.OnSetRating = func(rating int) {
			q.OnSetRating(id, rating)
		}
		menu.OnPlaySongRadio = func() {
			q.OnPlaySongRadio(item.(*mediaprovider.Track))
		}
		menu.OnShowInfo = func() {
			q.OnShowTrackInfo(item.(*mediaprovider.Track))
		}
		menu.OnShare = func() {
			q.OnShare(id)
		}
		menu.ShowAtPosition(pos, canvas)
	default:
		play := fyne.NewMenuItem(lang.L("Play"), func() {
			q.OnPlay(cType, id, item, false)
		})
		play.Icon = theme.MediaPlayIcon()
		shuffle := fyne.NewMenuItem(lang.L("Shuffle"), func() {
			q.OnPlay(cType, id, item, true)
		})
		shuffle.Icon = myTheme.ShuffleIcon
		playNext := fyne.NewMenuItem(lang.L("Play next"), func() {
			q.OnAddToQueue(cType, id, item, true)
		})
		playNext.Icon = myTheme.PlayNextIcon
		add := fyne.NewMenuItem(lang.L("Add to queue"), func() {
			q.OnAddToQueue(cType, id, item, false)
		})
		add.Icon = theme.ContentAddIcon()
		menu := fyne.NewMenu("", play, shuffle, playNext, add)

		if cType != mediaprovider.ContentTypeRadioStation {
			playlist := fyne.NewMenuItem(lang.L("Add to playlist")+"...", func() {
				q.OnAddToPlaylist(cType, id, item)
			})
			playlist.Icon = myTheme.PlaylistIcon
			menu.Items = append(menu.Items, playlist)
		}

		widget.ShowPopUpMenuAtPosition(menu, canvas, pos)
	}
}

func (q *QuickSearch) SetOnDismiss(onDismiss func()) {
	q.SearchDialog.OnDismiss = onDismiss
}

func (q *QuickSearch) SetOnNavigateTo(onNavigateTo func(mediaprovider.ContentType, string)) {
	q.SearchDialog.OnNavigateTo = onNavigateTo
}

func (q *QuickSearch) MinSize() fyne.Size {
	return q.SearchDialog.MinSize()
}

func (q *QuickSearch) GetSearchEntry() fyne.Focusable {
	return q.SearchDialog.GetSearchEntry()
}
