package xplore

import (
	"mime"
	"path"
	"strings"
)

// Types the system tables often lack or get wrong.
var extraTypes = map[string]string{
	".mkv": "video/x-matroska", ".mp4": "video/mp4", ".avi": "video/x-msvideo", ".ts": "video/mp2ts",
	".m2ts": "video/mp2ts", ".webm": "video/webm", ".mov": "video/quicktime", ".mp3": "audio/mpeg",
	".flac": "audio/flac", ".m3u": "audio/x-mpegurl", ".m3u8": "application/x-mpegurl",
	".srt": "application/x-subrip", ".txt": "text/plain", ".jpg": "image/jpeg", ".png": "image/png",
	".zip": "application/zip", ".apk": "application/vnd.android.package-archive",
}

func mimeOf(name string) string {
	ext := strings.ToLower(path.Ext(name))
	if t, ok := extraTypes[ext]; ok {
		return t
	}
	t, _, _ := mime.ParseMediaType(mime.TypeByExtension(ext))
	return t
}
