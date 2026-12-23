package ui

import (
	"time"

	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
	"github.com/thenktor/discnegative/backend/mediaprovider"
)

// coverView shows the same kind of image placeholder as the original Fyne
// cover widget until a thumbnail is available. If onPlay is non-nil, a centered
// play button appears while the cover is hovered; clicking the rest of the
// cover still calls onOpen.
func (m *Model) coverView(id func() string, placeholder mygoUI.ImageSource, onOpen func(), onPlay func(), menus ...func(*mygoUI.Menu)) mygoUI.Element {
	return m.coverViewSource(m.cover(id), placeholder, onOpen, onPlay, menus...)
}

func (m *Model) coverViewSource(source func() mygoUI.ImageSource, placeholder mygoUI.ImageSource, onOpen func(), onPlay func(), menus ...func(*mygoUI.Menu)) mygoUI.Element {
	cover := mygoUI.ZStack().Group().Style(s.Width(s.Fill), s.Height(s.Fill), m.imageRadius(), s.Position(s.Relative))
	cover.Children(func() {
		mygoUI.Show(func() bool { return source() != nil }, func() {
			image := mygoUI.Image(source).Fit(mygoUI.Cover).
				Style(s.Width(s.Fill), s.Height(s.Fill), m.imageRadius())
			if onOpen != nil {
				image.OnClick(onOpen)
			}
		}, func() {
			box := mygoUI.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Align(s.Center), s.Justify(s.Center),
				s.Background(s.Palette.Background),
				s.BorderWidth(3), s.BorderColor(s.Palette.Text),
				m.imageRadius(),
			)
			if onOpen != nil {
				box.OnClick(onOpen)
			}
			box.Children(func() {
				coverPlaceholderImage(placeholder)
			})
		})
		if len(menus) > 0 && menus[0] != nil {
			more := mygoUI.ButtonBase().Label(m.L("Actions")).Tooltip(m.L("Actions")).Menu(menus[0]).Style(
				s.Position(s.Absolute), s.Right(6), s.Bottom(6),
				s.Width(28), s.Height(28), s.Padding(4),
				s.Background(s.RGBA(0, 0, 0, 0.45)), s.Radius(6),
				s.TextColor(s.RGB(255, 255, 255)),
				s.Opacity(0), s.Invisible(true),
				s.GroupHover(s.Invisible(false), s.Opacity(0.85)),
				s.Hover(s.Invisible(false), s.Opacity(1)),
				mygoUI.Animate(&mygoUI.Transition{
					Opacity: true, Pose: true,
					Animation: mygoUI.Animation{Duration: 120 * time.Millisecond},
				}),
			)
			more.Children(func() {
				mygoUI.Icon(iconMoreVertical).Style(s.Width(18), s.Height(18))
			})
		}
		if onPlay != nil {
			play := mygoUI.ButtonBase().Label(m.L("Play")).OnClick(onPlay).Style(
				s.Width(40), s.Height(40), s.Padding(0),
				s.Background(s.Transparent), s.BorderWidth(0), s.Radius(20),
				s.TextColor(s.Palette.Accent),
				s.Opacity(0), s.Invisible(true),
				s.GroupHover(s.Invisible(false), s.Opacity(0.85)),
				s.Hover(s.Invisible(false), s.Opacity(1), s.Scale(1.25)),
				mygoUI.Animate(&mygoUI.Transition{
					Opacity: true, Pose: true,
					Animation: mygoUI.Animation{Duration: 120 * time.Millisecond},
				}),
			)
			play.Children(func() {
				// Image preserves the white triangle and resolves currentColor on
				// the circle from the button's accent text color. Icon would
				// recolor both shapes.
				mygoUI.Image(iconPlayButton).Fit(mygoUI.Contain).
					Style(s.Width(s.Fill), s.Height(s.Fill))
			})
		}
	})
	return cover
}

type customCoverIcon struct {
	mygoUI.ImageSource
}

func coverPlaceholderImage(placeholder mygoUI.ImageSource) mygoUI.Element {
	if placeholder == nil {
		return mygoUI.Box()
	}
	style := s.Of(s.Width(s.Percent(25)), s.Height(s.Percent(25)), s.TextColor(s.Palette.Text))
	switch icon := placeholder.(type) {
	case customCoverIcon:
		return mygoUI.Image(func() mygoUI.ImageSource { return icon.ImageSource }).Fit(mygoUI.Contain).Style(style)
	case *mygoUI.SVG:
		return mygoUI.Icon(icon).Style(style)
	default:
		return mygoUI.Image(func() mygoUI.ImageSource { return placeholder }).Fit(mygoUI.Contain).Style(style)
	}
}

func (m *Model) albumCover(album *mediaprovider.Album, menus ...func(*mygoUI.Menu)) mygoUI.Element {
	return m.coverView(
		func() string { return album.CoverArtID },
		iconDisc,
		func() { m.navigate("album:" + album.ID) },
		func() { m.playAlbum(album.ID) },
		menus...,
	)
}

func itemCoverPlaceholder(item mediaprovider.MediaItem) *mygoUI.SVG {
	if _, ok := item.(*mediaprovider.RadioStation); ok {
		return iconBroadcast
	}
	return iconMusicNotes
}
