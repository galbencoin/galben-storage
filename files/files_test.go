// Atomic publication, private reads and simulated storage failures.

package files

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func content(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	check(t, err)
	return string(data)
}

// names returns the entries of a directory in order.
func names(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	check(t, err)
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

func TestPublish(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file")
	if published, err := Publish(path, ".tmp-", []byte("first"), false); !published || err != nil {
		t.Fatal(published, err)
	}
	if published, err := Publish(path, ".tmp-", []byte("second"), false); published || !errors.Is(err, fs.ErrExist) || content(t, path) != "first" {
		t.Fatal("existing file replaced", published, err)
	}
	if published, err := Publish(path, ".tmp-", []byte("third"), true); !published || err != nil || content(t, path) != "third" {
		t.Fatal(published, err)
	}
	info, err := os.Stat(path)
	check(t, err)
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		t.Fatal("unexpected permissions", info.Mode())
	}
	if n := names(t, dir); len(n) != 1 {
		t.Fatal("temporary files left", n)
	}
	if published, err := Publish(filepath.Join(dir, "missing", "file"), ".tmp-", nil, true); published || !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("missing directory", published, err)
	}
}

func TestInterruptedPublication(t *testing.T) {
	stop := errors.New("interrupted")
	for _, replace := range []bool{false, true} {
		dir := t.TempDir()
		path, place := filepath.Join(dir, "file"), os.Link
		if replace {
			check(t, os.WriteFile(path, []byte("old"), 0600))
			place = os.Rename
		}
		before := names(t, dir)
		published, err := publish(path, ".tmp-", []byte("new"), func(tmp, dst string) error {
			info, err := os.Stat(tmp)
			check(t, err)
			if filepath.Dir(tmp) != dir || dst != path || content(t, tmp) != "new" || runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
				t.Fatal("unexpected temporary file", tmp, dst, info.Mode())
			}
			return stop
		}, SyncDir)
		if published || !errors.Is(err, stop) || len(names(t, dir)) != len(before) || replace && content(t, path) != "old" {
			t.Fatal("destination changed", published, err)
		}
		// The file is visible, but its directory entry is not durable yet.
		published, err = publish(path, ".tmp-", []byte("new"), place, func(got string) error {
			if got != dir || content(t, path) != "new" {
				t.Fatal("synchronized before the publication")
			}
			return stop
		})
		if !published || !errors.Is(err, stop) || content(t, path) != "new" || len(names(t, dir)) != 1 {
			t.Fatal("lost publication", published, err)
		}
	}
}

func TestReadPrivate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file")
	check(t, os.WriteFile(path, []byte("secret"), 0600))
	for _, tc := range []struct {
		minimum, maximum int
		want             error
	}{{1, 100, nil}, {6, 6, nil}, {1, 5, ErrSize}, {7, 100, ErrSize}} {
		data, info, err := ReadPrivate(path, tc.minimum, tc.maximum)
		if !errors.Is(err, tc.want) || err == nil && (!bytes.Equal(data, []byte("secret")) || info.Size() != 6) || err != nil && data != nil {
			t.Fatal(tc, data, err)
		}
	}
	if _, _, err := ReadPrivate(filepath.Join(dir, "missing"), 1, 10); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	if _, _, err := ReadPrivate(dir, 1, 1<<20); !errors.Is(err, ErrPrivate) {
		t.Fatal("directory accepted", err)
	}
	if runtime.GOOS == "windows" {
		return
	}
	link := filepath.Join(dir, "link")
	check(t, os.Symlink(path, link))
	if _, _, err := ReadPrivate(link, 1, 100); !errors.Is(err, ErrPrivate) {
		t.Fatal("link accepted", err)
	}
	for _, mode := range []os.FileMode{0640, 0604, 0610, 0601} {
		check(t, os.Chmod(path, mode))
		if _, err := StatPrivate(path); !errors.Is(err, ErrPrivate) {
			t.Fatal(mode, err)
		}
		if _, _, err := ReadPrivate(path, 1, 100); !errors.Is(err, ErrPrivate) {
			t.Fatal(mode, err)
		}
	}
}
