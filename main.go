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

	notifier, services := newDesktopNotifier(appIcon)

	var window *application.WebviewWindow
	var notifications *desktopNotifications

	app := application.New(application.Options{
		Name:        appName,
		Description: "Decentralized messenger",
		Icon:        appIcon,
		// The window loads the node's loopback origin, so the Wails asset
		// server is not used.
		Assets:   application.AssetOptions{Handler: http.NotFoundHandler()},
		Services: services,
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: appInstanceID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				if window != nil {
					showWindow(window, notifications)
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

	tray := app.SystemTray.New()
	tray.SetIcon(trayIcon)
	tray.SetTooltip(appName)

	notifications = newDesktopNotifications(
		func() bool { return windowOnScreen(window.IsVisible(), window.IsMinimised()) },
		trayBadge(tray),
		notifier,
	)
	notifier.OnOpen(func() {
		showWindow(window, notifications)
	})
	resetUnread := func(*application.WindowEvent) {
		notifications.Reset()
	}
	window.OnWindowEvent(events.Common.WindowFocus, resetUnread)
	window.OnWindowEvent(events.Common.WindowRestore, resetUnread)
	window.OnWindowEvent(events.Common.WindowUnMinimise, resetUnread)

	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		go startNode(
			app,
			window,
			storage,
			notifications,
			desktopController{app: app},
		)
	})

	tray.OnClick(func() {
		showWindow(window, notifications)
	})

	menu := app.NewMenu()
	menu.Add("Show " + appName).OnClick(func(*application.Context) {
		showWindow(window, notifications)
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
func startNode(
	app *application.App,
	window *application.WebviewWindow,
	storage string,
	listener ghost.AppMessageListener,
	controller ghost.DesktopAppController,
) {
	log.Printf("shell: storage %s", storage)
	port := ghost.StartNodeWithContext(app.Context(), storage, listener, controller)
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

// desktopController turns the page's quit request into Wails' own shutdown.
type desktopController struct {
	app *application.App
}

// Quit implements ghost.DesktopAppController.
func (c desktopController) Quit() {
	c.app.Quit()
}

// showWindow brings the messenger back from the tray and clears the unread
// counter.
func showWindow(window *application.WebviewWindow, notifications *desktopNotifications) {
	window.Show()
	window.Focus()
	if notifications != nil {
		notifications.Reset()
	}
}

// trayBadge updates the tray icon and tooltip to show the unread count.
func trayBadge(tray *application.SystemTray) func(int) {
	return func(count int) {
		if count <= 0 {
			tray.SetIcon(trayIcon)
			tray.SetTooltip(appName)
			return
		}
		icon, err := badgeIcon(trayIcon, count)
		if err != nil {
			log.Printf("shell: failed to render tray badge: %v", err)
		} else {
			tray.SetIcon(icon)
		}
		tray.SetTooltip(fmt.Sprintf("%s — %d unread", appName, count))
	}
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
