# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- The desktop shell starts the core node and shows the existing web client in
  a native Wails window with a tray icon and single-instance handling.
- The core is pinned to `v0.28.0` in `go.mod`; the Wails runtime is
  `v3.1.0`.
