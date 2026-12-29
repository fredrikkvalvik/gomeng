package toml

import (
	"bytes"

	library "github.com/BurntSushi/toml"
)

// Read reads a file that has no values of a game in it, such as settings.
func Read(data []byte) (keys map[string]any, err error) {
	_, err = library.Decode(string(data), &keys)
	return keys, err
}

// Write is the reverse of Read, with the keys of a map in order. It also takes a struct.
func Write(from any) ([]byte, error) {
	var out bytes.Buffer
	encoder := library.NewEncoder(&out)
	encoder.Indent = ""
	err := encoder.Encode(from)
	return out.Bytes(), err
}

// Fill puts keys in a struct, and leaves its other fields as they are.
func Fill(into any, keys map[string]any) error {
	data, err := Write(keys)
	if err != nil {
		return err
	}
	_, err = library.Decode(string(data), into)
	return err
}
