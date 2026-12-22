package files

import (
	"io/fs"
	"runtime"
)

// perm reports whether fi has the Unix mode want. Windows has no such modes
// (BUILDER262): there every file passes, and the ACL of the folder decides.
func perm(fi fs.FileInfo, want fs.FileMode) bool {
	return runtime.GOOS == "windows" || fi.Mode().Perm() == want
}
