package main

import (
	f "ascii-art/helperFunctions"
	"fmt"
	"log"
	"os"
	"strings"
)

func parseArgs(args []string) (color, substring, input string, err error) {

	if len(args) < 2 {
		return "", "", "", fmt.Errorf("Usage: go run . [OPTION] [STRING]")
	}

	// Case 1: no flag
	if !strings.HasPrefix(args[1], "--color=") {
		if len(args) != 2 {
			return "", "", "", fmt.Errorf("Usage: go run . [OPTION] [STRING]")
		}
		return "", "", args[1], nil
	}

	// extract color
	color = strings.TrimPrefix(args[1], "--color=")

	// Case 2: color + string
	if len(args) == 3 {
		return color, "", args[2], nil
	}

	// Case 3: color + substring + string
	if len(args) == 4 {
		return color, args[2], args[3], nil
	}

	return "", "", "", fmt.Errorf("Usage: go run . [OPTION] [STRING]")
}

func main() {

	color, sub, userInput, err := parseArgs(os.Args)
	if err != nil {
		fmt.Println(err)
		return
	}

	if len(os.Args) < 2 {
		log.Fatal(`Usage: go run . "string"`)
	}
	fontBanner := "banner/standard.txt"

	// check if a banner is passed to the arguments
	if len(os.Args) == 5 {
		if !strings.HasSuffix(os.Args[4], ".txt") {
			fontBanner = "banner/" + os.Args[4] + ".txt"
		} else {

			fontBanner = "banner/" + os.Args[4]
		}
	}

	// check for edge cases
	// userInput := os.Args[1]
	// if userInput == "" {
	// 	return
	// }
	if userInput == "\\n" {
		fmt.Println()
		return
	}
	// load Banner file
	banner, err := f.LoadBanner(fontBanner)
	if err != nil {
		log.Fatal(err)
	}

	GeneratedAscii, err := f.GenerateASCII(banner, userInput, color, sub)
	if err != nil {
		fmt.Println(err)
		return
	}
	// print Ascii Art to the Terminal
	fmt.Print(GeneratedAscii)
}
