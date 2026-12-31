package service

import "testing"

func TestDedupFileName(t *testing.T) {
	cases := []struct {
		name  string
		index int
		want  string
	}{
		{"a.txt", 1, "a(1).txt"},
		{"a.txt", 2, "a(2).txt"},
		{"noext", 1, "noext(1)"},
		{"archive.tar.gz", 1, "archive.tar(1).gz"},
		{"中文 名字.md", 3, "中文 名字(3).md"},
	}
	for _, c := range cases {
		if got := dedupFileName(c.name, c.index); got != c.want {
			t.Errorf("dedupFileName(%q, %d) = %q, want %q", c.name, c.index, got, c.want)
		}
	}
}
