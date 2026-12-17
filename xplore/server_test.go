package xplore

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setup(t *testing.T, cfg Config) (*httptest.Server, string) {
	t.Helper()
	top := t.TempDir()
	dir := filepath.Join(top, "Мои файлы")
	os.MkdirAll(filepath.Join(dir, "sub", "deep"), 0o755)
	os.WriteFile(filepath.Join(dir, "film.mkv"), []byte("0123456789"), 0o644)
	os.WriteFile(filepath.Join(dir, "empty.txt"), nil, 0o644)
	os.WriteFile(filepath.Join(top, "secret.txt"), []byte("secret"), 0o644)
	cfg.Dir = dir
	s, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	h := httptest.NewServer(s)
	t.Cleanup(func() { h.Close(); s.Close() })
	return h, dir
}

func do(t *testing.T, method, url, body string, hdr ...string) (int, string, http.Header) {
	t.Helper()
	r, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		r.Header.Set(hdr[i], hdr[i+1])
	}
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b), resp.Header
}

const share = "/%D0%9C%D0%BE%D0%B8%20%D1%84%D0%B0%D0%B9%D0%BB%D1%8B"

func TestListing(t *testing.T) {
	h, _ := setup(t, Config{Name: "pc"})
	_, body, _ := do(t, "GET", h.URL+"/?cmd=list_root&filter=dirs", "")
	var root struct {
		Files []map[string]any `json:"files"`
		Name  string           `json:"device_name"`
	}
	if err := json.Unmarshal([]byte(body), &root); err != nil || len(root.Files) != 1 || root.Files[0]["mount"] != "/Мои файлы" || root.Name != "pc" {
		t.Fatalf("list_root: %v %s", err, body)
	}
	_, body, _ = do(t, "GET", h.URL+"/"+share+"?cmd=list", "")
	for _, want := range []string{`"n":"film.mkv"`, `"size":10`, `"size":0`, `"mime":"video/x-matroska"`, `"n":"sub","t":1,"has_children":true`} {
		if !strings.Contains(body, want) {
			t.Errorf("list lacks %s: %s", want, body)
		}
	}
	if _, body, _ = do(t, "GET", h.URL+share+"?cmd=list&filter=dirs", ""); strings.Contains(body, "film") {
		t.Errorf("filter=dirs returned files: %s", body)
	}
}

func TestRange(t *testing.T) {
	h, _ := setup(t, Config{})
	code, body, hdr := do(t, "GET", h.URL+share+"/film.mkv?cmd=file", "", "Range", "bytes=5-")
	if code != 206 || body != "56789" || hdr.Get("Content-Range") != "bytes 5-9/10" {
		t.Fatalf("%d %q %v", code, body, hdr)
	}
}

func TestPassword(t *testing.T) {
	h, _ := setup(t, Config{Password: "abc"})
	if code, _, _ := do(t, "GET", h.URL+"/?cmd=list_root", ""); code != 401 {
		t.Error(code)
	}
	if code, _, _ := do(t, "GET", h.URL+"/?cmd=list_root&pass=dfb1860e03af", ""); code != 200 {
		t.Error(code)
	}
}

func TestClientFilters(t *testing.T) {
	h, _ := setup(t, Config{})
	if code, _, _ := do(t, "GET", h.URL+"/?cmd=list_root", "", "Origin", "http://evil.example"); code != 403 {
		t.Error("foreign origin accepted")
	}
	h2, _ := setup(t, Config{AllowIPs: []string{"192.0.2.1"}})
	if code, _, _ := do(t, "GET", h2.URL+"/?cmd=list_root", ""); code != 403 {
		t.Error("client filter ignored")
	}
}

// Requests as sent by the Android application rather than its web client.
func TestAndroidClient(t *testing.T) {
	h, _ := setup(t, Config{Password: "abc", Name: "pc"})
	code, b, _ := do(t, "GET", h.URL+"/?cmd=ping", "", "Origin", "Phone")
	if code != 200 || !strings.Contains(b, `"api_version":1`) || !strings.Contains(b, `"device_uuid":`) {
		t.Fatal(code, b)
	}
	auth := "Basic " + base64.RawStdEncoding.EncodeToString([]byte("75764ac1:dfb1860e03af"))
	if code, _, _ = do(t, "GET", h.URL+"/?cmd=list_root", "", "Authorization", "Basic NzU3"); code != 401 {
		t.Error("wrong credentials:", code)
	}
	if code, _, _ = do(t, "GET", h.URL+"/?cmd=list_root", "", "Authorization", auth); code != 200 {
		t.Error("credentials refused:", code)
	}
	if code, b, _ = do(t, "GET", h.URL+share+"/film.mkv?offs=7", "", "Authorization", auth); code != 200 || b != "789" {
		t.Error("offs:", code, b)
	}
}

func TestReadNoEscape(t *testing.T) {
	h, _ := setup(t, Config{})
	for _, p := range []string{"/../secret.txt", "/%2e%2e/secret.txt", "/..%5csecret.txt", "/sub/..%2f..%2f..%2fsecret.txt"} {
		if code, body, _ := do(t, "GET", h.URL+share+p+"?cmd=file", ""); code == 200 || body == "secret" {
			t.Errorf("%s: %d %q", p, code, body)
		}
	}
}
