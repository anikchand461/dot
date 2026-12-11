//go:build !android

package pdf

import "github.com/tetratelabs/wazero"

// engineFS is nil: go-pdfium's own default, as dot! has always used.
func engineFS() wazero.FSConfig { return nil }
