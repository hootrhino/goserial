package serial

import (
	"fmt"
	"io"
	"testing"
	"time"
)

func startWrite() Port {
	config1 := Config{
		Address:  "COM16",
		BaudRate: 9600,
		DataBits: 8,
		Parity:   "N",
		StopBits: 1,
		Timeout:  50 * time.Millisecond,
	}
	port1, err := Open(&config1)
	if err != nil {
		panic(err)
	}
	port1.Write([]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10})
	return port1
}

func startRead() Port {
	config1 := Config{
		Address:  "COM17",
		BaudRate: 9600,
		DataBits: 8,
		Parity:   "N",
		StopBits: 1,
		Timeout:  1 * time.Second,
	}
	port1, err := Open(&config1)
	if err != nil {
		panic(err)
	}
	Buffer := make([]byte, 12)
	N, err := io.ReadFull(port1, Buffer)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%X", Buffer[:N])
	fmt.Println()
	return port1
}

func Test_Serial_WriteAndRead(t *testing.T) {
	go startWrite()
	go startRead()
	time.Sleep(3 * time.Second)
}
