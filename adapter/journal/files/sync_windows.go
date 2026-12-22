//go:build windows

package files

import "os"

// syncDir does nothing on Windows (BUILDER260): a directory handle cannot
// be flushed there (FlushFileBuffers refuses it). The file itself is still
// synced before the rename. What is lost: after a power cut, NTFS may come
// back with the name as it was before the rename. The journal is then the
// previous whole version, never a torn one, and the next run repeats the
// write. It still checks that the directory is there, as the Unix one does.
func syncDir(root *os.Root, dir string) error {
	_, err := root.Stat(dir)
	return err
}
