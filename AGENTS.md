# AGENTS.md

Instructions for AI agents working in this repository.

## Agent-Specific Instructions

- After changes to the window lifecycle, the build, the packaging or the way the
  shell talks to the core, add a note to
  `~/worklogs/ghost-messenger-desktop.txt` (the maintainer's local notes,
  outside the repo) describing what changed and why. Write new entries at the
  beginning of the file (newest first) using the `@date`, `@title` and `@pt`
  markers.
- Before implementing a non-trivial design change, show the proposed code
  snippet and wait for explicit approval. Do not change files on a guess, even
  if the work is left uncommitted.
- Update `CHANGELOG.md` under `[Unreleased]` only immediately before a commit,
  never during review, testing or intermediate iterations. Describe the final
  state and the net change against the previous commit or release; do not log
  each intermediate fix or rework. Keep the section compact.

## Language policy

- All project files: code, comments, README, CHANGELOG and this file: English
  only.

## About the project

`ghost-messenger-desktop` is the desktop client of
[Ghost Messenger](https://github.com/1buran/ghost-messenger), a decentralized
messenger built on libp2p. It is a separate Go module,
`github.com/1buran/ghost-messenger-desktop`; the core is a dependency, not part
of this repository.

- The core already runs a local HTTP server and serves the web client with SSE.
  The shell starts that node and loads `http://127.0.0.1:<port>/` in a native
  window. The page, its assets and its API stay in the core.
- Wails v3 (`github.com/wailsapp/wails/v3`; v3.1 or newer) is the window
  toolkit: native window, tray, single instance, dialogs and lifecycle. It is
  used as a library, not as an application framework: no Wails asset server, no
  Wails bindings and no frontend build in this repository.
- The Android app is a separate repository,
  [ghost-messenger-android](https://github.com/1buran/ghost-messenger-android);
  the SDK for bots and other clients is
  [ghost-messenger-sdk](https://github.com/1buran/ghost-messenger-sdk). Neither
  is built here.
- The core repository is private: the toolchain needs
  `GOPRIVATE="github.com/1buran/*"` and a GitHub credential. Without them
  `go mod download` asks the module proxy for a private module and fails.

## Layout

The first implementation is intentionally small:

| Path            | What it is                                                                                                          |
| --------------- | ------------------------------------------------------------------------------------------------------------------- |
| `main.go`       | The composition root: the Wails application, the window, the tray, the node lifecycle and the URL the window loads. |
| `assets/`       | The icon and other files embedded into the binary with `//go:embed`.                                                |
| `ghost.version` | The core release this client is built against; `xc "core"` syncs `go.mod` and builds the core's web assets.         |

Do not add a layered tree (`internal/app`, `internal/domain`, ...) before the
shell has more than one responsibility. A second file appears when `main.go`
stops fitting on one screen, not before. There is no `package.json`, no
bundler and no `node_modules` here: the web client belongs to the core.

## Commands

All commands run from the repository root:

```sh
xc "core"             # run the core web build and write .build/go.work
xc "build"            # build ./ghost-messenger-desktop
xc "dev"              # build ./ghost-messenger-desktop-dev with devtools
xc "run"              # build and run
xc "release" X.Y.Z    # build Linux and Windows archives and publish them with gh
xc "test"             # GOWORK=off go test ./...
xc "lint"             # GOWORK=off golangci-lint run --fix
xc "clean"            # remove .build
```

The tasks are defined in `README.md`. `xc "core"` syncs `go.mod` to
`ghost.version`, runs `npm run build` in the core checkout at
`../ghost-messenger` (override with `GHOST_CORE_DIR`), and writes
`.build/go.work`; `xc "build"` uses that workspace so the binary embeds the
core's `static/dist`. `xc "release"` requires the core checkout to be at the
pinned tag, builds both OS archives from that checkout, and publishes them.
`.build` and the built binary are gitignored; nothing is copied into this
repository.

The release task calls `go build` directly, strips the binaries with `-s -w`,
compresses the Linux binary with UPX and packages the archives itself;
`wails3`, `wails.yaml` and the Wails packaging commands are not part of this
flow. Installers and signing are not wired yet.

For development against a live core checkout, use a `go.work` outside this
repository (the maintainer keeps it at `~/projects/go.work`):

```go
// ~/projects/go.work
go 1.27.0

use (
    ./ghost-messenger
    ./ghost-messenger-desktop
)
```

`go.work` and `go.work.sum` are gitignored and must never be committed. Run
`npm run build` in the live core checkout before using it: `static/dist` is
generated and gitignored, and the workspace build embeds it.

Validate the consumer path before committing, because the workspace hides a
missing `go.sum` entry for the core:

```sh
GOWORK=off go build -o /dev/null ./...
GOWORK=off go test ./...
GOWORK=off go mod tidy
```

`-o /dev/null` keeps the build check from replacing `./ghost-messenger-desktop`:
with a single main package, `go build ./...` writes the executable to the
repository root. `GOWORK=off` compiles, but the released core module does not
carry `static/dist`, so a window built that way has no CSS or JS. Use
`xc "core"` and `xc "build"` for a binary that embeds the assets, or the live
workspace above.

`GOPRIVATE` has to cover `github.com/1buran/*` in both modes.

## Rules that must not be broken

- **The core is a dependency, not a source tree.** Do not copy core packages,
  templates or web assets here, and do not add a committed `replace` for the
  core. `ghost.version` is the pin; `xc "core"` syncs `go.mod` and runs the
  core's web build in the checkout at `../ghost-messenger`.
- **Generated core assets stay out of the repository.** The core's
  `static/dist` stays in the core checkout; never copy it into this repository.
  `.build` is generated and gitignored; the binary embeds the assets.
- **The window loads the loopback origin.** Do not serve the page through the
  Wails asset server: `wails://` would make the page cross-origin to its own
  SSE stream and to the core's mutating-request guard. Wails bindings are not
  injected into a loopback page, so host features are native shell code or
  core endpoints, never `window.go`.
- **One node per storage directory.** The second launch has to focus the
  existing window through single-instance handling; a second process would hit
  the Badger lock and fail.
- **Closing the window is not quitting.** Hide the window to the tray and stop
  the node only on an explicit Quit or on application shutdown. Keep a Quit
  item in the tray menu and in the application menu where the platform has one:
  on GNOME the tray may need an AppIndicator extension, and the user must not
  be trapped with a hidden window.
- **The window is the messenger, not a browser.** Links that leave the node's
  origin open in the system browser; the shell must not load foreign documents
  with the local page's privileges.
- **Do not change the web client here.** The page is a core change; the `core`
  task only runs the core checkout's web build.
- **Build Linux on Linux; Windows may be cross-compiled.** The Linux artifact
  needs cgo and the system WebKitGTK, so it is built natively. Wails' Windows
  backend is pure Go, so the exe can be cross-compiled from Linux without
  mingw, but it still has to be smoke-tested on Windows. Never treat a
  cross-built but unrun exe as verified.
- **Signing material stays outside the repository.** Certificates, keys and
  notarization credentials live in the maintainer's config, never in the tree.

## Architecture

- `main.go` is the composition root. It creates the Wails application, the
  window and the tray, starts the node in a goroutine with
  `ghost.StartNodeWithContext`, waits for a nonzero port and then sets the
  window URL. `ghost.StopNode` runs on shutdown.
- The core owns the HTTP server, SSE, storage and the web client. The shell
  owns the native window, the tray, single-instance behavior and the lifecycle.
- Start-up failures have to be visible: a GUI build on Windows has no console,
  and the core's log sink is the SSE stream inside the page. Show a dialog or a
  splash with the error instead of an empty window, and keep a file log for the
  cases where the page never loads.
- The window and tray are Wails types; do not leak them into a package that
  could be tested without a display. Keep the lifecycle in `main.go` until a
  second caller exists.
- Do not work around the core's SSE gaps in the shell. The missing `id:` /
  `Last-Event-ID` replay and the single-client `409` are core issues; fix them
  in the core repository so Android and the browser get the same behavior.

## Platform notes

- Windows: WebView2. It is present on current Windows 10/11; LTSC may need the
  bootstrapper. Do not bundle Chromium to avoid that dependency. The release
  exe is cross-compiled from Linux with `CGO_ENABLED=0` and
  `-H windowsgui`.
- macOS: WKWebView. A public build needs signing and notarization, or Gatekeeper
  blocks it.
- Linux: WebKitGTK. The purego backend avoids cgo; the GTK3 build uses
  WebKitGTK 4.1. The release build uses the default cgo backend with GTK 4 and
  WebKitGTK 6.0. WebKitGTK depends on GStreamer, so H.264/AAC may be missing;
  the client's external-player fallback stays the answer.

## Coding Style & Naming Conventions

- Go 1.27; format with `gofmt` and pass `golangci-lint` (config in
  `.golangci.yml`) before committing.
- Follow standard Go conventions: exported identifiers use `CamelCase`,
  package/file names use lowercase single words.
- Every exported type and function requires a Godoc comment (enforced by
  `godoclint`).
- Error strings are lowercase, have no trailing punctuation, and use "failed"
  phrasing (`"failed to X"`). Wrap the cause with `%w`:
  `fmt.Errorf("failed to load X: %w", err)`.
- JSON/YAML files use Prettier (`printWidth: 200`, config in `.prettierrc`).
- Keep Wails calls in `main.go`; the rest of the code should be ordinary Go
  that can be read and tested without knowing Wails.

## Changelog & Releases

- `CHANGELOG.md` follows
  [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project
  follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html). Keep the
  `[Unreleased]` section at the top; assemble its entries immediately before
  the commit from the final diff. Categories, in this order:
  `Backward Incompatible Changes`, `Added`, `Changed`, `Deprecated`, `Removed`,
  `Fixed`, `Security`.
- The core pin is `ghost.version`; bump it with the core release and run
  `xc "core"` to sync `go.mod` and rebuild the embedded assets.
- A release is a plain `vX.Y.Z` tag in this repository plus two stable-named
  archives and a checksum file. `xc "release" X.Y.Z` builds
  `ghost-messenger-desktop-linux-amd64.tar.gz` and
  `ghost-messenger-desktop-windows-amd64.zip`, then publishes them with
  `gh release create`; the tag and release notes carry the version, so
  `/releases/latest/download/<name>` links stay valid between releases. It
  refuses a dirty tree, a `HEAD` that is not tagged, and a core checkout that is
  not at the tag pinned in `ghost.version`.
- The release body is the `CHANGELOG.md` section of the version plus a
  `**Full Changelog**: .../compare/PREV...TAG` line; do not ship the
  GitHub-generated notes.
- Linux is built on Linux with cgo. Windows is cross-compiled from Linux with
  cgo disabled and `-H windowsgui`; test the exe on Windows before announcing
  the release. The flow is mirrored in the core's
  [RELEASING.md](https://github.com/1buran/ghost-messenger/blob/main/RELEASING.md).
- Signing, installers, updates and the macOS artifact are not wired yet.

## Commit & Pull Request Guidelines

- Never commit or push without explicit approval from the user. Prepare the
  changes, show what was done, and wait for the user's go-ahead.
- Before committing Go changes, run `golangci-lint run --fix` and make sure it
  reports 0 issues; also run `GOWORK=off go build -o /dev/null ./...` and
  `GOWORK=off go test ./...`.
- Commit messages follow
  [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/#specification):
  `type: description`, lowercase and imperative (e.g.
  `fix: keep the window hidden on close`, `feat: add system tray`).
- Keep the commit subject within 50 characters.
- Wrap the commit body at 72 characters: hard-wrap every line at a word
  boundary, so no body line is longer than 72 characters.
- Split a change set into thematic commits by slicing what is already on disk:
  never roll the working tree back, hand-craft intermediate file states or
  rewrite commits to make every commit in the series build on its own.
