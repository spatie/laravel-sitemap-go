package main

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/mod/zip"
)

func main() {
	files, err := zip.CheckDir(filepath.Join("..", ".."))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Module archive check passed: %d valid files, %d omitted\n", len(files.Valid), len(files.Omitted))
}
