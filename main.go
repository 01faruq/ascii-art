package main

import (
	f "ascii-art/helperFunctions"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {

	// Read the Parse Arguments
	color, sub, input, bannerType, err := ParseArgs(os.Args)
	if err != nil {
		log.Fatal(err)
	}
	font := "standard.txt"
	// check if a banner is passed to the arguments
	if bannerType != "" {
		font = bannerType + ".txt"
	}
	// load Banner file
	banner, err := f.LoadBanner("banner/" + font)
	if err != nil {
		log.Fatal(err)
	}
	// Generate ASCII Art
	result, err := f.GenerateASCII(banner, input, color, sub)
	if err != nil {
		log.Fatal(err)
	}
	// print Ascii Art to the Terminal
	fmt.Print(result)

}

func ParseArgs(arg []string) (color, subString, text, banner string, err error) {
	// No Argument
	if len(arg) < 2 {
		return "", "", "", "", fmt.Errorf(usage)
	}

	// No substring and banner but have color and text
	if len(arg) == 3 && strings.HasPrefix(arg[1], "--color=") {
		return strings.TrimPrefix(arg[1], "--color="), "", arg[2], "", nil
	}
	// No subString and color, but have text and  banner
	if len(arg) == 3 && IsBannerFile(arg[2]) {
		return "", "", arg[1], arg[2], nil
	}
	// Single Argument (only text)
	if len(arg) == 2 {
		return "", "", arg[1], "", nil
	}
	// with color + subString and text but No banner
	if len(arg) == 4 && strings.HasPrefix(arg[1], "--color=") {
		return strings.TrimPrefix(arg[1], "--color="), arg[2], arg[3], "", nil
	}
	// full args with color, subString, text, and banner
	if len(arg) == 5 && strings.HasPrefix(arg[1], "--color=") && IsBannerFile(arg[4]) {
		return strings.TrimPrefix(arg[1], "--color="), arg[2], arg[3], arg[4], nil
	}
	return "", "", "", "", fmt.Errorf(usage)

}

func IsBannerFile(s string) bool {
	if s == "standard" || s == "thinkertoy" || s == "shadow" {
		return true
	}
	return false
}

const usage = `Usage: go run . [OPTION] [STRING]
EX: go run . --color=<color> <substring to be colored> "something"`
