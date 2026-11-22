# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- The desktop shell starts the core node and shows the existing web client in
  a native Wails window with a tray icon and single-instance handling.
- The core version is pinned in `ghost.version` (currently `v0.28.0`); the
  `core` task syncs `go.mod` and runs the core checkout's web build, and the
  `build` task embeds the core's `static/dist` into the desktop binary.
- The Wails runtime is pinned to `v3.1.0`.
