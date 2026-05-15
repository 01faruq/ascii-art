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
	a:= args[1:]

	// check for flags in the args
	for len(a) > 0 {
		switch{
		case strings.HasPrefix(a[0], "--color="):
			cfg.Color = strings.TrimPrefix(a[0], "--color=")
			if cfg.Color == ""{
				return cfg, fmt.Errorf("missing color value")
			}
			a=a[1:]
		}
	}


//go run . --output=file.txt --color=red o hello standard





	// No subString and color, but have text and  banner
	if len(args) == 3 && IsBannerFile(args[2]) {
		cfg.Text = args[1]
		cfg.Banner = args[2]

		return cfg, nil
	}
	// No substring and banner but have color and text
	if len(args) == 3 && strings.HasPrefix(args[1], "--color=") {
		cfg.Color = strings.TrimPrefix(args[1], "--color=")
		if cfg.Color == "" {
			return cfg, fmt.Errorf("missing color")
		} else {
			cfg.Text = args[2]
			return cfg, nil
		}
	}
	// Single Argument (only text)
	if len(args) == 2 {
		cfg.Text = args[1]
		return cfg, nil
	}
	// with color + subString and text but No banner
	if len(args) == 4 && strings.HasPrefix(args[1], "--color=") {
		cfg.Color = strings.TrimPrefix(args[1], "--color=")
		if cfg.Color == "" {
			return cfg, fmt.Errorf("missing color")
		} else {
			cfg.Sub = args[2]
			cfg.Text = args[3]
		}
		return cfg, nil
	}
	// full args with color, subString, text, and banner
	if len(args) == 5 && strings.HasPrefix(args[1], "--color=") && IsBannerFile(args[4]) {
		cfg.Color = strings.TrimPrefix(args[1], "--color=")
		if cfg.Color == "" {
			return cfg, fmt.Errorf("missing color")
		} else {
			cfg.Sub = args[2]
			cfg.Text = args[3]
			cfg.Banner = args[4]
		}
		return cfg, nil
	}
	return cfg, fmt.Errorf(usage)
}

const usage = `Usage: go run . [OPTION] [STRING]
EX: go run . --color=<color> <substring to be colored> "something"
`

const usage = `Usage: go run . [OPTION] [STRING]
EX: go run . --color=<color> <substring to be colored> "something"`

Usage: go run . [OPTION] [STRING] [BANNER]

EX: go run . --output=<fileName.txt> something standard

func IsBannerFile(s string) bool {
	if s == "standard" || s == "thinkertoy" || s == "shadow" {
		return true
	}
	return false
}
