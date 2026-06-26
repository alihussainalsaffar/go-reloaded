package als

import (
	"regexp"
	"strings"
)

/*
The punctuation mark
' will always be found with another
instance of it and they should be placed to
the right and left of the word(s) in the middle of them, without any spaces.
*/
func processApostrophes(result string) string {
	// Handle contractions and possessives (don't, user's)
	reContractions := regexp.MustCompile(`(\w)\s*['’]\s*(\w)`)
	result = reContractions.ReplaceAllString(result, "$1'$2")

	// Handle quoted text - preserve spaces between words inside quotes
	reQuotes := regexp.MustCompile(`'\s*(.*?)\s*'`)
	result = reQuotes.ReplaceAllStringFunc(result, func(match string) string {
		inner := strings.TrimSpace(match[1 : len(match)-1]) // Get content between quotes
		inner = strings.Join(strings.Fields(inner), " ")    // Normalize internal spaces
		return "'" + inner + "'"                            // Rebuild with single spaces
	})

	return result
}
