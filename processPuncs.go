package als

import (
	"regexp"
	"strings"
)

/*
Every instance of the punctuations ., ,, !, ?, : and ;
should be close to the previous word and with space apart from the next one.
(Ex: "I was sitting over there ,and then BAMM !!" ->
"I was sitting over there, and then BAMM!!").
*/
func processPuncs(result string) string {
	// 1) Handle clusters of 2+ punctuation: remove surrounding spaces, then add one space after
	reCluster := regexp.MustCompile(`\s*([.,!?;:]{2,})\s*`)
	result = reCluster.ReplaceAllString(result, "$1 ")

	// 2) Remove all spaces before any single punctuation
	reBefore := regexp.MustCompile(`\s+([.,!?;:])`)
	result = reBefore.ReplaceAllString(result, "$1")

	// 3) If a single punctuation is followed immediately by a non‑space, non‑punctuation, insert one space
	reAfter := regexp.MustCompile(`([.,!?;:])([^\s.,!?;:])`)
	result = reAfter.ReplaceAllString(result, "$1 $2")

	// 4) Collapse multiple spaces into one
	reSpaces := regexp.MustCompile(`\s{2,}`)
	result = reSpaces.ReplaceAllString(result, " ")

	// Trim any leading/trailing space
	return strings.TrimSpace(result)
}
