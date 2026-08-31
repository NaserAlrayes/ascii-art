package main

import (
	"fmt"
	"os"
)

const bannerFile = "standard.txt"

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run . <string>")
		os.Exit(1)
	}
	if len(os.Args[1]) > 50 {
		fmt.Fprintln(os.Stderr, "Too many Characters: Maximum is 50")
		os.Exit(1)
	}

	lines, err := loadBanner(bannerFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	out, err := render(os.Args[1], lines)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Print(out)
}
