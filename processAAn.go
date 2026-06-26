package als

import (
	"strings"
	"unicode"
)

/*
	Every instance of a should be turned into
 	an if the next word begins with a vowel
  	(a, e, i, o, u) or a h.
   	(Ex: "There it was. A amazing rock!" ->
    "There it was. An amazing rock!").
*/

func processAAn(result string) string {
	res := result
	pos := 0 // Track our position in the string

	for {
		// Find next "a " starting from current position
		idx := strings.Index(res[pos:], "a ")
		if idx < 0 {
			break
		}
		idx += pos // Get absolute position

		// Make sure it's not part of another word
		if idx > 0 && unicode.IsLetter(rune(res[idx-1])) {
			pos = idx + 1
			continue
		}

		// Ensure there's a next character after the space
		if idx+2 >= len(res) {
			break
		}

		// Get first character of next word
		nextChar := unicode.ToLower(rune(res[idx+2]))

		// Check if we should convert
		if strings.ContainsRune("aeiouh", nextChar) {
			res = res[:idx] + "an" + res[idx+1:]
			pos = idx + 2 // Move past the replacement
		} else {
			pos = idx + 1 // Move past this "a"
		}
	}

	// Now check for incorrect use of "an" before consonants and change to "a"

	// reset posotion
	pos = 0
	for {
		idx := strings.Index(res[pos:], "an ")
		if idx < 0 {
			break
		}
		idx += pos

		// Skip if part of another word
		if idx > 0 && unicode.IsLetter(rune(res[idx-1])) {
			pos = idx + 1
			continue
		}

		// Ensure there's a character after "an "
		if idx+3 >= len(res) {
			break
		}

		// Get first character of the next word
		nextChar := unicode.ToLower(rune(res[idx+3]))

		// Replace "an" with "a" if the next word doesn't start with vowel or 'h'
		if !strings.ContainsRune("aeiouh", nextChar) {
			res = res[:idx] + "a" + res[idx+2:]
			pos = idx + 1
		} else {
			pos = idx + 1
		}
	}

	return res
}
