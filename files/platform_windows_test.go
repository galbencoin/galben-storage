// Access control lists of private files on Windows.

package files

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

// setAccess replaces the access control list of a file.
func setAccess(t *testing.T, path, dacl string) {
	t.Helper()
	sd, err := windows.SecurityDescriptorFromString(dacl)
	check(t, err)
	list, _, err := sd.DACL()
	check(t, err)
	check(t, windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, list, nil))
}

func TestWindowsAccess(t *testing.T) {
	user, err := currentUser()
	check(t, err)
	own := "(A;;FA;;;" + user.String() + ")"
	path := filepath.Join(t.TempDir(), "file")
	if _, err := Publish(path, ".tmp-", []byte("secret"), false); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, dacl string
		want       error
	}{
		{"owner", "D:P" + own, nil},
		{"owner, system and administrators", "D:P" + own + "(A;;FA;;;SY)(A;;FA;;;BA)", nil},
		{"everyone can read", "D:P" + own + "(A;;FR;;;WD)", ErrPrivate},
		{"users can read", "D:P" + own + "(A;;FR;;;BU)", ErrPrivate},
	} {
		setAccess(t, path, tc.dacl)
		if _, err := StatPrivate(path); !errors.Is(err, tc.want) {
			t.Fatal(tc.name, err)
		}
		if _, _, err := ReadPrivate(path, 1, 100); !errors.Is(err, tc.want) {
			t.Fatal(tc.name, err)
		}
	}
}

func TestWindowsCreatePrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	f, err := CreatePrivate(path)
	check(t, err)
	for _, text := range []string{"one", "two"} {
		_, err = f.WriteString(text)
		check(t, err)
	}
	check(t, f.Close())
	if content(t, path) != "onetwo" {
		t.Fatal("unexpected content")
	}
	if _, err := StatPrivate(path); err != nil {
		t.Fatal(err)
	}
	if _, err := CreatePrivate(path); !errors.Is(err, fs.ErrExist) {
		t.Fatal("existing file accepted", err)
	}
	check(t, os.Remove(path))
}
