package service

import (
	"testing"

	"github.com/aqi/AqiCloud-Agent/internal/util"
)

func TestChunkFileExt(t *testing.T) {
	cases := map[string]string{
		"big.bin":        "bin",
		"archive.tar.gz": "gz",
		"noext":          "",
		"UPPER.PDF":      "PDF",
		"中文 文档.md":       "md",
	}
	for name, want := range cases {
		if got := chunkFileExt(name); got != want {
			t.Errorf("chunkFileExt(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestChunkExtDetectAndMIME(t *testing.T) {
	ext := chunkFileExt("photo.PNG")
	if util.DetectFileType(ext) != "IMG" {
		t.Errorf("DetectFileType(%q) = %q, want IMG", ext, util.DetectFileType(ext))
	}
	if util.GetMIMEType(ext) != "image/png" {
		t.Errorf("GetMIMEType(%q) = %q, want image/png", ext, util.GetMIMEType(ext))
	}
	txtExt := chunkFileExt("notes.txt")
	if util.GetMIMEType(txtExt) != "text/plain; charset=utf-8" {
		t.Errorf("GetMIMEType(%q) = %q", txtExt, util.GetMIMEType(txtExt))
	}
}
