# Change Log

## [Unreleased]

## [0.3.1-mygo] - 2026-12-30

### Added
- Direct “Play random albums” button with up to 20 random albums from the server
- Selection buttons for albums (up to 50) and tracks (up to 250)
- Activity spinners for filter Apply/Reset and genre loading
- Year range with “Year”, “from …” and “to …” plus four-digit validation

### Changed
- “Shuffle selection” now shuffles only the album order on the Albums page and keeps each album’s tracks together
- Filter Apply/Reset clears the album list, selection, and scroll position before the new request
- Year fields share one row and accept only four-digit numbers
- Standardized German action labels and renamed “Play random” to “Play random tracks”

### Fixed
- Artist discography, tracks, and top tracks are published before biography and artwork
- Artist info and artwork load independently, and stale responses are discarded after navigation
- “Shuffle selection” now uses the actually shuffled active queue, even when global shuffle is disabled
- Filter spinner appears exactly once in the dialog or page content; duplicate genre requests are coalesced

### Removed
- Redundant “Play random” → “Tracks” menu item on the Albums page
- “Play albums in order” setting in favor of the two selection buttons
- Supersonic version history from the changelog

## [0.3.0-mygo] - 2026-12-28

### Added
- Native MyGo user interface for macOS, with Linux and Windows packaging and CI preparation
- MyGo Now Playing integration for macOS, Linux, and Windows
- Native Favorites tabs with loading spinners and empty states
- Local artist filtering in Favorites and clear buttons for filter fields
- Grid, list, sort, and columns icon controls
- Search request spinner and reactive search titles

### Changed
- Replaced Fyne widgets with native MyGo widgets while retaining the backend, MPV playback, configuration, and translations
- Server-backed searches keep loaded results visible until the server responds instead of prefiltering locally
- Page search fields use "Search page" with localized labels
- Album filter button uses filter.svg with an accent color while filters are active
- Configuration writes are atomic and connection failures preserve existing server entries
- Player, queue, lyrics, settings, and browsing layouts aligned with the Fyne original

### Fixed
- Empty messages no longer wrap vertically or remain behind restored content
- Filter settings are preserved when applying or resetting during initial loading
- Grid/list button sizes and browsing row heights no longer shift content between tabs
- Route changes clear stale content and restore page state correctly
- Reactive UI issues reported by `mygo vet`

### Removed
- Fyne dependencies and the legacy Objective-C media bridge
- Legacy MPRIS implementation and go-mpris-server dependency

## [0.2.5] - 2026-12-03

### Added
- Settings to hide the track favorite (heart) button and 5-star track ratings, in the Now Playing view, tracklists, and context menus

### Changed
- Restored the default Makefile goal
- Added `-trimpath` to Go build invocations

## [0.2.4] - 2026-11-21

### Added
- Tappable cover placeholder
- Pregain for audio without ReplayGain information

### Changed
- Renamed CI artifacts to DiscNegative and fixed packaging steps
- Disabled the Windows build in CI and release at that time

### Fixed
- Crash when queueing a radio station

### Removed
- SMTC.dll packaging leftovers
- Intel macOS build and its High Sierra dependency bundle
- macOS Python dependency workaround

## [0.2.3] - 2026-11-20

### Changed
- Separated the radio track count from the endless play batch size

### Fixed
- Added more retries before endless play stops when no further tracks are available

## [0.2.2] - 2026-11-20

### Changed
- Reworked the What's New dialog to reference the commit history

### Removed
- Ko-fi donation links

## [0.2.1] - 2026-11-20

### Fixed
- Reset the FyneApp.toml Build field after `fyne package`

## [0.2.0] - 2026-11-20

### Added
- DiscNegative fork with independent branding, module path, and SVG app icon
- Green as the default theme, Type-O theme, and themed menu/settings backgrounds
- Mono font setting and monospaced status and player time displays
- Play queue footer with position, track count, and total duration
- Related-track action to replace the play queue and a scroll-to-now-playing button
- Application version and build number derived from Git tags

### Changed
- Generate FyneApp.toml from a tracked template and pass the Git tag version to installers
- Updated FreeBSD packaging and restricted MPRIS to Linux/BSD builds
- Reduced the album grid hover play button to 40 DIP, or 50 DIP on symbol hover

### Fixed
- Unreliable endless-play track enqueueing
- Startup error when no custom theme file is selected
- Green theme contrast and replace-playlist icon theming
- Missing German and Fyne framework translations

### Removed
- Playlist, visualization, equalizer, cast, and download features
- Jellyfin server support
- Windows SMTC and taskbar button functionality
- Play Queue tab from the Now Playing screen
- Unused embedded icons and orphaned equalizer tests
