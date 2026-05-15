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
