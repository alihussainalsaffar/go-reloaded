package als

import (
	"strings"
)

func ProcessAll(result string) string {
	// Check for non-ASCII characters
	if !IsASCII(result) {
		return "Error: Non-ASCII characters detected (English only supported)"
	}

	lines := strings.Split(result, "\n")
	var processedLines []string
	for _, line := range lines {
		processedLine := processLineAll(line)
		if processedLine == "Invalid tag usage" {
			return "Usage error\n"
		}
		processedLines = append(processedLines, processedLine)
	}
	return strings.Join(processedLines, "\n")
}
