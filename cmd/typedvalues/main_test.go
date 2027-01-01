package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/tools/go/analysis/analysistest"
)

// The comments in testdata say what has to be found.
func TestChecker(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), checker([]string{"keeper/other.go", "keeper/clean.go"}), "./...")
}

// Or else a new file with the name of an old one could have plain strings.
func TestPlainStringsAreThere(t *testing.T) {
	for _, name := range plainStrings {
		info, err := os.Stat(filepath.Join("..", "..", filepath.FromSlash(name)))
		if assert.NoError(t, err) {
			assert.False(t, info.IsDir(), name)
		}
	}
}
