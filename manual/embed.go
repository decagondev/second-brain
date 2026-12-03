// Package manual ships the manual's pages in the binary, so the help panel and the help
// space always match the release that runs (sb-ask(3), Help beside every screen; SB-9405,
// SB-9406).
package manual

import "embed"

// Pages are the manual's pages as written.
//
//go:embed *.md
var Pages embed.FS
