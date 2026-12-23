//go:build windows

package bustia

import "os"

// syncDir no fa res a Windows, on no es pot sincronitzar una carpeta (com a
// adapter/journal/files, BUILDER260).
func syncDir(*os.Root, string) {}
