// Package xplore implements a server speaking the HTTP protocol of the
// X-plore file manager's Wi-Fi sharing. It only uses the standard library.
package xplore

import (
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"hash/fnv"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// DefaultPort is the port X-plore itself uses.
const DefaultPort = 1111

// Config describes what is shared and how.
type Config struct {
	Dir        string   // shared directory
	Name       string   // device name shown to clients; host name if empty
	Password   string   // no password if empty
	AllowWrite bool     // permit upload, rename, delete
	AllowIPs   []string // client addresses to accept; everyone if empty
	Log        func(format string, args ...any)
}

// Server is an http.Handler. Close it to release the shared directory.
type Server struct {
	cfg   Config
	root  *os.Root
	share string
	pass  string
	uuid  int64
}

type object = map[string]any

// New opens cfg.Dir and returns a server for it.
func New(cfg Config) (*Server, error) {
	dir, err := filepath.Abs(cfg.Dir)
	if err != nil {
		return nil, err
	}
	cfg.Dir = dir
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	if cfg.Name == "" {
		cfg.Name, _ = os.Hostname()
	}
	if cfg.Log == nil {
		cfg.Log = func(string, ...any) {}
	}
	share := strings.Trim(filepath.Base(dir), `\/:.`)
	if vol := filepath.VolumeName(dir); share == "" {
		share = strings.Trim(vol, `\/:.`)
	}
	if share == "" {
		share = "files"
	}
	h := fnv.New64a()
	io.WriteString(h, cfg.Name+"\x00"+dir)
	s := &Server{cfg: cfg, root: root, share: share, uuid: int64(h.Sum64() >> 1)}
	if cfg.Password != "" {
		s.pass = PasswordHash(cfg.Password)
	}
	return s, nil
}

// Close releases the shared directory.
func (s *Server) Close() error { return s.root.Close() }

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (w *statusWriter) WriteHeader(c int) {
	if w.code == 0 {
		w.code = c
	}
	w.ResponseWriter.WriteHeader(c)
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (s *Server) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	w := &statusWriter{ResponseWriter: rw}
	q := r.URL.Query()
	s.serve(w, r, q)
	if w.code == 0 {
		w.code = http.StatusOK
	}
	if q.Has("pass") {
		q.Set("pass", "***")
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	s.cfg.Log("%s %s %s?%s range=%q -> %d", host, r.Method, r.URL.Path, q.Encode(), r.Header.Get("Range"), w.code)
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request, q url.Values) {
	if !s.clientAllowed(r) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	cmd := q.Get("cmd")
	if cmd == "" && path.Clean(r.URL.Path) != "/" {
		cmd = "file" // the Android client omits the command for transfers
	}
	if cmd == "" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		io.WriteString(w, "X-plore compatible server. Open it in X-plore, WiFi file access.\n")
		return
	}
	if cmd == "ping" { // sent without credentials while scanning the network
		writeJSON(w, http.StatusOK, object{"ok": true, "api_version": 1, "device_uuid": s.uuid,
			"device_name": s.cfg.Name, "port": localPort(r)})
		return
	}
	if s.pass != "" && !s.authorized(r, q) {
		http.Error(w, "Password required", http.StatusUnauthorized)
		return
	}
	rel, inShare := s.resolve(r.URL.Path)
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		s.read(w, r, q, cmd, rel, inShare)
	case http.MethodPost, http.MethodPut, http.MethodDelete:
		if !s.cfg.AllowWrite {
			writeJSON(w, http.StatusForbidden, object{"ok": false, "err": "Read only"})
			return
		}
		if !inShare || rel == "." {
			writeJSON(w, http.StatusForbidden, object{"ok": false, "err": "Not allowed here"})
			return
		}
		s.write(w, r, q, cmd, rel)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) clientAllowed(r *http.Request) bool {
	// A foreign web page opened on a trusted machine must not drive the server.
	// The Android client puts its device name here, which is not a URL.
	if o := r.Header.Get("Origin"); o == "null" || strings.Contains(o, "://") {
		if u, err := url.Parse(o); err != nil || u.Host != r.Host {
			return false
		}
	}
	if len(s.cfg.AllowIPs) == 0 {
		return true
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(host)
	for _, a := range s.cfg.AllowIPs {
		if b := net.ParseIP(strings.TrimSpace(a)); b != nil && b.Equal(ip) {
			return true
		}
	}
	return false
}

// authorized checks the password hash, which browsers send as a parameter and
// the Android client as the password of unpadded Basic credentials.
func (s *Server) authorized(r *http.Request, q url.Values) bool {
	got := q.Get("pass")
	if b64, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Basic "); ok {
		if b, err := base64.RawStdEncoding.DecodeString(strings.TrimRight(b64, "=")); err == nil {
			_, got, _ = strings.Cut(string(b), ":")
		}
	}
	return subtle.ConstantTimeCompare([]byte(strings.ToLower(got)), []byte(s.pass)) == 1
}

func localPort(r *http.Request) int {
	if a, ok := r.Context().Value(http.LocalAddrContextKey).(*net.TCPAddr); ok {
		return a.Port
	}
	return DefaultPort
}

// resolve maps a request path to a path inside the shared directory.
func (s *Server) resolve(p string) (rel string, ok bool) {
	p = strings.TrimPrefix(path.Clean("/"+p), "/")
	first, rest, _ := strings.Cut(p, "/")
	if first != s.share {
		return "", false
	}
	if rest == "" {
		rest = "."
	}
	return rest, true
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
