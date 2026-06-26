package als

import (
	"strings"
)

func processLineAll(result string) string {
	// Process 1: Handle tags (hex, bin, up, low, cap)
	res := processTags(result)
	if res == "Invalid tag usage" {
		return res
	}

	// Process 5: Remove extra spaces between words first to make other processing easier
	res = strings.Join(strings.Fields(res), " ")

	// Process 4: Handle a/an conversion
	res = processAAn(res)

	// Process 3: Handle apostrophes
	res = processPuncs(res)

	// Process 2: Handle punctuation
	res = processApostrophes(res)

	return res
}
