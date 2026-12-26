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
	b := &betweenUSBAndTCP{}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %v", addr, err)
	}
	b.closers = append(b.closers, ln)
	fmt.Printf("listener opened at %s\n", addr)

	go b.run(ctx, ln, portPath)
	return nil
}

type betweenUSBAndTCP struct {
	closers []io.Closer
}

func (b *betweenUSBAndTCP) run(ctx context.Context, ln net.Listener, portPath string) {
	defer b.close()

	conn, err := ln.Accept()
	if err != nil {
		log.Printf("bridge failed: %v", err)
		return
	}
	b.closers = append(b.closers, conn)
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
	b.closers = append(b.closers, port)
	fmt.Println("serial opened")

	go readSerialToTCP(ctx, port, conn)
	go readTCPToSerial(ctx, port, conn)

	<-ctx.Done()
}

func (b *betweenUSBAndTCP) close() {
	for _, c := range b.closers {
		if err := c.Close(); err != nil {
			log.Printf("err closing bridge: %v", err)
		}
	}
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
