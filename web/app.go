//go:build !js

// Package web holds the files of the app of the Xen, for the programs that
// serve it from their own binary (cmd/xen-local).
package web

import "embed"

// App is web/xen: index.html, xen.css, xen.js and ninex.mjs, the copy of
// adapter/ninex/web/ninex.mjs that the app loads to seal a download; and
// the sign-up of the beta, which is a page of its own: beta.html, beta.css,
// beta.js and qr.mjs.
//
//go:embed xen/index.html xen/xen.css xen/xen.js xen/ninex.mjs xen/beta.html xen/beta.css xen/beta.js xen/qr.mjs
var App embed.FS
