package als

import (
	"fmt"
	"strconv"
	"strings"
)

/*



Every instance of (hex) should replace the word before with the decimal version of the word (in this case the word will always be a hexadecimal number). (Ex: "1E (hex) files were added" -> "30 files were added")

Every instance of (bin) should replace the word before with the decimal version of the word (in this case the word will always be a binary number). (Ex: "It has been 10 (bin) years" -> "It has been 2 years")

Every instance of (up) converts the word before with the Uppercase version of it. (Ex: "Ready, set, go (up) !" -> "Ready, set, GO!")

Every instance of (low) converts the word before with the Lowercase version of it. (Ex: "I should stop SHOUTING (low)" -> "I should stop shouting")

Every instance of (cap) converts the word before with the capitalized version of it. (Ex: "Welcome to the Brooklyn bridge (cap)" -> "Welcome to the Brooklyn Bridge")

For (low), (up), (cap) if a number appears next to it, like so: (low, <number>) it turns the previously specified number of words in lowercase, uppercase or capitalized accordingly. (Ex: "This is so exciting (up, 2)" -> "This is SO EXCITING")





*/

func processTags(result string) string {
	res := result
	h := "(hex)"
	b := "(bin)"
	u := "(up)"
	l := "(low)"
	c := "(cap)"

	tags := []string{h, b, c, l, u}


	for strings.ContainsAny(res, "(") {
		firstIndex := len(res)
		var tagType string

		// Find the earliest occurrence of a tag in the input string `res`
		for _, tag := range tags {
			i := strings.Index(res, tag[:len(tag)-1])
			if i != -1 && i < firstIndex {
				firstIndex = i
				tagType = tag
			}
		}

		if tagType == "" {
			break // no valid tag found
		}
			// finding full tag
			index := strings.Index(res, tagType[:len(tagType)-1])
			endIndex := strings.Index(res[index:], ")") + index + 1
			fullTag := res[index:endIndex]

			// check if the tag is valid
			valid := false
			for _, t := range tags {
				if strings.HasPrefix(fullTag, t[:len(t)-1]) {
					valid = true
					break
				}
			}
			if !valid {
				return "Invalid tag usage"
			}
			// Spilt the tag form the word count and parse it
			count := 1 // default to 1 word
			baseTag := fullTag
			if strings.Contains(fullTag, ",") {
				parts := strings.Split(fullTag[1:len(fullTag)-1], ",")
				baseTag = "(" + strings.TrimSpace(parts[0]) + ")"
				n, err := strconv.Atoi(strings.TrimSpace(parts[1]))
				if err == nil && n > 0 {
					count = n
				} else {
					// comment: handle invalid count values
					fmt.Printf("Invalid tag usage: %s → ignored (must be a positive integer)\n", fullTag) // ← added print
					return res[:index] + res[endIndex:]
				}
			}
			before := res[:index]
			before = strings.TrimRight(before, " \n\t")
			words := strings.Fields(before)

			if len(words) < count {
				fmt.Printf("Invalid tag usage: %s → fewer words than expected, applying to available words\n", fullTag)
				count = len(words)
			}

			start := len(words) - count
			toChange := words[start:]

			for i, w := range toChange {
				if strings.EqualFold(baseTag, h) {
					num, err := strconv.ParseInt(w, 16, 64)
					if err == nil {
						toChange[i] = strconv.FormatInt(num, 10)
						break
					}
				} else if strings.EqualFold(baseTag, b) {
					num, err := strconv.ParseInt(w, 2, 64)
					if err == nil {
						toChange[i] = strconv.FormatInt(num, 10)
						break
					}
				} else if strings.EqualFold(baseTag, u) {
					toChange[i] = strings.ToUpper(w)
				} else if strings.EqualFold(baseTag, l) {
					toChange[i] = strings.ToLower(w)
				} else if strings.EqualFold(baseTag, c) {
					if len(w) > 0 {
						toChange[i] = strings.ToUpper(string(w[0])) + strings.ToLower(w[1:])
					}
				}
			}

			for i := 0; i < count; i++ {
				words[start+i] = toChange[i]
			}
			newBefore := strings.Join(words, " ")
			res = newBefore + res[endIndex:] // updated res after applying and removing tag

		}
	

	return res
}
