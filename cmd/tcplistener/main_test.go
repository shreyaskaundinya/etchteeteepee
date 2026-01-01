package main

import (
	"net"
	"os"
	"testing"
)

func TestSendTextToServer(t *testing.T) {
	// send text from file to tcp connection
	f, err := os.Open("../testfiles/messages.txt")
	if err != nil {
		t.Fatal(err)
		return
	}

	conn, err := net.Dial("tcp", "localhost:42069")
	if err != nil {
		t.Fatal("Error:", err)
		return
	}
	defer conn.Close()

	for {
		data := make([]byte, 1024)

		n, err := f.Read(data)
		if err != nil {
			if err.Error() == "EOF" {
				break
			}

			t.Fatal("Error: ", err)
		}

		conn.Write(data[:n])
	}
}
