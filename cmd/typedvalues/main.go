// Typedvalues finds text where a value should have a type of its own, so that the compiler can
// tell an entity from a file. It is for people who work on the engine: go vet runs it, as a part
// of mise run lint.
package main

import "golang.org/x/tools/go/analysis/unitchecker"

// following is what follows the rules: files, and folders with all files in them. It only gets
// longer.
var following = []string{}

func main() { unitchecker.Main(checker(following)) }
