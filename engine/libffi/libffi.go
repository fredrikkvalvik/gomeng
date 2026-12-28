// Package libffi loads the library with which raylib is called on Linux, because not every
// computer has it. Importing the package is enough.
//
// That must happen before the package github.com/jupiterrider/ffi starts, which stops the
// program without the library. Go starts packages in the order of their import paths, as
// soon as what they import has started. This one imports little, and its path comes first.
//
// The packed files are from Debian's package libffi8, version 3.4.4-1, which works with
// every C library since glibc 2.27. Their license is packed with them.
package libffi
