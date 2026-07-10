// io.Reader & io.Writer

package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	// io.reader
	f, err := os.Open("letter.txt")
	if err != nil {
		panic(err)
	}

	n, err := countAlphabetsfromFile(f)
	if err != nil {
		panic(err)
	}

	fmt.Printf("File Letters: %d\n", n)

	r := strings.NewReader("Hello World****")
	nn, err := countAlphabetsfromFile(r)
	if err != nil {
		panic(err)
	}

	fmt.Printf("String Letters: %d\n", nn)

	// io.writer
	wf, err := os.Create("writing.txt")
	if err != nil {
		panic(err)
	}

	defer f.Close()

	wr, err := writingString("Hello World!!!!", wf)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Written bytes: %d\n", wr)

}

func countAlphabetsfromFile(r io.Reader) (int, error) {
	count := 0
	buffer := make([]byte, 1024)

	for {
		n, err := r.Read(buffer)
		for _, l := range buffer[:n] {
			if (l >= 'A' && l <= 'Z') || (l >= 'a' && l <= 'z') {
				count++
			}
		}

		if err == io.EOF {
			return count, nil
		}

		if err != nil {
			return 0, err
		}
	}
}

func writingString(s string, w io.Writer) (int, error) {
	n, err := w.Write([]byte(s))
	if err != nil {
		return 0, fmt.Errorf("error occured while writing %w", err)
	}
	return n, nil
}
