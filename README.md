# Ghost Messenger Desktop

The desktop client of [Ghost Messenger](https://github.com/1buran/ghost-messenger),
a decentralized messenger built on libp2p.

It is a small Go shell around the existing web client: the core starts the node
and serves the UI on a loopback port, and the shell shows that page in a native
window using the system WebView. It does not bundle Chromium and does not run an
Electron runtime. Wails v3 provides the window, tray, single-instance handling
and application lifecycle.

The core version is pinned in `ghost.version` (`v0.28.0` at the time of writing);
the `core` task syncs `go.mod` to it. Wails is pinned in `go.mod` at `v3.1.0`.

> Status: the shell is in place and runs against the pinned core. Packaging and
> signing are not wired yet.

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
- Node and npm to build the core's web assets.
- Linux: GTK and WebKitGTK development packages, unless the purego backend is
  used.
- Windows: the WebView2 runtime.
- macOS: Xcode command-line tools.
- `GOPRIVATE=github.com/1buran/*` and a GitHub credential for the private core.
- Wails v3; the `wails3` CLI is only needed for packaging.

## Tasks

These are tasks of [xc](https://github.com/joerdav/xc) runner. They run from the
repository root.

### core

Build the core's web assets in the checkout at `../ghost-messenger` (override
with `GHOST_CORE_DIR`), sync `go.mod` to `ghost.version`, and write
`.build/go.work` for the build. The assets stay in the core checkout and are
embedded into the desktop binary; nothing is copied into this repository.

```
set -eu

export GOPRIVATE="${GOPRIVATE:+$GOPRIVATE,}github.com/1buran/*"

VERSION=$(tr -d '[:space:]' < ghost.version)
if [ -z "$VERSION" ]; then
    echo "❌ ghost.version is empty"
    exit 1
fi

CORE_DIR=${GHOST_CORE_DIR:-../ghost-messenger}
if [ ! -d "$CORE_DIR" ]; then
    echo "❌ core checkout not found at ${CORE_DIR}"
    echo "   clone ghost-messenger next to this repository or set GHOST_CORE_DIR"
    exit 1
fi
CORE_DIR=$(cd "$CORE_DIR" && pwd)

if [ -n "$(git -C "$CORE_DIR" status --porcelain)" ]; then
    echo "❌ core checkout is dirty; commit or stash first"
    exit 1
fi

TAG=$(git -C "$CORE_DIR" describe --tags --exact-match 2>/dev/null || true)
if [ "$TAG" != "$VERSION" ]; then
    echo "⚠️ core checkout is at ${TAG:-$(git -C "$CORE_DIR" rev-parse --short HEAD)}, ghost.version is ${VERSION}"
fi

CURRENT=$(GOWORK=off go list -m -f '{{.Version}}' github.com/1buran/ghost-messenger)
if [ "$CURRENT" != "$VERSION" ]; then
    echo "🔄 core ${CURRENT} -> ${VERSION}"
    GOWORK=off go get "github.com/1buran/ghost-messenger@${VERSION}"
    GOWORK=off go mod tidy
fi

if [ ! -d "$CORE_DIR/node_modules" ]; then
    (cd "$CORE_DIR" && npm ci)
fi
(cd "$CORE_DIR" && npm run build)

mkdir -p .build
cat > .build/go.work <<EOF
go 1.27.0

use (
    ..
    $CORE_DIR
)
EOF

echo "✅ core ${VERSION} web assets in ${CORE_DIR}/static/dist"
```

### build

req: core

Build the desktop binary for the current OS with the core's web assets embedded.

```
set -eu

mkdir -p .build/bin
GOWORK="$PWD/.build/go.work" go build -tags production -trimpath \
    -ldflags="-s -w" -o .build/bin/ghost-messenger-desktop .
echo "✅ .build/bin/ghost-messenger-desktop"
```

### run

req: build

Build and run the desktop client.

```
./.build/bin/ghost-messenger-desktop
```

### test

Run the Go tests against the module pinned in `go.mod`.

```
set -eu
GOWORK=off go test ./...
```

### lint

Format and lint the Go code.

```
set -eu
GOWORK=off golangci-lint run --fix
```

### clean

Remove the generated workspace and build output.

```
rm -rf .build
echo "✅ build output removed"
```

## Build and run

The normal path is:

```sh
xc "run"
```

`xc "core"` runs the web build in the core checkout, syncs `go.mod` to
`ghost.version`, and writes `.build/go.work`; `xc "build"` then compiles
`.build/bin/ghost-messenger-desktop` with the core's `static/dist` embedded.
Nothing is copied into this repository; `.build` is gitignored.

For development against a live core checkout, build its assets and use the
maintainer's `~/projects/go.work`:

```sh
cd ~/projects/ghost-messenger
npm run build
cd ~/projects/ghost-messenger-desktop
export GOPRIVATE="${GOPRIVATE:+$GOPRIVATE,}github.com/1buran/*"
go run .
```

```go
// ~/projects/go.work
go 1.27.0

use (
    ./ghost-messenger
    ./ghost-messenger-desktop
)
```

`GOWORK=off go build ./...` reproduces the consumer path against the released
tag and is still worth running before a commit; it compiles, but the published
module has no `static/dist`, so a binary built that way has no CSS or JS.

## Packaging and release

The packaging and signing flow is not wired yet. The release build uses the
assets built by `xc "core"` in the core checkout's `static/dist`; they are
embedded into the binary, not committed. The release will be a plain `vX.Y.Z`
tag in this repository with one artifact per OS, built on that OS: the system
WebView and cgo make cross-compilation unsuitable. The runbook will live here
and in the core's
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
