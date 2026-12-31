package files

import (
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Attempts and delay of a move while another program, such as an antivirus,
// briefly holds one of the files.
const (
	moveAttempts = 20
	moveDelay    = 50 * time.Millisecond
)

// linkFile moves the file to a new path. Without the replace flag the move
// fails if the destination exists, so it needs no hard links.
func linkFile(from, to string) error { return move(from, to, 0) }

// replaceFile moves the file over an existing one.
func replaceFile(from, to string) error {
	return move(from, to, windows.MOVEFILE_REPLACE_EXISTING)
}

// move asks Windows to write the change before returning, because directories
// cannot be synchronized.
func move(from, to string, flags uint32) error {
	src, err := windows.UTF16PtrFromString(from)
	if err != nil {
		return err
	}
	dst, err := windows.UTF16PtrFromString(to)
	if err != nil {
		return err
	}
	for i := 1; ; i++ {
		err = windows.MoveFileEx(src, dst, flags|windows.MOVEFILE_WRITE_THROUGH)
		if err == nil {
			return nil
		}
		busy := errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_ACCESS_DENIED)
		if !busy || i == moveAttempts {
			return &os.LinkError{Op: "move", Old: from, New: to, Err: err}
		}
		time.Sleep(moveDelay)
	}
}

// currentUser returns the SID of the account that runs the process.
func currentUser() (*windows.SID, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	return user.User.Sid, nil
}

// createNew creates a file that inherits nothing from its directory. Only the
// current user, the system and the administrators can access it.
func createNew(path string, access uint32) (*os.File, error) {
	user, err := currentUser()
	if err != nil {
		return nil, err
	}
	sid := user.String()
	sd, err := windows.SecurityDescriptorFromString("O:" + sid + "D:P(A;;FA;;;" + sid + ")(A;;FA;;;SY)(A;;FA;;;BA)")
	if err != nil {
		return nil, err
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	// Set the list on creation, so that the file is never public.
	sa := &windows.SecurityAttributes{SecurityDescriptor: sd}
	sa.Length = uint32(unsafe.Sizeof(*sa))
	h, err := windows.CreateFile(name, access, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, sa,
		windows.CREATE_NEW, windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, &os.PathError{Op: "create", Path: path, Err: err}
	}
	return os.NewFile(uintptr(h), path), nil
}

// createTemp creates a private temporary file in dir.
func createTemp(dir, prefix string) (*os.File, error) {
	return createNew(filepath.Join(dir, prefix+rand.Text()), windows.GENERIC_READ|windows.GENERIC_WRITE)
}

// CreatePrivate creates an empty private file, opened to append. If the file
// exists, the error matches fs.ErrExist.
func CreatePrivate(path string) (*os.File, error) {
	return createNew(path, windows.FILE_APPEND_DATA|windows.FILE_WRITE_ATTRIBUTES|windows.STANDARD_RIGHTS_WRITE|windows.SYNCHRONIZE)
}

// securityInfo selects what checkDescriptor examines: the owner and the access
// control list.
const securityInfo = windows.OWNER_SECURITY_INFORMATION | windows.DACL_SECURITY_INFORMATION

// checkPath returns ErrPrivate if another user can access the file.
func checkPath(path string) error {
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, securityInfo)
	if err != nil {
		return &os.PathError{Op: "security", Path: path, Err: err}
	}
	return checkDescriptor(sd)
}

// checkFile is checkPath for an open file.
func checkFile(f *os.File) error {
	sd, err := windows.GetSecurityInfo(windows.Handle(f.Fd()), windows.SE_FILE_OBJECT, securityInfo)
	if err != nil {
		return &os.PathError{Op: "security", Path: f.Name(), Err: err}
	}
	return checkDescriptor(sd)
}

// checkDescriptor accepts only access for the current user, the system and the
// administrators, who play the role of root.
func checkDescriptor(sd *windows.SECURITY_DESCRIPTOR) error {
	user, err := currentUser()
	if err != nil {
		return err
	}
	trusted := func(sid *windows.SID) bool {
		return sid.Equals(user) || sid.IsWellKnown(windows.WinLocalSystemSid) || sid.IsWellKnown(windows.WinBuiltinAdministratorsSid)
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil || !trusted(owner) {
		return ErrPrivate
	}
	// A missing list grants full access to everyone.
	dacl, _, err := sd.DACL()
	if err != nil || dacl == nil {
		return ErrPrivate
	}
	for i := range uint32(dacl.AceCount) {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(dacl, i, &ace); err != nil {
			return err
		}
		// These entries grant nothing on the file itself.
		if ace.Header.AceType == windows.ACCESS_DENIED_ACE_TYPE || ace.Header.AceFlags&windows.INHERIT_ONLY_ACE != 0 {
			continue
		}
		// Reject the types that this code cannot interpret.
		if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE {
			return ErrPrivate
		}
		sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
		if !trusted(sid) && !sid.IsWellKnown(windows.WinCreatorOwnerRightsSid) {
			return ErrPrivate
		}
	}
	return nil
}
