package xplore

import (
	"archive/zip"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
)

const (
	typeVolume = 0
	typeDir    = 1
	typeFile   = 2
)

type entry struct {
	Name        string `json:"n"`
	Type        int    `json:"t"`
	HasChildren bool   `json:"has_children,omitempty"`
	Hidden      bool   `json:"hidden,omitempty"`
	Size        *int64 `json:"size,omitempty"`
	Time        int64  `json:"time,omitempty"`
	Mime        string `json:"mime,omitempty"`
	Label       string `json:"label,omitempty"`
	Mount       string `json:"mount,omitempty"`
	SpaceTotal  uint64 `json:"space_total,omitempty"`
	SpaceFree   uint64 `json:"space_free,omitempty"`
}

func (s *Server) read(w http.ResponseWriter, r *http.Request, q url.Values, cmd, rel string, inShare bool) {
	switch cmd {
	case "list_root":
		total, free := diskSpace(s.cfg.Dir)
		writeJSON(w, http.StatusOK, object{
			"files": []entry{{Name: s.share, Type: typeVolume, HasChildren: true,
				Label: s.share, Mount: "/" + s.share, SpaceTotal: total, SpaceFree: free}},
			"device_name": s.cfg.Name,
			"device_uuid": s.uuid,
			"read_only":   !s.cfg.AllowWrite,
		})
	case "list":
		files := []entry{}
		if inShare {
			files = s.list(rel, q.Get("filter") == "dirs")
		}
		res := object{"files": files, "read_only": !s.cfg.AllowWrite}
		if len(files) == 0 {
			res["empty"] = true
		}
		writeJSON(w, http.StatusOK, res)
	case "exists":
		ok := false
		if inShare {
			_, err := s.root.Stat(rel)
			ok = err == nil
		}
		writeJSON(w, http.StatusOK, object{"exists": ok})
	case "dir_size":
		var size int64
		if inShare {
			fs.WalkDir(s.root.FS(), rel, func(_ string, d fs.DirEntry, err error) error {
				if r.Context().Err() != nil {
					return fs.SkipAll
				}
				if err == nil && d.Type().IsRegular() {
					if i, err := d.Info(); err == nil {
						size += i.Size()
					}
				}
				return nil
			})
		}
		writeJSON(w, http.StatusOK, object{"size": size})
	case "file", "text_file":
		if !inShare {
			http.NotFound(w, r)
			return
		}
		s.sendFile(w, r, q, rel)
	case "zip":
		// The last path element is a made-up archive name.
		if !inShare || rel == "." {
			http.NotFound(w, r)
			return
		}
		s.sendZip(w, path.Dir(rel), q["f"])
	case "res_id", "ext_icon", "thumbnail":
		http.NotFound(w, r)
	default:
		http.Error(w, "Server internal error: Invalid command: "+cmd, http.StatusInternalServerError)
	}
}

func (s *Server) list(rel string, dirsOnly bool) []entry {
	files := []entry{}
	d, err := s.root.Open(rel)
	if err != nil {
		return files
	}
	defer d.Close()
	items, _ := d.ReadDir(-1)
	for _, it := range items {
		sub := path.Join(rel, it.Name())
		info, err := s.root.Stat(sub) // follows links, but never out of the share
		if err != nil {
			continue
		}
		e := entry{Name: it.Name(), Hidden: strings.HasPrefix(it.Name(), ".")}
		switch {
		case info.IsDir():
			e.Type, e.HasChildren = typeDir, s.hasChildren(sub)
		case info.Mode().IsRegular() && !dirsOnly:
			size := info.Size()
			e.Type, e.Size, e.Time, e.Mime = typeFile, &size, info.ModTime().UnixMilli(), mimeOf(it.Name())
		default:
			continue
		}
		files = append(files, e)
	}
	return files
}

func (s *Server) hasChildren(rel string) bool {
	d, err := s.root.Open(rel)
	if err != nil {
		return false
	}
	defer d.Close()
	names, _ := d.Readdirnames(1)
	return len(names) > 0
}

func (s *Server) sendFile(w http.ResponseWriter, r *http.Request, q url.Values, rel string) {
	f, err := s.root.Open(rel)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	ct := q.Get("mime")
	if ct == "" {
		ct = mimeOf(rel)
	}
	if ct == "" {
		ct = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-cache")
	var content io.ReadSeeker = f
	if o := q.Get("offs"); o != "" { // the Android client's way to resume or seek
		off, err := strconv.ParseInt(o, 10, 64)
		if err != nil || off < 0 || off > info.Size() {
			http.Error(w, "Bad offset", http.StatusRequestedRangeNotSatisfiable)
			return
		}
		content = io.NewSectionReader(f, off, info.Size()-off)
	}
	http.ServeContent(w, r, "", info.ModTime(), content)
}

func (s *Server) sendZip(w http.ResponseWriter, dir string, names []string) {
	if len(names) == 0 {
		names = []string{"."}
	}
	w.Header().Set("Content-Type", "application/zip")
	z := zip.NewWriter(w)
	defer z.Close()
	for _, n := range names {
		start := path.Join(dir, path.Clean("/" + n)[1:])
		fs.WalkDir(s.root.FS(), start, func(p string, d fs.DirEntry, err error) error {
			if err != nil || !d.Type().IsRegular() {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			h, err := zip.FileInfoHeader(info)
			if err != nil {
				return nil
			}
			h.Name, h.Method = strings.TrimPrefix(strings.TrimPrefix(p, dir), "/"), zip.Store
			f, err := s.root.Open(p)
			if err != nil {
				return nil
			}
			defer f.Close()
			out, err := z.CreateHeader(h)
			if err != nil {
				return err
			}
			_, err = io.Copy(out, f)
			return err
		})
	}
}
