package agent

import (
	"path/filepath"
	"testing"
)

func TestSafePath(t *testing.T) {
	cases := []struct {
		root, in, want string
		wantErr        bool
	}{
		{root: "/", in: "/etc/passwd", want: "/etc/passwd"},
		{root: "/tmp/r", in: "/sub/file.txt", want: "/tmp/r/sub/file.txt"},
		{root: "/tmp/r", in: "/", want: "/tmp/r"},
		{root: "/tmp/r", in: "/../etc/passwd", wantErr: true},
		{root: "/tmp/r", in: "/sub/../../etc", wantErr: true},
	}
	for _, c := range cases {
		got, err := safePath(c.root, c.in)
		if c.wantErr {
			if err == nil {
				t.Fatalf("safePath(%q,%q) = %q, want error", c.root, c.in, got)
			}
			continue
		}
		if err != nil {
			t.Fatalf("safePath(%q,%q) error: %v", c.root, c.in, err)
		}
		if filepath.Clean(got) != filepath.Clean(c.want) {
			t.Fatalf("safePath(%q,%q) = %q, want %q", c.root, c.in, got, c.want)
		}
	}
}
