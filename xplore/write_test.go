package xplore

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestWriteNoEscape(t *testing.T) {
	h, dir := setup(t, Config{AllowWrite: true})
	do(t, "PUT", h.URL+share+"/film.mkv?cmd=rename&n=/../stolen.mkv", "")
	do(t, "PUT", h.URL+share+"/film.mkv?cmd=rename&n="+share+"/..%5cstolen.mkv", "")
	do(t, "DELETE", h.URL+share+"?cmd=delete", "")
	do(t, "DELETE", h.URL+share+"/..%5csecret.txt?cmd=delete", "")
	// A backslash is an ordinary name character outside Windows, so the second
	// rename may succeed there, but only within the share.
	var outside []string
	items, _ := os.ReadDir(filepath.Dir(dir))
	for _, it := range items {
		outside = append(outside, it.Name())
	}
	if want := []string{"secret.txt", filepath.Base(dir)}; !slices.Equal(outside, want) {
		t.Errorf("next to the share: %q, want %q", outside, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "sub", "deep")); err != nil {
		t.Error("share contents deleted:", err)
	}
}

func TestWrite(t *testing.T) {
	h, dir := setup(t, Config{AllowWrite: true})
	if _, b, _ := do(t, "POST", h.URL+share+"/up.txt?cmd=file&size=5&file_date=1700000000000", "hello"); !strings.Contains(b, `"ok":true`) {
		t.Fatal(b)
	}
	if i, err := os.Stat(filepath.Join(dir, "up.txt")); err != nil || i.ModTime().UnixMilli() != 1700000000000 {
		t.Error(i, err)
	}
	if _, b, _ := do(t, "POST", h.URL+share+"/up.txt?cmd=file&size=9", "bad"); !strings.Contains(b, `"ok":false`) {
		t.Error(b)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "up.txt")); string(b) != "hello" {
		t.Errorf("broken upload replaced file: %q", b)
	}
	do(t, "PUT", h.URL+share+"/new?cmd=new_dir", "")
	if _, b, _ := do(t, "PUT", h.URL+share+"/up.txt?cmd=rename&n="+share+"/film.mkv", ""); !strings.Contains(b, `"ok":false`) {
		t.Error("rename overwrote a file")
	}
	do(t, "PUT", h.URL+share+"/up.txt?cmd=rename&n="+share+"/new/moved.txt", "")
	if _, err := os.Stat(filepath.Join(dir, "new", "moved.txt")); err != nil {
		t.Error(err)
	}
	do(t, "DELETE", h.URL+share+"/new?cmd=delete", "")
	if _, err := os.Stat(filepath.Join(dir, "new")); err == nil {
		t.Error("not deleted")
	}
	if m, _ := filepath.Glob(filepath.Join(dir, ".xp-upload*")); len(m) != 0 {
		t.Error("leftovers", m)
	}
}

func TestReadOnly(t *testing.T) {
	h, dir := setup(t, Config{})
	if code, _, _ := do(t, "DELETE", h.URL+share+"/film.mkv?cmd=delete", ""); code != 403 {
		t.Error(code)
	}
	if _, err := os.Stat(filepath.Join(dir, "film.mkv")); err != nil {
		t.Error(err)
	}
}

// The Android client omits both the command and the size.
func TestAndroidUpload(t *testing.T) {
	h, dir := setup(t, Config{AllowWrite: true})
	if _, b, _ := do(t, "POST", h.URL+share+"/a/b/new.txt?file_date=1700000000000", "data"); !strings.Contains(b, `"ok":true`) {
		t.Error("upload:", b)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "a", "b", "new.txt")); string(got) != "data" {
		t.Errorf("uploaded %q", got)
	}
}
