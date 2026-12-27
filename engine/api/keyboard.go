package api

// Key is the name of a key, by where it is on a keyboard. Package script has the
// names.
type Key string

// KeyPressed means that the user has pressed a key. Every script that handles it
// gets it, also in a pause. Holding the key does not repeat it.
type KeyPressed struct{ Key Key }
