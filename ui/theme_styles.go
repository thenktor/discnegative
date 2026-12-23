package ui

import (
	s "github.com/egoist/mygo/style"
	mygoUI "github.com/egoist/mygo/ui"
)

func (m *Model) applyTheme(ctx *mygoUI.Context) {
	m.applyAppearance()
	m.themes.load()
	switch m.App.Config.Theme.Appearance {
	case "Light":
		ctx.SetTheme(m.themes.light)
	case "Dark":
		ctx.SetTheme(m.themes.dark)
	default:
		ctx.SetThemes(m.themes.light, m.themes.dark)
	}
}

func (m *Model) reloadTheme() {
	m.settingsAppearance.Set(m.App.Config.Theme.Appearance)
	m.extras.settingsThemeFile.Set(m.App.Config.Theme.ThemeFile)
	m.themes.reload()
	if m.ctx != nil {
		m.applyTheme(m.ctx)
	}
}

// ReloadTheme is called by the existing IPC reload-theme command.
func (m *Model) ReloadTheme() {
	m.post(m.reloadTheme)
}

func (m *Model) themeBackground(name string) s.Attr {
	return s.Dynamic(func() s.Attr {
		m.themes.revision.Get()
		return s.Background(m.themes.color(name, mygoUI.Current().Theme().Dark))
	})
}

func (m *Model) themeText(name string) s.Attr {
	return s.Dynamic(func() s.Attr {
		m.themes.revision.Get()
		return s.TextColor(m.themes.color(name, mygoUI.Current().Theme().Dark))
	})
}

func (m *Model) styleLink(element mygoUI.Element) mygoUI.Element {
	return element.Style(m.themeText("Hyperlink"))
}

func (m *Model) imageRadius() s.Attr {
	return s.Radius(func() float32 {
		if m.extras.settingsRoundedCorners.Get() {
			return 6
		}
		return 0
	})
}

var currentThemeManager *themeManager

func themedBackground(name string) s.Attr {
	return s.Dynamic(func() s.Attr {
		currentThemeManager.revision.Get()
		return s.Background(currentThemeManager.color(name, mygoUI.Current().Theme().Dark))
	})
}

func themedText(name string) s.Attr {
	return s.Dynamic(func() s.Attr {
		currentThemeManager.revision.Get()
		return s.TextColor(currentThemeManager.color(name, mygoUI.Current().Theme().Dark))
	})
}

func (m *Model) applyUIScale() {
	if m.ctx == nil {
		return
	}
	if !m.uiScaleEffectInstalled {
		m.uiScaleEffectInstalled = true
		mygoUI.Effect(m.applyUIScaleValue)
		return
	}
	m.applyUIScaleValue()
}

func (m *Model) monitorScale() float32 {
	if m.scaleReader != nil {
		return m.scaleReader()
	}
	if m.ctx == nil {
		return 1
	}
	return m.ctx.Scale().Get()
}

func (m *Model) applyUIScaleValue() {
	if m.ctx == nil {
		return
	}
	zoom := float32(1)
	switch m.App.Config.Application.UIScaleSize {
	case "Smaller":
		zoom = 0.85
	case "Larger":
		zoom = 1.1
	}
	if m.App.Config.Application.DisableDPIDetection {
		// MyGo has no separate DPI-detection switch. Compensate the
		// monitor scale so Scale*Zoom stays at the user's chosen UI scale.
		if scale := m.monitorScale(); scale > 0 {
			zoom /= scale
		}
	}
	m.ctx.SetZoom(zoom)
}

func blendThemeColors(a, b s.Color, fractionA float32) s.Color {
	fractionB := 1 - fractionA
	mix := func(x, y uint8) uint8 {
		return uint8(float32(x)*fractionA + float32(y)*fractionB + 0.5)
	}
	return s.RGBA(mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), float32(mix(a.A, b.A))/255)
}

func brightenThemeColor(color s.Color, fraction float32) s.Color {
	component := func(value uint8) uint8 {
		return uint8(min(float32(value)+float32(value)*fraction, 255))
	}
	color.R = component(color.R)
	color.G = component(color.G)
	color.B = component(color.B)
	return color
}

func darkenThemeColor(color s.Color, fraction float32) s.Color {
	component := func(value uint8) uint8 {
		return uint8(max(float32(value)-float32(value)*fraction, 0))
	}
	color.R = component(color.R)
	color.G = component(color.G)
	color.B = component(color.B)
	return color
}
