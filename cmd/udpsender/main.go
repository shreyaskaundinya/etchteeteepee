package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	addr, err := net.ResolveUDPAddr("udp", "localhost:42069")
	if err != nil {
		panic(err)
	}

	conn, err := net.Dial("udp", addr.String())
	if err != nil {
		panic(err)
	}

	defer conn.Close()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print(">")

		s, readErr := reader.ReadString('\n')
		if readErr != nil {
			fmt.Println("error: ", readErr.Error())
		}

		_, writeErr := conn.Write([]byte(s))
		if writeErr != nil {
			fmt.Println("error: ", writeErr.Error())
		}
	}
}
