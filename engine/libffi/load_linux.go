//go:build !cgo || nocgo

package libffi

import (
	"fmt"
	"io/fs"
	"os"

	"github.com/ebitengine/purego"
)

const (
	name = "libffi.so.8"
	mode = purego.RTLD_NOW | purego.RTLD_GLOBAL
)

func init() {
	if _, err := purego.Dlopen(name, mode); err == nil {
		return // the system has it
	}
	if err := loadPacked(); err != nil {
		// The program is about to stop with a message that does not say this.
		fmt.Fprintln(os.Stderr, "load the packed "+name+":", err)
	}
}

// loadPacked loads the library from a file that is gone again afterwards. After that, the
// system finds it by its name.
func loadPacked() error {
	library, err := fs.ReadFile(packed, "packed/"+arch+"/"+name)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp("", name+"-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(library)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	_, err = purego.Dlopen(file.Name(), mode)
	return err
}
