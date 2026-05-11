package functions

import (
	"fmt"
	"strings"
)

func GenerateASCII(banner []string, input string, color string, sub string) (string, error) {
	text := strings.ReplaceAll(input, "\\n", "\n")
	texts := strings.Split(text, "\n")

	if color != "" {
		if _, ok := colors[color]; !ok {
			return "", fmt.Errorf("invalid color: %v", color)
		}
	}

	var Art strings.Builder
	for index, word := range texts {
		if word == "" && index == len(texts)-1 {
			break
		}
		if word == "" {
			Art.WriteString("\n")
			continue
		}
		matches := FindMatches(word, sub)
		for line := 1; line <= 8; line++ {
			for i, char := range word {
				// check Non Ascii character
				if char < 32 || char > 126 {
					return "", fmt.Errorf("invalid character: %q", char)
				}
				startIndex := int(char-32) * 9
				// get the color code if color is specified
				colorCode := ""
				if color != "" {
					colorCode = colors[color]
				}
				// check if the char is marked as "true" i.e to be colored
				if matches[i] {
					Art.WriteString(colorCode)
					Art.WriteString(banner[startIndex+line])
					Art.WriteString(reset)
				} else {
					Art.WriteString(banner[startIndex+line])

				}
			}
			Art.WriteString("\n")
		}
	}
	return Art.String(), nil
}
