package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"

	"github.com/kondr1/xpserver/xplore"
)

// settings are remembered between runs. The password and the permission to
// modify files are left out on purpose: both have to be given anew each time.
type settings struct {
	Dir   string `json:"dir"`
	Allow string `json:"allow"`
	Port  string `json:"port"`
	Lang  string `json:"lang"`
	Theme string `json:"theme,omitempty"` // "dark", "light" or empty to follow the system
}

func dataFile(name string) string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	dir = filepath.Join(dir, "xplore-server")
	if os.MkdirAll(dir, 0o700) != nil {
		return ""
	}
	return filepath.Join(dir, name)
}

func loadSettings() settings {
	var s settings
	if b, err := os.ReadFile(dataFile("settings.json")); err == nil {
		json.Unmarshal(b, &s)
	}
	if s.Port == "" {
		s.Port = strconv.Itoa(xplore.DefaultPort)
	}
	if translations[s.Lang] == nil {
		s.Lang = matchLanguage(systemLocale())
	}
	return s
}

func (s settings) dark() bool {
	return s.Theme == "dark" || s.Theme == "" && systemDark()
}

func (s settings) save() error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dataFile("settings.json"), b, 0o600)
}
