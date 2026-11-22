# Ghost Messenger Desktop

The desktop client of [Ghost Messenger](https://github.com/1buran/ghost-messenger),
a decentralized messenger built on libp2p.

It is a small Go shell around the existing web client: the core starts the node
and serves the UI on a loopback port, and the shell shows that page in a native
window using the system WebView. It does not bundle Chromium and does not run an
Electron runtime. Wails v3 provides the window, tray, single-instance handling
and application lifecycle.

> Status: the repository is being initialized. The shell, packaging and release
> flow are not wired yet; the commands below describe the intended build once
> `main.go` lands.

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

```sh
export GOPRIVATE="${GOPRIVATE:+$GOPRIVATE,}github.com/1buran/*"
go build ./...
go test ./...
go run .
```

For development against a checkout of the core, add both modules to a `go.work`
outside this repository:

```go
// ~/projects/go.work
go 1.27.0

use (
    ./ghost-messenger
    ./ghost-messenger-desktop
)
```

Then `go run .` uses the live core. `GOWORK=off go build ./...` reproduces the
consumer path against the released tag; run it before committing.

## Packaging and release

The packaging and signing flow is not wired yet. The release will be a plain
`vX.Y.Z` tag in this repository with one artifact per OS, built on that OS: the
system WebView and cgo make cross-compilation unsuitable. The runbook will live
here and in the core's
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
