# Contributing

When contributing to this repository, please first discuss the change you wish to make via issue, discussion topic, or any other method with the owners of this repository before making a change.

## Development Environment

To set up your development environment, you need the following things:

* Go 1.27.3 or newer and the macOS build dependencies described in `BUILD.md` (the MyGo migration currently targets macOS)
* Libmpv and development headers installed (e.g. via brew or MacPorts)
* A Subsonic server to connect to for testing (your own server or the Navidrome demo server)

Alternately you can use a Dev Container.  See `.devcontainer/DEVCONTAINER.md` for more info

## Pull Request Process

Before opening a pull request, please ensure the following things:

1. You have discussed your proposed changes with the project maintainer(s)
2. Your PR references any issues that will be closed/fixed by your contribution
3. You have thorougly tested the change

At this time, the `main` branch is intended to be 'shippable' at any time, meaning only bug fixes and complete, tested features should be merged to main. Experimental or partially-implemented new features can be merged to `develop` or to a specific feature branch.

## Project Structure

As this application is in early development, major refactorings and re-organization of the code structure may occur frequently as needed. As a rough guide to newcomers, the high-level project structure is as follows:

* `backend` - To the extent possible all backend logic should reside in this package
  - `playbackmanager.go` - Subsonic-aware high level playback APIs. Manages play queue and communication between the UI and various player backends.
  - `player` - Interface and package for different player backends, currently MPV (local), and Jukebox, and in the future, DLNA and Chromecast
* `res` - Application resource files
* `sharedutil` - Utility functions shared between the backend and UI layers
* `ui` - The native MyGo UI and its reactive state
  - `model.go`, `extras.go` - Shared signals, backend callbacks and playback state
  - `actions.go`, `playlists.go`, `info.go` - Context actions, playlist workflows and information dialogs
  - `browsing.go`, `library_views.go`, `artist.go` - Declarative browsing views, sorting and filtering
  - `stream.go`, `page_state.go` - Demand-driven iterator loading and per-route state restoration
  - `queue.go`, `related.go`, `nowplaying.go` - Queue, related tracks, Now Playing and synchronized lyrics
  - `settings.go`, `settings_extra.go`, `updates.go`, `about.go` - Settings, updates, credits and licenses
  - `i18n.go` - Lookup for the existing key-based JSON translations

UI state that is shared beyond one view belongs in `Model` and must be created
outside the view. Backend goroutines post signal changes back to the window's
main thread with `Context.Post`.
