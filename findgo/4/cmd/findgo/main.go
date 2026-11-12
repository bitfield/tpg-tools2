package main

import (
	"fmt"
	"os"

	"github.com/bitfield/findgo"
)

func main() {
	root, err := os.OpenRoot(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer root.Close()
	fsys := root.FS()
	paths := findgo.Files(fsys)
	for _, p := range paths {
		fmt.Println(p)
	}
}
