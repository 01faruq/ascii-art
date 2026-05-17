package main

import (
	f "ascii-art/helperFunctions"
	"fmt"
	"log"
	"os"
)

func main() {

	// Read the Parse Arguments
	cfg, err := f.ParseArgs(os.Args)
	if err != nil {
		log.Fatal(err)
	}
	font := "standard.txt"
	// check if a banner is passed to the arguments
	if cfg.Banner != "" {
		font = cfg.Banner + ".txt"
	}
	// load Banner file
	banner, err := f.LoadBanner("banner/" + font)
	if err != nil {
		log.Fatal(err)
	}
	renderInput := f.ASCIIInput{
		Banner: banner,
		Text: cfg.Text,
		Color: cfg.Color,
		Sub: cfg.Sub,
	}
	// Generate ASCII Art
	result, err := f.GenerateASCII(renderInput)
	if err != nil {
		log.Fatal(err)
	}

	if cfg.Output != "" {
		os.WriteFile(cfg.Output, []byte(result), 0644)
		if err != nil {
			log.Fatal(err)
		}
	} else {

		// print Ascii Art to the Terminal
		fmt.Print(result)
	}

}
