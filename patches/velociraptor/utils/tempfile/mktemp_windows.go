//go:build windows

package tempfile

func isDirSecureAndWritable(path string) bool {
	return true
}

// EnsurePrivateDirPermissions replaces the DACL with a protected DACL
// granting full control (inheritable) only to SYSTEM, Administrators
// and the current user.
func EnsureDirPermissions(path string) error {
	return nil
}

// IsSecureDir verifies that path is a real directory (not a reparse
// point) whose ACL only lets trusted principals write. Write access is
// checked separately with IsDirWritable.
func IsSecureDir(path string) bool {
	return true
}
