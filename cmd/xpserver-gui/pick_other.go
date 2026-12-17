//go:build !windows

package main

import (
	"os"
	"os/exec"
	"strings"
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
