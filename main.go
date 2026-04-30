package main

import (
	f "ascii-art/helperFunctions"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal(`Usage: go run . "string"`)
	}
	fontBanner := "banner/standard.txt"

	// check if a banner is passed to the arguments
	if len(os.Args) == 3 {
		if !strings.HasSuffix(os.Args[2], ".txt") {
			fontBanner = "banner/" + os.Args[2] + ".txt"
		} else {

			fontBanner = "banner/" + os.Args[2]
		}
	}

	// check for edge cases
	userInput := os.Args[1]
	if userInput == "" {
		return
	}
	if userInput == "\\n" {
		fmt.Println()
		return
	}
	// load Banner file
	banner, err := f.LoadBanner(fontBanner)
	if err != nil {
		log.Fatal(err)
	}

	GeneratedAscii, err := f.GenerateASCII(banner, userInput)
	if err != nil {
		fmt.Println(err)
	}
	// print Ascii Art to the Terminal
	fmt.Print(GeneratedAscii)
}
