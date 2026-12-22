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
func (m *Model) coverView(id func() string, placeholder *mygoUI.SVG, onOpen func(), onPlay func()) mygoUI.Element {
	source := m.cover(id)
	cover := mygoUI.ZStack().Group().Style(s.Width(s.Fill), s.Height(s.Fill), m.imageRadius())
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
				mygoUI.Icon(placeholder).Style(
					s.Width(s.Percent(25)), s.Height(s.Percent(25)),
					s.TextColor(s.Palette.Text),
				)
			})
		})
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

func (m *Model) albumCover(album *mediaprovider.Album) mygoUI.Element {
	return m.coverView(
		func() string { return album.CoverArtID },
		iconDisc,
		func() { m.navigate("album:" + album.ID) },
		func() { m.playAlbum(album.ID) },
	)
}

func itemCoverPlaceholder(item mediaprovider.MediaItem) *mygoUI.SVG {
	if _, ok := item.(*mediaprovider.RadioStation); ok {
		return iconBroadcast
	}
	return iconMusicNotes
}
