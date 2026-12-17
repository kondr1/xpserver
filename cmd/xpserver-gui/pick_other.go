//go:build !windows

package main

import (
	"os/exec"
	"strings"
)

// pickFolder asks with whichever dialog tool the desktop provides.
func pickFolder() string {
	for _, c := range [][]string{
		{"zenity", "--file-selection", "--directory"},
		{"kdialog", "--getexistingdirectory"},
	} {
		if _, err := exec.LookPath(c[0]); err == nil {
			out, _ := exec.Command(c[0], c[1:]...).Output()
			return strings.TrimSpace(string(out))
		}
	}
	return ""
}
