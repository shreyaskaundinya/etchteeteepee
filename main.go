package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
)

func getLinesFromChannel(readCloser io.ReadCloser) <-chan string {
	out := make(chan string)

	go func() {
		defer close(out)
		defer func() {
			err := readCloser.Close()
			if err != nil {
				panic(err)
			}
		}()

		var str string

		for {
			data := make([]byte, 8)

			n, err := readCloser.Read(data)
			if err != nil {
				if err.Error() == "EOF" {
					break
				}
				panic(err)
			}

			// get index of new line, if its there print
			// and reset
			// else just append the str
			data = data[:n]

			if i := bytes.IndexByte(data, '\n'); i > 0 {
				str += string(data[:i])

				data = data[i+1:]

				out <- str

				str = ""
			}

			str += string(data)
		}

		if len(str) > 0 {
			out <- str
		}
	}()

	return out
}

func main() {
	f, err := os.Open("./testfiles/messages.txt")
	if err != nil {
		panic(err)
	}

	linesChan := getLinesFromChannel(f)

	for line := range linesChan {
		fmt.Printf("read: %s\n", line)
	}
}
