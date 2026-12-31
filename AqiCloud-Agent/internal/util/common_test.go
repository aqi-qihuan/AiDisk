package util

import (
	"strings"
	"testing"
)

func TestValidateFileName(t *testing.T) {
	valid := []string{"a.txt", "中文 空格.md", "emoji-🚀.png", "a_b-c.tar.gz"}
	for _, name := range valid {
		if err := ValidateFileName(name); err != nil {
			t.Errorf("expected valid filename %q, got error: %v", name, err)
		}
	}

	invalid := []string{
		"", "   ", ".", "..", "../evil.txt", "dir/file.txt", `dir\file.txt`,
		"a\x00b", strings.Repeat("a", 256),
	}
	for _, name := range invalid {
		if err := ValidateFileName(name); err == nil {
			t.Errorf("expected invalid filename %q to be rejected", name)
		}
	}
}

func TestGetMIMEType(t *testing.T) {
	cases := map[string]string{
		"txt":         "text/plain; charset=utf-8",
		".TXT":        "text/plain; charset=utf-8",
		"md":          "text/markdown; charset=utf-8",
		"png":         "image/png",
		"pdf":         "application/pdf",
		"docx":        "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"unknown-ext": "application/octet-stream",
	}
	for suffix, want := range cases {
		if got := GetMIMEType(suffix); got != want {
			t.Errorf("GetMIMEType(%q) = %q, want %q", suffix, got, want)
		}
	}
}
