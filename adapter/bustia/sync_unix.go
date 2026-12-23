//go:build !windows

package bustia

import "os"

// syncDir fa durable el rename de la carpeta.
func syncDir(root *os.Root, dir string) {
	d, err := root.Open(dir)
	if err != nil {
		return
	}
	_ = d.Sync()
	_ = d.Close()
}
