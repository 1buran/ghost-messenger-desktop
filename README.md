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

> Status: the shell is in place and runs against the pinned core. Linux and
> Windows release archives are wired; signing and installers are not.

## How it works

- The core embeds the web client and serves it on `127.0.0.1:<random port>`.
- This repository starts the node with `ghost.StartNodeWithContext`, passing a
  listener for OS notifications and a controller for the page's Quit button, and
  loads `http://127.0.0.1:<port>/` in the window.
- The window stays on that origin, so htmx, SSE and the core's request guard
  work exactly as they do in a browser.
- Closing the window hides it to the tray; Quit (the tray, the application menu
  or the page's quit button) goes through Wails' `app.Quit` and stops the node.
- Incoming messages received while the window is hidden in the tray or
  minimized show a desktop notification and raise an unread counter on the tray
  icon; showing or restoring the window resets the counter. On Windows and
  macOS clicking the notification brings the window back.

The page, its assets, storage and network stack stay in the core. This
repository owns only the native shell: the window, the tray, single-instance
behavior and the desktop lifecycle.

## Requirements

- Go 1.27.
- Node and npm to build the core's web assets.
- Linux: GTK and WebKitGTK development packages for the release build; the
  purego backend avoids cgo during development.
- Windows: the WebView2 runtime. The release binary is cross-compiled on Linux
  because Wails' Windows backend is pure Go.
- macOS: Xcode command-line tools.
- `GOPRIVATE=github.com/1buran/*` and a GitHub credential for the private core.
- `upx` to compress the Linux binary.
- `gh`, `zip`, `tar` and `sha256sum` to publish a release.
- Wails v3 is a Go dependency; the `wails3` CLI is not needed for these tasks.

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

Build the stripped desktop binary for the current OS with the core's web
assets embedded, and compress it with UPX on Linux.

```
set -eu

GOWORK="$PWD/.build/go.work" go build -tags production -trimpath \
    -ldflags="-s -w" -o ghost-messenger-desktop .
if [ "$(uname -s)" = Linux ]; then
    upx --best --lzma ghost-messenger-desktop
fi
echo "✅ ./ghost-messenger-desktop"
```

### dev

req: core

Build an unstripped development binary with the core's web assets embedded.
The build omits the `production` tag, so Wails keeps its debug mode and the
WebView devtools; the binary is not stripped or UPX-compressed.

```
set -eu

GOWORK="$PWD/.build/go.work" go build -o ghost-messenger-desktop-dev .
echo "✅ ./ghost-messenger-desktop-dev"
```

### run

req: build

Build and run the desktop client.

```
./ghost-messenger-desktop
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

### release

Inputs: VERSION
req: core

Tag the release commit, build the desktop client for Linux and Windows, and
publish both archives with `gh release create`. The release body is the
`CHANGELOG.md` section of the version plus the compare link to the previous
release. Linux is built natively with cgo; Windows is cross-compiled without
cgo and does not need mingw. Both binaries are stripped before they are
archived; only the Linux binary is compressed with UPX.

```
set -eu

TAG="v${VERSION}"
CORE_VERSION=$(tr -d '[:space:]' < ghost.version)
CORE_DIR=${GHOST_CORE_DIR:-../ghost-messenger}

if [ -n "$(git status --porcelain)" ]; then
    echo "❌ the tree is dirty, commit or stash first"
    exit 1
fi
if [ "$(git describe --exact-match --tags HEAD 2>/dev/null)" != "$TAG" ]; then
    echo "❌ HEAD is not tagged $TAG: tag the release commit first"
    exit 1
fi

CORE_TAG=$(git -C "$CORE_DIR" describe --tags --exact-match 2>/dev/null || true)
if [ "$CORE_TAG" != "$CORE_VERSION" ]; then
    echo "❌ core checkout is at ${CORE_TAG:-$(git -C "$CORE_DIR" rev-parse --short HEAD)}, ghost.version is ${CORE_VERSION}"
    echo "   check out the pinned core tag before building a release"
    exit 1
fi

gh auth status >/dev/null

NOTES=$(mktemp)
trap 'rm -f "$NOTES"' EXIT
awk -v tag="[$TAG]" '
    index($0, "## " tag) == 1 {inside=1; next}
    inside && index($0, "## [") == 1 {exit}
    inside && !started && $0 == "" {next}
    inside {started=1; print}
' CHANGELOG.md > "$NOTES"
if [ ! -s "$NOTES" ]; then
    echo "❌ no CHANGELOG.md section for $TAG"
    exit 1
fi
PREV=$(git describe --tags --abbrev=0 --match 'v[0-9]*' "$TAG^" 2>/dev/null || true)
if [ -n "$PREV" ]; then
    printf '\n**Full Changelog**: https://github.com/1buran/ghost-messenger-desktop/compare/%s...%s\n' \
        "$PREV" "$TAG" >> "$NOTES"
fi

OUT=.build/release
rm -rf "$OUT"
mkdir -p "$OUT"
LDFLAGS="-s -w -X github.com/1buran/ghost-messenger.Version=${CORE_VERSION}"

# Wails on Linux uses cgo and the system WebKitGTK; build this one natively.
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 GOWORK="$PWD/.build/go.work" \
    go build -tags production -trimpath -ldflags="$LDFLAGS" \
    -o "$OUT/ghost-messenger-desktop" .
upx --best --lzma "$OUT/ghost-messenger-desktop"
cp LICENSE "$OUT/LICENSE"
tar -C "$OUT" -czf "$OUT/ghost-messenger-desktop-linux-amd64.tar.gz" \
    ghost-messenger-desktop LICENSE

# Wails' Windows backend is pure Go: no cgo, no mingw, no console window.
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 GOWORK="$PWD/.build/go.work" \
    go build -tags production -trimpath -ldflags="$LDFLAGS -H windowsgui" \
    -o "$OUT/ghost-messenger-desktop.exe" .
cp LICENSE "$OUT/LICENSE"
(cd "$OUT" && zip -q "ghost-messenger-desktop-windows-amd64.zip" \
    ghost-messenger-desktop.exe LICENSE)

(cd "$OUT" && sha256sum \
    "ghost-messenger-desktop-linux-amd64.tar.gz" \
    "ghost-messenger-desktop-windows-amd64.zip" \
    > "ghost-messenger-desktop-SHA256SUMS")

gh release create "$TAG" \
    "$OUT/ghost-messenger-desktop-linux-amd64.tar.gz" \
    "$OUT/ghost-messenger-desktop-windows-amd64.zip" \
    "$OUT/ghost-messenger-desktop-SHA256SUMS" \
    --verify-tag --title "$TAG" --notes-file "$NOTES"
echo "✅ $TAG published with Linux and Windows archives"
```

## Build and run

The normal path is:

```sh
xc "run"
```

`xc "core"` runs the web build in the core checkout, syncs `go.mod` to
`ghost.version`, and writes `.build/go.work`; `xc "build"` then compiles
`./ghost-messenger-desktop` with the core's `static/dist` embedded and, on
Linux, UPX-compresses it. Nothing is copied into this repository; `.build` and
the binary are gitignored.

`xc "dev"` builds `./ghost-messenger-desktop-dev` from the same workspace
without the `production` tag. The binary keeps Wails' debug mode and the WebView
devtools; right-click the page and choose "Inspect Element" to open the native
inspector. The release tasks pass `-tags production`, so their binaries have no
devtools.

The WebKit inspector on Linux lists `/events` as an `eventsource`, but it does
not show the frames in the Network tab. In any inspector, the Console can log
them by subscribing to the event htmx fires after a frame is swapped:

```js
document.body.addEventListener("htmx:sseMessage", e => console.log(e.detail.type, e.detail.data));
```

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

`GOWORK=off go build -o /dev/null ./...` reproduces the consumer path against
the released tag and is still worth running before a commit; it compiles, but
the published module has no `static/dist`, so a binary built that way has no
CSS or JS. `-o /dev/null` discards the executable instead of overwriting
`./ghost-messenger-desktop`; use `xc "build"` for a binary that embeds the
assets.

## Profiles

By default the node stores its data in `~/.ghost-messenger`. The `-u` flag adds
a suffix to that directory and gives the profile its own window and
single-instance lock:

```sh
./ghost-messenger-desktop -u test   # ~/.ghost-messenger-test
```

`GHOST_MESSENGER_STORAGE_PATH` selects a storage directory directly, as in the
core's `cmd/web`, and also starts a separate instance:

```sh
GHOST_MESSENGER_STORAGE_PATH=.ghost-messenger2 ./ghost-messenger-desktop
```

The suffix is limited to letters, digits, `-` and `_`. A path selected by `-u`
takes precedence over `GHOST_MESSENGER_STORAGE_PATH`.

## Packaging and release

`xc "release" X.Y.Z` builds both archives and publishes them with
`gh release create`. It refuses a dirty tree and a `HEAD` that is not tagged
`vX.Y.Z`, and it requires the core checkout to be at the exact tag pinned in
`ghost.version`. The tag must already be pushed because the task calls `gh`
with `--verify-tag`.

The Linux artifact is built natively with cgo and the system WebKitGTK. The
Windows artifact is cross-compiled with cgo disabled: Wails' Windows backend is
pure Go, so no mingw is needed. Both binaries are stripped before they are
archived; only the Linux binary is compressed with UPX. Cross-compiling proves
that the exe builds, not that it runs; smoke-test it on Windows before
announcing the release. macOS is not built yet.

The release publishes three stable-named assets, so
`/releases/latest/download/<name>` always resolves to the latest release:

- `ghost-messenger-desktop-linux-amd64.tar.gz` — the binary and `LICENSE`.
- `ghost-messenger-desktop-windows-amd64.zip` — the exe and `LICENSE`.
- `ghost-messenger-desktop-SHA256SUMS` — digests of both archives.

Cut a release:

1. If the core changed, bump `ghost.version`, run `xc "core"`, and commit
   `ghost.version`, `go.mod` and `go.sum`.
2. Move the `[Unreleased]` entries of `CHANGELOG.md` under
   `## [vX.Y.Z] - YYYY-MM-DD` and leave `[Unreleased]` in place.
3. Commit the changelog, push `main`, tag the release commit and push the tag.
4. Run the release task and check the published assets.

```sh
# After the core bump and the changelog edit:
git add CHANGELOG.md
git commit -m "docs: release vX.Y.Z"
git push origin main
git tag vX.Y.Z
git push origin vX.Y.Z

# The core checkout must be at the pinned tag; this also builds its assets.
xc "release" X.Y.Z

# The asset list and the release body.
gh release view vX.Y.Z --json assets --jq '[.assets[].name]'
gh release view vX.Y.Z --json body --jq .body
```

The release body is the `CHANGELOG.md` section of the version plus the compare
link to the previous release, not the GitHub-generated notes. The binaries
embed the core's `static/dist` from the core checkout; nothing is copied into
this repository.

The Linux binary needs GTK 4 and WebKitGTK 6.0 at runtime; the Windows exe needs
the WebView2 runtime. Signing, installers and the macOS build are not wired
yet. The same runbook is mirrored in the core's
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
