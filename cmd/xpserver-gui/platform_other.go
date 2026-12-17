//go:build !windows

package main

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"

	"gioui.org/app"
	"github.com/godbus/dbus/v5"
)

// pickFolder asks with whichever dialog tool the desktop provides.
func pickFolder(title string) string {
	for _, c := range [][]string{
		{"zenity", "--file-selection", "--directory", "--title", title},
		{"kdialog", "--title", title, "--getexistingdirectory"},
	} {
		if _, err := exec.LookPath(c[0]); err == nil {
			out, _ := exec.Command(c[0], c[1:]...).Output()
			return strings.TrimSpace(string(out))
		}
	}
	return ""
}

func systemLocale() string {
	for _, v := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if l := os.Getenv(v); l != "" {
			return l
		}
	}
	return ""
}

// busCall asks a desktop service, giving up soon if it does not answer.
func busCall(dest, path, method string, result any, args ...any) error {
	conn, err := dbus.SessionBus()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	return conn.Object(dest, dbus.ObjectPath(path)).CallWithContext(ctx, method, 0, args...).Store(result)
}

func systemDark() bool {
	var v dbus.Variant
	err := busCall("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop",
		"org.freedesktop.portal.Settings.Read", &v, "org.freedesktop.appearance", "color-scheme")
	if err != nil {
		return false
	}
	if inner, ok := v.Value().(dbus.Variant); ok {
		v = inner
	}
	scheme, _ := v.Value().(uint32)
	return scheme == 1
}

// trayAvailable reports whether the desktop shows tray icons. Some do not, and
// a hidden window could not be brought back there.
func trayAvailable() bool {
	var ok bool
	err := busCall("org.freedesktop.DBus", "/org/freedesktop/DBus",
		"org.freedesktop.DBus.NameHasOwner", &ok, "org.kde.StatusNotifierWatcher")
	return err == nil && ok
}

// titleBar follows the system theme by itself here.
type titleBar struct{}

func (*titleBar) attach(app.ViewEvent) {}
func (*titleBar) setDark(bool)         {}
