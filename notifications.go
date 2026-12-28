package main

import "log"

// desktopNotifier sends an OS notification and reports when the user activates
// it.
type desktopNotifier interface {
	Notify(id, title, body string) error
	OnOpen(func())
}

// notificationEvent is one incoming message handed to the notification worker.
type notificationEvent struct {
	alias string
	text  string
	peer  string
}

// desktopNotifications turns incoming messages into OS notifications and keeps
// the tray unread badge while the window is hidden in the tray or minimized.
// The worker goroutine owns the unread count, so callers never touch it or the
// tray icon directly.
type desktopNotifications struct {
	isShown  func() bool
	setBadge func(int)
	notifier desktopNotifier
	incoming chan notificationEvent
	reset    chan struct{}
	unread   int
}

// windowOnScreen reports whether the messenger window is actually in front of
// the user; a minimized window still counts as visible to the OS, but its
// messages should notify.
func windowOnScreen(visible, minimized bool) bool {
	return visible && !minimized
}

func newDesktopNotifications(isShown func() bool, setBadge func(int), notifier desktopNotifier) *desktopNotifications {
	n := &desktopNotifications{
		isShown:  isShown,
		setBadge: setBadge,
		notifier: notifier,
		incoming: make(chan notificationEvent, 64),
		reset:    make(chan struct{}, 1),
	}
	go n.run()
	return n
}

// OnIncomingMessage implements ghost.AppMessageListener. The node calls it
// from its message goroutines, so the event is queued without blocking.
func (n *desktopNotifications) OnIncomingMessage(alias, text, peer string) {
	select {
	case n.incoming <- notificationEvent{alias: alias, text: text, peer: peer}:
	default:
	}
}

// Reset clears the unread count; the shell calls it when the window comes back
// from the tray or is restored from minimized.
func (n *desktopNotifications) Reset() {
	select {
	case n.reset <- struct{}{}:
	default:
	}
}

func (n *desktopNotifications) run() {
	for {
		select {
		case event := <-n.incoming:
			n.notify(event)
		case <-n.reset:
			n.setUnread(0)
		}
	}
}

func (n *desktopNotifications) notify(event notificationEvent) {
	if n.isShown() {
		return
	}
	n.setUnread(n.unread + 1)
	title := event.alias
	if title == "" {
		title = appName
	}
	if err := n.notifier.Notify("msg:"+event.peer, title, event.text); err != nil {
		log.Printf("shell: failed to send notification: %v", err)
	}
}

func (n *desktopNotifications) setUnread(count int) {
	if n.unread == count {
		return
	}
	n.unread = count
	n.setBadge(count)
}
