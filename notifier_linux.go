//go:build linux

package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	notificationsBusName = "org.freedesktop.Notifications"
	notificationsPath    = "/org/freedesktop/Notifications"
)

// linuxNotifier sends freedesktop notifications directly. Wails' Linux
// notifier always adds a "Default" action button; calling Notify without
// actions keeps the notification card clean.
type linuxNotifier struct {
	conn     *dbus.Conn
	iconPath string
	mu       sync.Mutex
	ids      map[string]uint32
}

// newDesktopNotifier returns the freedesktop notifier; Linux needs no Wails
// notification service.
func newDesktopNotifier(icon []byte) (desktopNotifier, []application.Service) {
	n := &linuxNotifier{ids: make(map[string]uint32)}
	if path, err := writeNotificationIcon(icon); err != nil {
		log.Printf("shell: failed to write notification icon: %v", err)
	} else {
		n.iconPath = path
	}
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		log.Printf("shell: notifications unavailable: %v", err)
	} else {
		n.conn = conn
	}
	return n, nil
}

func (n *linuxNotifier) OnOpen(func()) {}

func (n *linuxNotifier) Notify(id, title, body string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.conn == nil {
		return errors.New("notifications are unavailable")
	}
	hints := map[string]dbus.Variant{
		"category": dbus.MakeVariant("im.received"),
	}
	if n.iconPath != "" {
		hints["image-path"] = dbus.MakeVariant(n.iconPath)
	}
	obj := n.conn.Object(notificationsBusName, dbus.ObjectPath(notificationsPath))
	call := obj.Call(notificationsBusName+".Notify", 0,
		appName,
		n.ids[id],
		n.iconPath,
		title,
		body,
		[]string{},
		hints,
		int32(-1),
	)
	if call.Err != nil {
		return fmt.Errorf("failed to show notification: %w", call.Err)
	}
	var dbusID uint32
	if err := call.Store(&dbusID); err != nil {
		return fmt.Errorf("failed to read notification id: %w", err)
	}
	n.ids[id] = dbusID
	return nil
}

func writeNotificationIcon(icon []byte) (string, error) {
	if len(icon) == 0 {
		return "", nil
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir = filepath.Join(dir, appID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, "icon.png")
	if err := os.WriteFile(path, icon, 0o600); err != nil {
		return "", err
	}
	return path, nil
}
