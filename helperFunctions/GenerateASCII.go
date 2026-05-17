package functions

import (
	"fmt"
	"strings"
)

type ASCIIInput struct{
	Banner []string
	Text, Color, Sub string
}

func GenerateASCII(in ASCIIInput) (string, error) {

	Text := strings.ReplaceAll(in.Text, "\\n", "\n")
	texts := strings.Split(Text, "\n")

	if in.Color != "" {
		if _, ok := colors[in.Color]; !ok {
			return "", fmt.Errorf("invalid in.Color: %v", in.Color)
		}
	}

	// get the in.Color code if in.Color is specified
	colorCode := ""
	if in.Color != "" {
		colorCode = colors[in.Color]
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
		matches := FindMatches(word, in.Sub)
		for line := 1; line <= 8; line++ {
			for i, char := range word {
				// check Non Ascii character
				if char < 32 || char > 126 {
					return "", fmt.Errorf("invalid character: %q", char)
				}
				startIndex := int(char-32) * 9
				// check if the char is marked as "true" i.e to be colored
				if matches[i] && colorCode != "" {
					Art.WriteString(colorCode)
					Art.WriteString(in.Banner[startIndex+line])
					Art.WriteString(reset)
				} else {
					Art.WriteString(in.Banner[startIndex+line])

				}
			}
			Art.WriteString("\n")
		}
	}
	return Art.String(), nil
}
