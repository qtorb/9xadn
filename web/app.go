//go:build !js

// Package web holds the files of the app of the Xen, for the programs that
// serve it from their own binary (cmd/xen-local).
package web

import "embed"

// App is web/xen: index.html, xen.css, xen.js, organisme.js and organisme.css
// (the drawing of the organism and the look of the app) and ninex.mjs, the copy of
// adapter/ninex/web/ninex.mjs that the app loads to seal a download; and
// the sign-up of the beta, which is a page of its own: beta.html, beta.css,
// beta.js and qr.mjs.
//
//go:embed xen/index.html xen/xen.css xen/organisme.css xen/xen.js xen/organisme.js xen/inter-tight.woff2 xen/ninex.mjs xen/beta.html xen/beta.css xen/beta.js xen/qr.mjs
var App embed.FS

// Lletra is only the typeface, with its licence, for a program that has its
// own pages (cmd/xen-node).
//
//go:embed xen/inter-tight.woff2 xen/inter-tight.OFL.txt
var Lletra embed.FS
