package xplore

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"strconv"
	"time"
)

func (s *Server) write(w http.ResponseWriter, r *http.Request, q url.Values, cmd, rel string) {
	var err error
	res := object{}
	switch r.Method + " " + cmd {
	case "POST file":
		want, perr := strconv.ParseInt(q.Get("size"), 10, 64)
		if perr != nil {
			want = r.ContentLength
		}
		if err = s.root.MkdirAll(path.Dir(rel), 0o755); err != nil {
			break
		}
		var n int64
		n, err = s.receive(r.Body, rel, want, q.Get("file_date"))
		res["length"] = n
	case "POST text_file":
		var n int64
		n, err = s.receive(r.Body, rel, r.ContentLength, "")
		res["length"] = n
	case "PUT new_dir":
		err = s.root.Mkdir(rel, 0o755)
	case "PUT rename":
		dst, ok := s.resolve(q.Get("n"))
		if !ok || dst == "." {
			err = errors.New("destination is outside of the share")
		} else if a, aerr := s.root.Stat(rel); aerr != nil {
			err = aerr
		} else if b, berr := s.root.Stat(dst); berr == nil && !os.SameFile(a, b) {
			err = errors.New("destination exists")
		} else {
			err = s.root.Rename(rel, dst)
		}
	case "DELETE delete":
		if _, err = s.root.Lstat(rel); err == nil {
			err = s.root.RemoveAll(rel)
		}
	default:
		http.Error(w, "Server internal error: Invalid command: "+cmd, http.StatusInternalServerError)
		return
	}
	res["ok"] = err == nil
	if err != nil {
		res["err"] = err.Error()
		s.cfg.Log("%s %s: %v", cmd, rel, err)
	}
	_, res["vol_free_space"] = diskSpace(s.cfg.Dir)
	writeJSON(w, http.StatusOK, res)
}

// receive stores an upload under a temporary name, so that an interrupted
// transfer never leaves a damaged file or destroys an existing one.
func (s *Server) receive(body io.Reader, rel string, want int64, date string) (int64, error) {
	if info, err := s.root.Stat(rel); err == nil && info.IsDir() {
		return 0, errors.New("a folder with this name exists")
	}
	tmp := path.Join(path.Dir(rel), fmt.Sprintf(".xp-upload-%d.tmp", time.Now().UnixNano()))
	f, err := s.root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(f, body)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && want >= 0 && n != want {
		err = fmt.Errorf("incomplete transfer: %d of %d bytes", n, want)
	}
	if err == nil {
		if ms, perr := strconv.ParseInt(date, 10, 64); perr == nil && ms > 0 {
			t := time.UnixMilli(ms)
			s.root.Chtimes(tmp, t, t)
		}
		err = s.root.Rename(tmp, rel)
	}
	if err != nil {
		s.root.Remove(tmp)
	}
	return n, err
}
