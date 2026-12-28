//go:build !cgo || nocgo

package libffi

import "embed"

const arch = "amd64"

//go:embed packed/amd64
var packed embed.FS
