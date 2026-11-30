# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [v0.3.0] - 2026-11-30

### Added

- The `-u <suffix>` flag runs the client against a separate storage directory,
  `~/.ghost-messenger-<suffix>`, with its own window and single-instance lock.

### Changed

- Single-instance handling is keyed to the storage directory, so a second
  instance with `GHOST_MESSENGER_STORAGE_PATH` set runs alongside the default
  one, like the core's second web client.

## [v0.2.1] - 2026-11-30

### Changed

- The release binaries are compressed with UPX, which makes the Linux and
  Windows archives smaller.

### Fixed

- The window now loads the node's loopback page directly instead of racing its
  start-up splash, which could leave the app on "Starting Ghost Messenger…".

## [v0.2.0] - 2026-11-30

### Added

- Multi-device accounts: a second device can join the same account, and
  Settings lists the attached devices.

### Changed

- Built against core `v0.29.0`. Existing installations keep their Ghost ID,
  contacts and database.

## [v0.1.0] - 2026-11-22

### Added

- The first desktop release: a native Wails window that starts the Ghost
  Messenger node and shows the existing web client, with a tray icon and
  single-instance handling.
- Linux `amd64` and Windows `amd64` archives, built against core `v0.28.0` and
  Wails `v3.1.0`.
