// pack writes a macOS .icns from PNG files. Used to rebuild assets/macos/AppIcon.icns
// from the same brand glyph as the panel favicon.
package main

import (
	"encoding/binary"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "ús: pack sortida.icns tipus=fitxer.png ...")
		os.Exit(2)
	}
	var body []byte
	for _, arg := range os.Args[2:] {
		typ, path, ok := splitArg(arg)
		if !ok || len(typ) != 4 {
			fmt.Fprintln(os.Stderr, "entrada no vàlida:", arg)
			os.Exit(2)
		}
		png, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if len(png) < 8 || string(png[:8]) != "\x89PNG\r\n\x1a\n" {
			fmt.Fprintln(os.Stderr, path, "no és PNG")
			os.Exit(1)
		}
		chunk := make([]byte, 8+len(png))
		copy(chunk[:4], typ)
		binary.BigEndian.PutUint32(chunk[4:8], uint32(8+len(png)))
		copy(chunk[8:], png)
		body = append(body, chunk...)
	}
	out := make([]byte, 8+len(body))
	copy(out[:4], "icns")
	binary.BigEndian.PutUint32(out[4:8], uint32(len(out)))
	copy(out[8:], body)
	if err := os.WriteFile(os.Args[1], out, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func splitArg(s string) (string, string, bool) {
	for i := 0; i < len(s); i++ {
		if s[i] == '=' {
			return s[:i], s[i+1:], i > 0 && i+1 < len(s)
		}
	}
	return "", "", false
}
