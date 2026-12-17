package main

import (
	"runtime"
	"sync"

	"fyne.io/systray"
)

// tray is the notification area icon with its menu.
type tray struct {
	onOpen, onQuit func()

	mu         sync.Mutex
	tr         *texts
	open, quit *systray.MenuItem // nil until the tray is ready
}

// run shows the icon and serves it until the program ends.
func (t *tray) run() {
	runtime.LockOSThread() // the icon belongs to the thread that created it
	systray.Run(func() {
		systray.SetIcon(trayIcon())
		systray.SetOnTapped(func() { go t.onOpen() })
		t.mu.Lock()
		t.open = systray.AddMenuItem(t.tr.Open, "")
		t.quit = systray.AddMenuItem(t.tr.Quit, "")
		systray.SetTooltip(t.tr.Title)
		open, quit := t.open, t.quit
		t.mu.Unlock()
		go func() {
			for {
				select {
				case <-open.ClickedCh:
					t.onOpen()
				case <-quit.ClickedCh:
					t.onQuit()
				}
			}
		}()
	}, nil)
}

func (t *tray) translate(tr *texts) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.tr = tr
	if t.open != nil {
		t.open.SetTitle(tr.Open)
		t.quit.SetTitle(tr.Quit)
		systray.SetTooltip(tr.Title)
	}
}
