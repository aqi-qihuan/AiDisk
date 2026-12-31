package util

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"strings"
)

const PasswordSalt = "AQI"

func MD5Password(password string) string {
	return MD5(PasswordSalt + password)
}

func MD5(input string) string {
	h := md5.Sum([]byte(input))
	return hex.EncodeToString(h[:])
}

var suffixToType = map[string]string{
	"jpg": "IMG", "jpeg": "IMG", "png": "IMG", "gif": "IMG", "bmp": "IMG",
	"tiff": "IMG", "svg": "IMG", "ico": "IMG", "webp": "IMG", "heic": "IMG",
	"psd": "IMG", "ai": "IMG",
	"mp4": "VIDEO", "avi": "VIDEO", "mkv": "VIDEO", "flv": "VIDEO", "mov": "VIDEO",
	"wmv": "VIDEO", "mpeg": "VIDEO", "rmvb": "VIDEO", "3gp": "VIDEO", "webm": "VIDEO",
	"m4v": "VIDEO", "ts": "VIDEO",
	"mp3": "AUDIO", "wav": "AUDIO", "flac": "AUDIO", "aac": "AUDIO", "ogg": "AUDIO",
	"wma": "AUDIO", "m4a": "AUDIO",
	"doc": "DOC", "docx": "DOC", "pdf": "PDF", "txt": "TXT", "ppt": "PPT",
	"pptx": "PPT", "xls": "EXCEL", "xlsx": "EXCEL", "odt": "DOC", "rtf": "DOC",
	"csv": "CSV", "md": "TXT", "epub": "DOC", "mobi": "DOC", "tex": "DOC",
	"zip": "COMPRESS", "rar": "COMPRESS", "7z": "COMPRESS", "tar": "COMPRESS",
	"gz": "COMPRESS", "bz2": "COMPRESS", "xz": "COMPRESS", "iso": "COMPRESS",
	"exe": "CODE", "bat": "CODE", "sh": "CODE", "apk": "CODE",
}

var imageExts = map[string]bool{
	"jpg": true, "jpeg": true, "png": true, "gif": true, "bmp": true,
	"tiff": true, "svg": true, "ico": true, "webp": true, "heic": true,
}

var extToMIME = map[string]string{
	"jpg": "image/jpeg", "jpeg": "image/jpeg", "png": "image/png",
	"gif": "image/gif", "bmp": "image/bmp", "tiff": "image/tiff",
	"svg": "image/svg+xml", "ico": "image/x-icon", "webp": "image/webp",
	"heic": "image/heic", "pdf": "application/pdf",
	"mp4": "video/mp4", "webm": "video/webm", "avi": "video/x-msvideo",
	"mp3": "audio/mpeg", "wav": "audio/wav", "ogg": "audio/ogg",
	"m4a": "audio/mp4", "flac": "audio/flac",
	"txt": "text/plain; charset=utf-8", "md": "text/markdown; charset=utf-8",
	"csv": "text/csv; charset=utf-8", "json": "application/json",
	"xml": "application/xml", "html": "text/html; charset=utf-8",
	"htm": "text/html; charset=utf-8", "css": "text/css; charset=utf-8",
	"js": "application/javascript", "doc": "application/msword",
	"docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	"xls":  "application/vnd.ms-excel",
	"xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	"ppt":  "application/vnd.ms-powerpoint",
	"pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	"zip":  "application/zip", "gz": "application/gzip", "rar": "application/vnd.rar",
	"7z": "application/x-7z-compressed",
}

// ValidateFileName 校验用户输入的文件名/文件夹名，拒绝空名、路径分隔符与穿越片段
func ValidateFileName(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("文件名不能为空")
	}
	if name == "." || name == ".." {
		return errors.New("文件名不合法")
	}
	if strings.ContainsAny(name, "/\\\x00") {
		return errors.New("文件名不能包含路径分隔符")
	}
	if len(name) > 255 {
		return errors.New("文件名过长")
	}
	return nil
}

func GetMIMEType(suffix string) string {
	suffix = strings.ToLower(strings.TrimPrefix(suffix, "."))
	if mime, ok := extToMIME[suffix]; ok {
		return mime
	}
	return "application/octet-stream"
}

func IsImage(suffix string) bool {
	suffix = strings.ToLower(strings.TrimPrefix(suffix, "."))
	return imageExts[suffix]
}

func DetectFileType(suffix string) string {
	suffix = strings.ToLower(strings.TrimPrefix(suffix, "."))
	if t, ok := suffixToType[suffix]; ok {
		return t
	}
	return "COMMON"
}

func RandomString(n int) string {
	const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[utilRand()%len(letters)]
	}
	return string(b)
}

var seed int64

func utilRand() int {
	seed++
	return int(seed)
}
