package bridge

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"

	"go.bug.st/serial"
)

// TODO surface async failures
func Start(ctx context.Context, addr, portPath string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %v", addr, err)
	}
	go run(ctx, ln, portPath)
	return nil
}

func run(ctx context.Context, ln net.Listener, portPath string) {
	go func() {
		<-ctx.Done()
		_ = ln.Close()
	}()

	conn, err := ln.Accept()
	if err != nil {
		log.Printf("bridge failed: %v", err)
		return
	}
	defer conn.Close()
	fmt.Printf("bridge started %v\n", conn.RemoteAddr())

	port, err := serial.Open(portPath, &serial.Mode{
		BaudRate: 115200,
		Parity:   serial.NoParity,
		DataBits: 8,
		StopBits: serial.OneStopBit,
	})
	if err != nil {
		log.Printf("serial open failed on %s: %v", portPath, err)
		return
	}
	defer port.Close()
	fmt.Println("serial opened")

	go readSerialToTCP(ctx, port, conn)
	go readTCPToSerial(ctx, port, conn)

	<-ctx.Done()
}

func readSerialToTCP(ctx context.Context, port serial.Port, conn net.Conn) {
	buf := make([]byte, 2048)
	for {
		n, rerr := port.Read(buf)
		if n > 0 {
			if _, werr := conn.Write(buf[:n]); werr != nil {
				return
			}
		}
		if rerr != nil {
			if !errors.Is(rerr, io.EOF) && ctx.Err() == nil {
				log.Printf("serial read: %v", rerr)
			}
			return
		}
	}
}

func readTCPToSerial(ctx context.Context, port serial.Port, conn net.Conn) {
	buf := make([]byte, 2048)
	for {
		n, rerr := conn.Read(buf)
		if n > 0 {
			if _, werr := port.Write(buf[:n]); werr != nil {
				log.Printf("serial write: %v", werr)
				return
			}
		}
		if rerr != nil {
			if !errors.Is(rerr, io.EOF) && ctx.Err() == nil {
				log.Printf("bridge tcp read: %v", rerr)
			}
			return
		}
	}
}
