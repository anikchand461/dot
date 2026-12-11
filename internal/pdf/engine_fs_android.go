//go:build android

package pdf

import "github.com/tetratelabs/wazero"

// engineFS gives PDFium no files: dot! hands it each PDF's bytes, never a
// path. go-pdfium's default mounts the whole disk ("/"), which Android
// doesn't let an app read, and PDFium then fails to start ("permission
// denied" in fd_prestat_get).
func engineFS() wazero.FSConfig { return wazero.NewFSConfig() }
