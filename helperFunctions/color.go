package functions

var colors = map[string]string{
	"black":   "\033[30m",
	"red":     "\033[31m",
	"green":   "\033[32m",
	"yellow":  "\033[33m",
	"blue":    "\033[34m",
	"magenta": "\033[35m",
	"cyan":    "\033[36m",
	"white":   "\033[37m",
}

const reset = "\033[0m"

func FindMatches(text, sub string) []bool {
	matches := make([]bool, len(text))

	if sub == "" {
		for i := range matches {
			matches[i] = true
		}
		return matches
	}

	for i := 0; i <= len(text)-len(sub); i++ {
		if text[i:len(sub)+i] == sub {
			for j := 0; j < len(sub); j++ {
				matches[i+j] = true
			}
		}
	}
	return matches
}



