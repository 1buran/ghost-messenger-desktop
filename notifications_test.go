package main

import (
	"bytes"
	"image/color"
	"image/png"
	"testing"
)

type sentNotification struct {
	id    string
	title string
	body  string
}

type fakeDesktopNotifier struct {
	sent []sentNotification
}

func (f *fakeDesktopNotifier) Notify(id, title, body string) error {
	f.sent = append(f.sent, sentNotification{id: id, title: title, body: body})
	return nil
}

func (f *fakeDesktopNotifier) OnOpen(func()) {}

func TestWindowOnScreen(t *testing.T) {
	tests := []struct {
		visible   bool
		minimized bool
		want      bool
	}{
		{visible: true, minimized: false, want: true},
		{visible: true, minimized: true, want: false},
		{visible: false, minimized: false, want: false},
		{visible: false, minimized: true, want: false},
	}
	for _, tt := range tests {
		if got := windowOnScreen(tt.visible, tt.minimized); got != tt.want {
			t.Fatalf("❌ windowOnScreen(%v, %v) = %v, want %v", tt.visible, tt.minimized, got, tt.want)
		}
	}
}

func TestDesktopNotificationsOnlyWhileNotOnScreen(t *testing.T) {
	onScreen := true
	notifier := &fakeDesktopNotifier{}
	var badges []int
	n := &desktopNotifications{
		isShown:  func() bool { return onScreen },
		setBadge: func(count int) { badges = append(badges, count) },
		notifier: notifier,
	}

	n.notify(notificationEvent{alias: "Alice", text: "hi", peer: "peer-1"})
	if len(notifier.sent) != 0 || n.unread != 0 || len(badges) != 0 {
		t.Fatalf("❌ visible window notified: sent=%v unread=%d badges=%v", notifier.sent, n.unread, badges)
	}

	onScreen = false
	n.notify(notificationEvent{alias: "Alice", text: "hi", peer: "peer-1"})
	n.notify(notificationEvent{alias: "", text: "photo", peer: "peer-2"})

	want := []sentNotification{
		{id: "msg:peer-1", title: "Alice", body: "hi"},
		{id: "msg:peer-2", title: appName, body: "photo"},
	}
	if len(notifier.sent) != len(want) {
		t.Fatalf("❌ sent %d notifications, want %d", len(notifier.sent), len(want))
	}
	for i := range want {
		if notifier.sent[i] != want[i] {
			t.Fatalf("❌ notification %d = %+v, want %+v", i, notifier.sent[i], want[i])
		}
	}
	if n.unread != 2 {
		t.Fatalf("❌ unread = %d, want 2", n.unread)
	}
	if len(badges) != 2 || badges[0] != 1 || badges[1] != 2 {
		t.Fatalf("❌ badge updates = %v, want [1 2]", badges)
	}

	n.setUnread(0)
	if n.unread != 0 || len(badges) != 3 || badges[2] != 0 {
		t.Fatalf("❌ reset left unread=%d badges=%v", n.unread, badges)
	}
}

func TestBadgeIconDrawsCounter(t *testing.T) {
	for _, count := range []int{1, 42, 120} {
		data, err := badgeIcon(trayIcon, count)
		if err != nil {
			t.Fatalf("❌ badgeIcon(%d): %v", count, err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("❌ decode badge %d: %v", count, err)
		}
		if img.Bounds().Dx() != 32 || img.Bounds().Dy() != 32 {
			t.Fatalf("❌ badge %d size = %dx%d, want 32x32", count, img.Bounds().Dx(), img.Bounds().Dy())
		}
		var red, white bool
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
				c := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
				red = red || c == badgeRed
				white = white || c == badgeWhite
			}
		}
		if !red || !white {
			t.Fatalf("❌ badge %d has red=%v white=%v, want both", count, red, white)
		}
	}
}
