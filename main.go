// Command ghost-messenger-desktop shows the Ghost Messenger web client in a
// native window.
package main

import (
	_ "embed"
	"flag"
	"fmt"
	"hash/fnv"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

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
	appName          = "Ghost Messenger"
	appID            = "com.ghost.messenger.desktop"
	defaultStorage   = ".ghost-messenger"
	storagePathEnv   = "GHOST_MESSENGER_STORAGE_PATH"
	maxProfileSuffix = 64
)

func main() {
	logging.SetLevel(logging.ParseLevel(os.Getenv("GHOST_LOG_LEVEL")))

	var profile string
	flag.Func("u", "storage profile suffix: letters, digits, '-' and '_'", func(value string) error {
		if err := validateProfile(value); err != nil {
			return err
		}
		profile = value
		return nil
	})
	flag.Parse()

	home, _ := os.UserHomeDir()
	storage := storagePath(home, profile)
	appInstanceID := instanceID(storage, filepath.Join(home, defaultStorage))

	title := appName
	if profile != "" {
		title = appName + " 👻 " + profile
	}

	var window *application.WebviewWindow

	app := application.New(application.Options{
		Name:        appName,
		Description: "Decentralized messenger",
		Icon:        appIcon,
		// The window loads the node's loopback origin, so the Wails asset
		// server is not used.
		Assets: application.AssetOptions{Handler: http.NotFoundHandler()},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: appInstanceID,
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
		Name:             "main",
		Title:            title,
		Width:            420,
		Height:           780,
		MinWidth:         360,
		MinHeight:        480,
		BackgroundColour: application.NewRGB(17, 17, 17),
	})

	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		go startNode(app, window, storage)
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
func startNode(app *application.App, window *application.WebviewWindow, storage string) {
	log.Printf("shell: storage %s", storage)
	port := ghost.StartNodeWithContext(app.Context(), storage)
	if port <= 0 {
		app.Dialog.Error().
			SetTitle(appName).
			SetMessage("The node failed to start. See the log for details.").
			Show()
		app.Quit()
		return
	}
	url := fmt.Sprintf("http://127.0.0.1:%d/", port)
	log.Printf("shell: loading %s", url)
	window.SetURL(url)
}

// storagePath resolves the node's storage directory. A profile suffix selects
// a sibling of the default directory; otherwise the environment override and
// the default apply unchanged.
func storagePath(home, profile string) string {
	if profile != "" {
		return filepath.Join(home, defaultStorage+"-"+profile)
	}
	if path, ok := os.LookupEnv(storagePathEnv); ok {
		return filepath.Join(home, path)
	}
	return filepath.Join(home, defaultStorage)
}

// instanceID keeps Wails single-instance behavior per storage directory. The
// default directory keeps the application ID, so existing installations are
// unaffected.
func instanceID(storage, defaultPath string) string {
	if storage == defaultPath {
		return appID
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(storage))
	return appID + ".p" + strconv.FormatUint(h.Sum64(), 16)
}

// validateProfile restricts the suffix to characters that are safe in a path
// component and in a D-Bus name.
func validateProfile(profile string) error {
	if len(profile) > maxProfileSuffix {
		return fmt.Errorf("profile suffix must be at most %d characters", maxProfileSuffix)
	}
	for _, r := range profile {
		switch {
		case r >= 'a' && r <= 'z',
			r >= 'A' && r <= 'Z',
			r >= '0' && r <= '9',
			r == '-', r == '_':
		default:
			return fmt.Errorf("profile suffix contains invalid character %q", r)
		}
	}
	return nil
}
