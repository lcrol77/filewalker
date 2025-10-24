package main

import (
	"filewalker/cmd/filereader/reader"
	"log"
	"os"
)

func main() {
	dir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	var w *reader.FSWalker = reader.NewWalker(dir, false)
	w.Walk()

}
