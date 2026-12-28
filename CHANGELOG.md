# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [v0.19.1] - 2026-12-28

### Changed

- Built against core v0.49.1: log rows use the full width with left padding
  only, and log timestamps are dimmed to 60% opacity without extra right
  margin.

## [v0.19.0] - 2026-12-28

### Added

- Incoming messages received while the window is hidden in the tray or
  minimized show OS notifications and raise an unread counter on the tray icon;
  showing or restoring the window resets it. On Linux notifications use the app
  icon and sender name without an action button; on Windows and macOS clicking
  a notification brings the window back.
- The web client's Quit button works in the desktop window and calls Wails'
  `app.Quit` through the shell; it is hidden in a plain browser.

### Changed

- Built against core v0.49.0: the shell uses `AppMessageListener` and
  `DesktopAppController` for incoming-message notifications and page-driven
  quit requests.

## [v0.18.0] - 2026-12-27

### Changed

- Built against core v0.48.0: bot messages can carry interactive line charts,
  rendered by the web client with a legend, grid and tooltip on hover and tap.

## [v0.17.0] - 2026-12-27

### Changed

- Built against core v0.47.0: bot commands can be admin-only, and the bot menu
  groups them at the end under an `ADMIN COMMANDS` heading in red with a
  `shield-cog-corner` icon while hiding them from regular users.

## [v0.16.4] - 2026-12-27

### Fixed

- Built against core v0.46.0: deleting any message of a direct chat now removes
  it on both sides, and a message whose DELETE arrives before it is kept as a
  deleted placeholder without its content.

## [v0.16.3] - 2026-12-27

### Changed

- Built against core v0.45.3: inline chat images are sized in CSS, keeping
  their natural width up to 75% of the chat column and shrinking proportionally
  above that without script measuring or refitting.

## [v0.16.2] - 2026-12-27

### Fixed

- Built against core v0.45.2: Settings device rows place the revoke button on
  the device ID line in the top-right corner and keep the copy button attached
  to the wrapped ID.

## [v0.16.1] - 2026-12-27

### Fixed

- Built against core v0.45.1: chat icons keep their previous spacing and
  alignment inside buttons, message controls and Settings device rows.

## [v0.16.0] - 2026-12-27

### Changed

- Built against core v0.45.0: chat icons render as generated CSS masks without
  runtime DOM scanning while keeping their sizes, colors and thin strokes, bot
  HTML icons use the client's CSS icon classes, and sync logs pair incoming
  requests with outgoing responses.

## [v0.15.1] - 2026-12-26

### Changed

- Built against core v0.44.1: sync logs report the actual frame direction for
  received responses and served pages or certificates.

## [v0.15.0] - 2026-12-26

### Changed

- Built against core v0.44.0: paired devices sync contact device certificates
  and message history sync limits each response page by the sync frame size,
  so large inline images no longer block later messages; sync logs share one
  format.

## [v0.14.2] - 2026-12-21

### Changed

- Built against core v0.43.2: quick forward from All Chats keeps the attached
  message when the Quick Reply recipient changes and sends both the forward and
  its comment to the selected contact.

## [v0.14.1] - 2026-12-21

### Changed

- Built against core v0.43.1 with updated Go and web dependency stacks,
  including libp2p v0.55.0 and Vite v8.4.5.

## [v0.14.0] - 2026-12-20

### Changed

- Built against core v0.43.0: text messages support syntax-highlighted code
  blocks opened with a `[lang]` line and closed with `[/]`, clicking log lines
  copies them to the clipboard, and pending MEET requests retry in the
  background with backoff.

## [v0.13.0] - 2026-12-20

### Changed

- Built against core v0.42.1: the log screen keeps its scroll position while
  reading earlier entries and counts new logs on a button at the bottom, is
  titled System Logs, and Settings → Network is called Network Options; the
  default quick reaction row uses 🚀, and DHT announcements drop localhost
  addresses with backoff on failed reconnects. Message history sync ignores
  connections from unknown peers, and a contact with a configured relay remains
  reachable directly on the same LAN.

## [v0.12.0] - 2026-12-18

### Changed

- Built against core v0.41.0: Settings shows a copy button next to each paired
  device peer ID with fading confirmation, Network Settings checkboxes are
  restyled, and the port range hint clarifies that it is independent of
  NATPortMap.
- Release archives and the checksum file use stable names without the version,
  so `/releases/latest/download/<name>` links stay valid between releases.
- Only the Linux binary is compressed with UPX; the Windows release exe ships
  uncompressed, and the build task skips UPX outside Linux.

## [v0.11.0] - 2026-12-17

### Changed

- Built against core v0.39.0: the global chat view is now called All Chats.

## [v0.10.0] - 2026-12-15

### Changed

- Built against core v0.38.0: bot HTML messages can carry quick-command
  buttons with default, success, danger and neutral accents; the buttons
  stay muted at rest and restore their accent on hover.

## [v0.9.0] - 2026-12-15

### Changed

- Built against core v0.36.0: the bot command menu filters commands by the
  typed prefix, supports Up/Down and Enter selection, stays closed once a
  manifest is stored, hides its scrollbar and rejects an empty `/` command;
  startup logs list stream protocols as separate lines.

## [v0.8.1] - 2026-12-14

### Fixed

- Built against core v0.35.1: creating a new account from onboarding now reloads
  the page onto Connections instead of leaving the onboarding screen on top
  with a disabled button.

## [v0.8.0] - 2026-12-14

### Changed

- Built against core v0.35.0: bots use the typed bot protocol with a
  server-rendered command menu, MEET accepts retry for offline peers, and sharing
  contacts uses v2 account links; legacy v1 invites, the v1 message envelope and
  the old MEET type are removed.

## [v0.7.0] - 2026-12-13

### Changed

- Built against core v0.33.0: a new account opens Connections after onboarding,
  the name row and hints are easier to read, and the log keeps its first lines
  visible. Startup logs list every stream protocol with its version.

## [v0.6.1] - 2026-12-13

### Changed

- Built against core v0.32.1: replication progress is now visible in the log
  for device certificate exchange, device lists, contacts, nodes and msglog
  pages.

## [v0.6.0] - 2026-12-13

### Added

- The window title includes the `-u <suffix>` profile, so windows for different
  storage directories are distinguishable.
- `GHOST_DEBUG_LOG=1` writes a per-device debug log with application logs and
  raw SSE frames, so a page that never loads can be diagnosed without devtools.

### Changed

- Built against core `v0.32.0`: chat history and delivery status replicate
  between linked account devices, a newly paired device imports the full
  history before its first restart, and the account master can revoke another
  device from Settings. A revoked device erases its local data.

## [v0.5.0] - 2026-12-05

### Added

- The `dev` task builds an unstripped `ghost-messenger-desktop-dev` without the
  `production` tag, keeping the Wails debug mode and the WebView devtools.

### Changed

- Built against core `v0.31.0`: contact changes now replicate between linked
  devices. Adding, renaming, tagging or deleting a contact on one device
  updates the others, and Settings marks online account devices. Chat history
  is not synced yet.
- The multi-device stream IDs changed in core `v0.31.0`, so update every linked
  client before pairing or syncing.

## [v0.4.0] - 2026-12-02

### Added

- Contacts sync to a newly paired device. After pairing, the joining device
  downloads the account roster and asks to quit and start the messenger again;
  after it reopens, every contact, alias and tag is there. Chat history and
  files are not synced yet.
- Saved contacts learn about a new account device automatically: the account
  master sends them a signed device list after pairing.

### Fixed

- Pairing links no longer carry loopback or duplicate endpoints, and the
  onboarding QR is larger, so it can be scanned reliably.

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
