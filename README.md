# Ghost Messenger Desktop

The desktop client of [Ghost Messenger](https://github.com/1buran/ghost-messenger),
a decentralized messenger built on libp2p.

It is a small Go shell around the existing web client: the core starts the node
and serves the UI on a loopback port, and the shell shows that page in a native
window using the system WebView. It does not bundle Chromium and does not run an
Electron runtime. Wails v3 provides the window, tray, single-instance handling
and application lifecycle.

The module pins the core in `go.mod` (`v0.28.0` at the time of writing) and
Wails `v3.1.0`.

> Status: the shell is in place and runs against a core checkout. Packaging and
> the release flow are not wired yet.

## How it works

- The core embeds the web client and serves it on `127.0.0.1:<random port>`.
- This repository starts the node with `ghost.StartNodeWithContext` and loads
  `http://127.0.0.1:<port>/` in the window.
- The window stays on that origin, so htmx, SSE and the core's request guard
  work exactly as they do in a browser.
- Closing the window hides it to the tray; Quit stops the node.

The page, its assets, storage and network stack stay in the core. This
repository owns only the native shell: the window, the tray, single-instance
behavior and the desktop lifecycle.

## Requirements

- Go 1.27.
- Linux: GTK and WebKitGTK development packages, unless the purego backend is
  used.
- Windows: the WebView2 runtime.
- macOS: Xcode command-line tools.
- `GOPRIVATE=github.com/1buran/*` and a GitHub credential for the private core.
- Wails v3; the `wails3` CLI is only needed for packaging.

## Build and run

The core's generated web assets (`static/dist`) are embedded at build time and
are not part of the released Go module yet. A build against the published
module compiles, but the window shows the page without CSS or JS. Local runs
therefore use a `go.work` with a core checkout whose assets are built:

```sh
cd ~/projects/ghost-messenger
npm run build
cd ~/projects/ghost-messenger-desktop
export GOPRIVATE="${GOPRIVATE:+$GOPRIVATE,}github.com/1buran/*"
go build ./...
go test ./...
go run .
```

`~/projects/go.work` has to include both modules:

```go
// ~/projects/go.work
go 1.27.0

use (
    ./ghost-messenger
    ./ghost-messenger-desktop
)
```

Then `go run .` uses the live core. `GOWORK=off go build ./...` reproduces the
consumer path against the released tag and is still worth running before a
commit; it compiles, but until the core packages `static/dist` into the module
the resulting window has no CSS or JS.

## Packaging and release

The packaging and signing flow is not wired yet. The release build has to use a
core checkout with `static/dist` built — the same assets the Android AAR
carries — because the released Go module does not include them yet. The release
will be a plain `vX.Y.Z` tag in this repository with one artifact per OS, built
on that OS: the system WebView and cgo make cross-compilation unsuitable. The
runbook will live here and in the core's
[RELEASING.md](https://github.com/1buran/ghost-messenger/blob/main/RELEASING.md).

## Related repositories

- [ghost-messenger](https://github.com/1buran/ghost-messenger) — the core, the
  web client and the node.
- [ghost-messenger-android](https://github.com/1buran/ghost-messenger-android) —
  the Android app and the F-Droid repository.
- [ghost-messenger-sdk](https://github.com/1buran/ghost-messenger-sdk) — the Go
  SDK for bots and other clients.

## License

MIT. See [LICENSE](LICENSE).
