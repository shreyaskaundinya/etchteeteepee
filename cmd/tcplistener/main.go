package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"syscall"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	var s []byte

	var (
		n           int
		currentLine []byte
		nextLine    []byte
		lineFound   bool
		err         error
	)

	lines := make(chan string)

	/*
		read 8
		see if theres \r
			remove, get new char
		see if theres \n
			append everything before \n to current line
			append everything after to next line
			set line print true

		if line found is true
			make currentLine empty
			if theres next line characters, append to current line
	*/

	go func(f io.ReadCloser) {
		defer func() {
			close(lines)
			f.Close()
		}()

		for {
			s = make([]byte, 8)

			n, err = f.Read(s)
			if n == 0 || errors.Is(err, io.EOF) {
				break
			}

			for i := range n {
				if s[i] == '\r' {
					for j := range n - i - 1 {
						s[i+j] = s[i+j+1]
					}

					oneB := make([]byte, 1)

					var oneBN int

					oneBN, err = f.Read(oneB)

					if oneBN == 0 || errors.Is(err, io.EOF) {
						break
					}

					if oneBN == 1 {
						s[n-1] = oneB[0]
					}
				}

				if s[i] == '\n' {
					nextLine = append(nextLine, s[i+1:]...)
					lineFound = true
					break
				} else {
					currentLine = append(currentLine, s[i])
				}
			}

			if lineFound {
				lines <- string(currentLine)

				// reset
				currentLine = make([]byte, 0, len(nextLine))
				currentLine = append(currentLine, nextLine...)
				nextLine = make([]byte, 0)
				lineFound = false
			}
		}

		lines <- string(currentLine)
	}(f)

	return lines
}

func StartTcpServer(
	ctx context.Context,
	address string,
) (err error) {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return err
	}

	fmt.Println("listening on >", address)

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				panic(err)
			}

			go func() {
				defer conn.Close()

				linesChan := getLinesChannel(conn)

				for line := range linesChan {
					fmt.Printf("read: %s\n", line)
				}

				conn.Write([]byte("hello"))
			}()
		}
	}()

	return nil
}

func main() {
	fmt.Println("I hope I get the job!")

	address := ":42069"

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err := StartTcpServer(ctx, address)
	if err != nil {
		fmt.Printf("err accepting : %s", err.Error())
	}

	sigs := make(chan os.Signal, 1)

	// Register the channel to receive SIGINT (Ctrl+C) and SIGTERM signals
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	<-sigs

	fmt.Println("exiting...")

	os.Exit(0)
}
