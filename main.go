// Command ghost-messenger-desktop shows the Ghost Messenger web client in a
// native window.
package main

import (
	_ "embed"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	ghost "github.com/1buran/ghost-messenger"
	"github.com/1buran/ghost-messenger/logging"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed assets/icon.png
var appIcon []byte

//go:embed assets/tray.png
var trayIcon []byte

const (
	appName        = "Ghost Messenger"
	appID          = "com.ghost.messenger.desktop"
	defaultStorage = ".ghost-messenger"
	storagePathEnv = "GHOST_MESSENGER_STORAGE_PATH"
)

const splashHTML = `<!doctype html>
<html>
<head>
<meta charset="utf-8">
<style>
  html, body {
    height: 100%;
    margin: 0;
    background: #111;
    color: #eee;
    font: 14px system-ui, sans-serif;
  }
  body {
    display: grid;
    place-items: center;
  }
</style>
</head>
<body>Starting Ghost Messenger…</body>
</html>`

func main() {
	logging.SetLevel(logging.ParseLevel(os.Getenv("GHOST_LOG_LEVEL")))

	var window *application.WebviewWindow

	app := application.New(application.Options{
		Name:        appName,
		Description: "Decentralized messenger",
		Icon:        appIcon,
		// The window loads the node's loopback origin, so the Wails asset
		// server is not used.
		Assets: application.AssetOptions{Handler: http.NotFoundHandler()},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: appID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				if window != nil {
					window.Show()
					window.Focus()
				}
			},
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		OnShutdown: ghost.StopNode,
	})

	window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:      "main",
		Title:     appName,
		Width:     420,
		Height:    780,
		MinWidth:  360,
		MinHeight: 480,
		HTML:      splashHTML,
	})

	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		go startNode(app, window)
	})

	tray := app.SystemTray.New()
	tray.SetIcon(trayIcon)
	tray.SetTooltip(appName)
	tray.OnClick(func() {
		window.Show()
		window.Focus()
	})

	menu := app.NewMenu()
	menu.Add("Show " + appName).OnClick(func(*application.Context) {
		window.Show()
		window.Focus()
	})
	menu.AddSeparator()
	menu.Add("Quit").OnClick(func(*application.Context) {
		app.Quit()
	})
	tray.SetMenu(menu)
	app.Menu.Set(menu)

	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		window.Hide()
		e.Cancel()
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// startNode starts the core and points the window at its loopback UI.
func startNode(app *application.App, window *application.WebviewWindow) {
	port := ghost.StartNodeWithContext(app.Context(), storagePath())
	if port <= 0 {
		app.Dialog.Error().
			SetTitle(appName).
			SetMessage("The node failed to start. See the log for details.").
			Show()
		app.Quit()
		return
	}
	window.SetURL(fmt.Sprintf("http://127.0.0.1:%d/", port))
}

func storagePath() string {
	home, _ := os.UserHomeDir()
	if path, ok := os.LookupEnv(storagePathEnv); ok {
		return filepath.Join(home, path)
	}
	return filepath.Join(home, defaultStorage)
}
