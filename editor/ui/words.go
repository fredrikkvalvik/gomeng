package ui

import (
	"slices"
	"strings"
	"unicode"
)

// searchWords returns the words that the user has typed in a search, in lower case.
func searchWords(search string) []string { return strings.Fields(strings.ToLower(search)) }

// hasWords says if a search finds a text: it has all the searchWords, in any order. Every search
// in the editor goes by this.
func hasWords(text string, words []string) bool {
	text = strings.ToLower(text)
	return !slices.ContainsFunc(words, func(word string) bool { return !strings.Contains(text, word) })
}

// smallWords are not written with a capital inside of a name.
var smallWords = []string{"A", "An", "And", "At", "By", "For", "From", "In", "Of", "On", "Or", "Over", "The", "To", "With"}

// inWords returns the name of a field as people write it: "End Color" for EndColor, "In 3D" for
// In3D and "Size over Life" for SizeOverLife. Only what the user reads has it.
func inWords[S ~string](name S) string {
	letters := []rune(string(name))
	var words []string
	begin := 0
	for i := 1; i < len(letters); i++ {
		before, now := letters[i-1], letters[i]
		// The last capital of several begins the next word, as in HTTPServer and 3DView, but not
		// in EnemyIDs.
		plural := i+1 < len(letters) && letters[i+1] == 's' && (i+2 == len(letters) || !unicode.IsLower(letters[i+2]))
		last := i+1 < len(letters) && unicode.IsUpper(now) && unicode.IsLower(letters[i+1]) && !unicode.IsSpace(before) && !(plural && unicode.IsUpper(before))
		if unicode.IsLower(before) && (unicode.IsUpper(now) || unicode.IsDigit(now)) || last {
			words, begin = append(words, string(letters[begin:i])), i
		}
	}
	words = append(words, string(letters[begin:]))
	for i, word := range words {
		if i > 0 && i < len(words)-1 && slices.Contains(smallWords, word) {
			words[i] = strings.ToLower(word)
		}
	}
	return strings.Join(words, " ")
}
