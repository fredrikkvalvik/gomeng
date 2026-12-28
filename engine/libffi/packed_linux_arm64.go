//go:build !cgo || nocgo

package libffi

import "embed"

const arch = "arm64"

//go:embed packed/arm64
var packed embed.FS
