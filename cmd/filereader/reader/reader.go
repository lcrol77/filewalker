package reader

import (
	"fmt"
	"io/fs"
	"log"
	"os"
)

type FSWalker struct {
	isRecursive bool
	numFiles    int
	filesystem  fs.FS
}

func NewWalker(root string, isRecursive bool) *FSWalker {
	w := new(FSWalker)
	w.isRecursive = isRecursive
	w.numFiles = 0
	w.filesystem = os.DirFS(root)
	return w
}

func (w *FSWalker) Walk() {
	fs.WalkDir(w.filesystem, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(path)
		return nil
	})
}
