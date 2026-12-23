//go:build !js

// Package web holds the files of the app of the Xen, for the programs that
// serve it from their own binary (cmd/xen-local).
package web

import "embed"

// App is web/xen (index.html, xen.css and xen.js) and web/colonia, the page
// that manages the colony.
//
//go:embed xen/index.html xen/xen.css xen/xen.js colonia/index.html colonia/colonia.css colonia/font.js colonia/colonia.js
var App embed.FS
