package functions

import (
	"os"
	"strings"
)

func LoadBanner(font string) ([]string, error) {
	data, err := os.ReadFile(font)
	if err != nil {
		return nil, err
	}

	fontStr := strings.ReplaceAll(string(data), "\r\n", "\n")
	return strings.Split(fontStr, "\n"), nil
}
