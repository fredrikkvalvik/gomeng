package api

// Key is the name of a key, by where it is on a keyboard, or of a button of the
// mouse. Package script has the names.
type Key string

// KeyPressed means that the user has pressed a key or a button of the mouse. Every script that handles it
// gets it, also in a pause. If a Window is open, only those in it do, and a Menu
// keeps the keys that it uses. Holding the key does not repeat it.
type KeyPressed struct{ Key Key }
