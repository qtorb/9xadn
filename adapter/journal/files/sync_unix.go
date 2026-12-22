//go:build !windows

package files

import "os"

// syncDir fsyncs the directory, so that a rename or a new name in it
// survives a power cut.
func syncDir(root *os.Root, dir string) error {
	d, err := root.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
