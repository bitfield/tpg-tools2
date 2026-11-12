package main

import (
	"fmt"
	"os"

	"github.com/bitfield/findgo"
)

func main() {
	paths, err := findgo.Files(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, p := range paths {
		fmt.Println(p)
	}
}
