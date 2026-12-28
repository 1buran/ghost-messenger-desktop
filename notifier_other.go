//go:build !linux

package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

type wailsNotifier struct {
	ns *notifications.NotificationService
}

func newDesktopNotifier([]byte) (desktopNotifier, []application.Service) {
	ns := notifications.New()
	return &wailsNotifier{ns: ns}, []application.Service{application.NewService(ns)}
}

func (n *wailsNotifier) Notify(id, title, body string) error {
	return n.ns.SendNotification(notifications.NotificationOptions{
		ID:       id,
		Title:    title,
		Body:     body,
		ThreadID: id,
	})
}

func (n *wailsNotifier) OnOpen(fn func()) {
	n.ns.OnNotificationResponse(func(result notifications.NotificationResult) {
		if result.Error != nil {
			log.Printf("shell: notification response failed: %v", result.Error)
			return
		}
		if fn != nil && result.Response.ActionIdentifier == notifications.DefaultActionIdentifier {
			fn()
		}
	})
}
