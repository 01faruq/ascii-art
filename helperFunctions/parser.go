package functions

import (
	"fmt"
	"strings"
)

type Config struct {
	Color, Sub, Text, Banner, Output string
}

func ParseArgs(args []string) (Config, error) {

	cfg := Config{}

	// No Argument
	if len(args) < 2 {
		return cfg, fmt.Errorf(usage)
	}
	// ignore the program name
	a := args[1:]

	// check for flags in the args
	for len(a) > 0 {
		switch {
		case strings.HasPrefix(a[0], "--color="):
			cfg.Color = strings.TrimPrefix(a[0], "--color=")
			if cfg.Color == "" {
				return cfg, fmt.Errorf("missing color value")
			}
			a = a[1:]
			// if a flag is found i.e --color then it change our a to start from the next args,
			// the next arg will still be at index 0, this allow for multiple flag checks
			// e.g: go run . --output=file.txt --color=red o hello standard

		case strings.HasPrefix(a[0], "--output="):
			cfg.Output = strings.TrimPrefix(a[0], "--output=")
			if cfg.Output == "" {
				return cfg, fmt.Errorf("missing output value")
			}
			a = a[1:]
		default:
			goto OTHERS
		}
	}

OTHERS:
	switch len(a) {
	case 1:
		// only Text
		if !IsBannerFile(a[0]) {
			cfg.Text = a[0]
		}
	case 2:
		// either text and banner
		if IsBannerFile(a[1]) {
			cfg.Text = a[0]
			cfg.Banner = a[1]
		} else {
			// OR sub and Text
			cfg.Sub = a[0]
			cfg.Text = a[1]
		}
	case 3:
		// for full input check if last input is IsBannerFile
		if !IsBannerFile(a[2]) {
			return cfg, fmt.Errorf(usage)
		}
		//go run . --output=file.txt --color=red o hello standard
		cfg.Sub = a[0]
		cfg.Text = a[1]
		cfg.Banner = a[2]

	default:
		return cfg, fmt.Errorf(usage)
	}
	return cfg, nil
}

const usage = `Usage: go run . [OPTION] [STRING]
EX: go run . --color=<color> <substring to be colored> "something"
`
func IsBannerFile(s string) bool {
	if s == "standard" || s == "thinkertoy" || s == "shadow" {
		return true
	}
	return false
}
