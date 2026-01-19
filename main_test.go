package main

import (
	"log"
	"os"
	"testing"
)

// TEEREADER BENCHMARK W/ NO CLOSE
// goos: windows
// goarch: amd64
// pkg: cat
// cpu: AMD Ryzen 9 5950X 16-Core Processor
// BenchmarkReadoutStdout-32    	  628917	      1906 ns/op	     554 B/op	       2 allocs/op
// PASS
// ok  	cat	1.491s

// TEEREADER BENCHMARK W/ CLOSE
// goos: windows
// goarch: amd64
// pkg: cat
// cpu: AMD Ryzen 9 5950X 16-Core Processor            
// BenchmarkReadoutStdout-32    	     158	   7575472 ns/op	 6642861 B/op	      32 allocs/op
// PASS
// ok  	cat	1.485s

// IO.COPY BENCHMARK W/ CLOSE
// goos: windows
// goarch: amd64
// pkg: cat
// cpu: AMD Ryzen 9 5950X 16-Core Processor            
// BenchmarkReadoutStdout-32    	     194	   6496693 ns/op	   33443 B/op	       6 allocs/op
// PASS
// ok  	cat	1.548s

func BenchmarkReadoutStdout(b *testing.B) {
	for b.Loop() {
		ioReader, err := os.Open("test_data/input.txt")
		if err != nil {
			log.Fatal(err)
		}
		ReadOut(ioReader)
		err = ioReader.Close()
		if err != nil {
			log.Fatal(err)
		}
	}
}
