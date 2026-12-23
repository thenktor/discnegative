package ui

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend"
	"github.com/thenktor/discnegative/res"
)

var (
	iconPlay          = mygoUI.MustParseSVG(res.IconPlaySVG)
	iconPlayButton    = mygoUI.MustParseSVG(res.IconPlayButtonSVG)
	iconPause         = mygoUI.MustParseSVG(res.IconPauseSVG)
	iconSkipBack      = mygoUI.MustParseSVG(res.IconSkipBackSVG)
	iconSkipForward   = mygoUI.MustParseSVG(res.IconSkipForwardSVG)
	iconVolume        = mygoUI.MustParseSVG(res.IconVolumeSVG)
	iconVolumeMute    = mygoUI.MustParseSVG(res.IconVolumeMuteSVG)
	iconMore          = mygoUI.MustParseSVG(res.IconMoreSVG)
	iconMoreVertical  = mygoUI.MustParseSVG(res.IconMoreVerticalSVG)
	iconClose         = mygoUI.MustParseSVG(res.IconCloseSVG)
	iconPlus          = mygoUI.MustParseSVG(res.IconPlusSVG)
	iconMinus         = mygoUI.MustParseSVG(res.IconMinusSVG)
	iconRefresh       = mygoUI.MustParseSVG(res.IconRefreshSVG)
	iconBack          = mygoUI.MustParseSVG(res.IconBackSVG)
	iconForward       = mygoUI.MustParseSVG(res.IconForwardSVG)
	iconSettings      = mygoUI.MustParseSVG(res.IconSettingsSVG)
	iconSearch        = mygoUI.MustParseSVG(res.IconSearchSVG)
	iconHome          = mygoUI.MustParseSVG(res.IconHomeSVG)
	iconInfo          = mygoUI.MustParseSVG(res.IconInfoSVG)
	iconShuffle       = mygoUI.MustParseSVG(res.IconShuffleSVG)
	iconRepeat        = mygoUI.MustParseSVG(res.IconRepeatSVG)
	iconRepeatOne     = mygoUI.MustParseSVG(res.IconRepeatOneSVG)
	iconShare         = mygoUI.MustParseSVG(res.IconShareSVG)
	iconBroadcast     = mygoUI.MustParseSVG(res.IconBroadcastSVG)
	iconInfinity      = mygoUI.MustParseSVG(res.IconInfinitySVG)
	iconPlayQueue     = mygoUI.MustParseSVG(res.IconPlayQueueSVG)
	iconJumpToCurrent = mygoUI.MustParseSVG(res.IconJumpToCurrentTrackSVG)
	iconDisc          = mygoUI.MustParseSVG(res.IconDiscSVG)
	iconHeartFilled   = mygoUI.MustParseSVG(res.IconHeartFilledSVG)
	iconHeartOutline  = mygoUI.MustParseSVG(res.IconHeartOutlineSVG)
	iconStarFilled    = mygoUI.MustParseSVG(res.IconStarFilledSVG)
	iconStarOutline   = mygoUI.MustParseSVG(res.IconStarOutlineSVG)
	iconPlaylist      = mygoUI.MustParseSVG(res.IconPlaylistSVG)
	iconPlaylistNext  = mygoUI.MustParseSVG(res.IconPlaylistAddNextSVG)
	iconReplaceList   = mygoUI.MustParseSVG(res.IconReplacePlaylistSVG)
	iconFilter        = mygoUI.MustParseSVG(res.IconFilterSVG)
	iconGrid          = mygoUI.MustParseSVG(res.IconGridSVG)
	iconList          = mygoUI.MustParseSVG(res.IconListSVG)
	iconColumns       = mygoUI.MustParseSVG(res.IconColumnsSVG)
	iconMusicNotes    = mygoUI.MustParseSVG(res.IconMusicNotesSVG)
	iconPeople        = mygoUI.MustParseSVG(res.IconPeopleSVG)
	iconLibrary       = mygoUI.MustParseSVG(res.IconLibrarySVG)
	iconHeadphones    = mygoUI.MustParseSVG(res.IconHeadphonesSVG)
	iconGenre         = mygoUI.MustParseSVG(res.IconGenreSVG)
	iconSidebar       = mygoUI.MustParseSVG(res.IconSidebarSVG)
	iconSort          = mygoUI.MustParseSVG(res.IconSortSVG)
)

func iconButton(icon *mygoUI.SVG, label string, onClick func()) mygoUI.Element {
	return iconButtonSize(icon, label, 20, onClick)
}

func iconButtonSize(icon *mygoUI.SVG, label string, size float32, onClick func()) mygoUI.Element {
	return mygoUI.ButtonBase().Label(label).Tooltip(label).OnClick(onClick).
		Style(s.Padding(6), s.Radius(6), s.Hover(s.Background(s.Palette.SurfacePressed))).Children(func() {
		mygoUI.Icon(icon).Style(s.Width(size), s.Height(size))
	})
}

func dynamicIconButton(icon func() *mygoUI.SVG, label string, onClick func()) mygoUI.Element {
	return mygoUI.ButtonBase().Label(label).Tooltip(label).OnClick(onClick).
		Style(s.Padding(6), s.Radius(6), s.Hover(s.Background(s.Palette.SurfacePressed))).Children(func() {
		mygoUI.Icon(icon).Style(s.Width(20), s.Height(20))
	})
}

func primaryDynamicIconButton(icon func() *mygoUI.SVG, label string, onClick func()) mygoUI.Element {
	return mygoUI.ButtonBase().Label(label).Tooltip(label).OnClick(onClick).
		Style(s.Padding(8), s.Radius(6), s.Hover(s.Background(s.Palette.SurfacePressed))).Children(func() {
		mygoUI.Icon(icon).Style(s.Width(22), s.Height(22))
	})
}

func compactIconButtonBase(icon *mygoUI.SVG, label string) mygoUI.Element {
	return mygoUI.ButtonBase().Label(label).Tooltip(label).
		Style(s.Padding(4), s.Radius(6), s.Hover(s.Background(s.Palette.SurfacePressed))).Children(func() {
		mygoUI.Icon(icon).Style(s.Width(18), s.Height(18))
	})
}

func compactIconButton(icon *mygoUI.SVG, label string, onClick func()) mygoUI.Element {
	return compactIconButtonBase(icon, label).OnClick(onClick)
}

func iconMenuButton(icon *mygoUI.SVG, label string, build func(*mygoUI.Menu)) mygoUI.Element {
	return compactIconButtonBase(icon, label).Menu(build)
}

func iconTextButton(icon *mygoUI.SVG, label string, onClick func()) mygoUI.Element {
	return mygoUI.Button("").Label(label).OnClick(onClick).Children(func() {
		mygoUI.Icon(icon).Style(s.Width(18), s.Height(18))
		mygoUI.Text(label).Style(s.NoWrap(true))
	})
}

func iconIndicator(icon *mygoUI.SVG, size float32) mygoUI.Element {
	return mygoUI.Icon(icon).Style(s.Width(size), s.Height(size))
}

func ratingIndicator(rating int) mygoUI.Element {
	return mygoUI.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
		iconIndicator(iconStarFilled, 14)
		mygoUI.Text(strconv.Itoa(rating)).Style(mutedStyle)
	})
}

func (m *Model) playPauseIcon() *mygoUI.SVG {
	if m.playing.Get() {
		return iconPause
	}
	return iconPlay
}

func (m *Model) repeatIcon() *mygoUI.SVG {
	if backend.LoopMode(m.loopMode.Get()) == backend.LoopOne {
		return iconRepeatOne
	}
	return iconRepeat
}

func (m *Model) volumeIcon() *mygoUI.SVG {
	if m.volume.Get() <= 0 {
		return iconVolumeMute
	}
	return iconVolume
}
