package main

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/tools/go/analysis/analysistest"
)

// The comments in testdata say what has to be found: in all of zoo, and in one file of keeper.
func TestChecker(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), checker([]string{"zoo", "keeper/keeper.go"}), "./...")
}

// Or else a file that gets another name would not be checked any more.
func TestWhatFollowsIsThere(t *testing.T) {
	for _, name := range following {
		assert.FileExists(t, filepath.Join("..", "..", filepath.FromSlash(name)))
	}
}
