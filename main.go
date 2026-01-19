package main

import (
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	args := os.Args[1:]
	var err error

	for _, arg := range args {
		var ioReader io.Reader
		// Standard Input Feature
		if arg[0] == '-' {
			var inputLine string
			fmt.Scanln(&inputLine)
			ioReader = strings.NewReader(inputLine)
			ReadOut(ioReader)
			continue
		}
		// Pattern Match Feature
		if strings.Contains(arg, "*") {
			PatternMatch(arg)
			continue
		}
		// Standard Behaviour
		ioReader, err = os.Open(arg)
		if err != nil {
			log.Fatal(err)
		}

		ReadOut(ioReader)
	}
}

// ReadOut outputs all of the input from the given io Reader interface.
func ReadOut(ioReader io.Reader) {
	// TeeReader sends without any buffering
	// r := io.TeeReader(ioReader, os.Stdout)
	// _, err := io.ReadAll(r)
	_, err := io.Copy(os.Stdout, ioReader)
	if err != nil {
		log.Fatal(err)
	}
}

// PatternMatch finds the files from the path of the argument according to the pattern and reads them out.
func PatternMatch(arg string) {
	fileNames, err := fs.Glob(os.DirFS(filepath.Dir(arg)), filepath.Base(arg))
	if err != nil {
		log.Fatal(err)
	}
	for _, fileName := range fileNames {
		file, err := os.Open(filepath.Join(filepath.Dir(arg), fileName))
		if err != nil {
			log.Fatal(err)
		}

		fInfo, _ := file.Stat()
		if fInfo.IsDir() {
			continue
		}

		ReadOut(file)
	}
}
