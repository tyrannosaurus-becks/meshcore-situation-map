package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tyrannosaurus-becks/meshcore-situation-map/internal/bridge"
	"github.com/tyrannosaurus-becks/meshcore-situation-map/internal/client"
	"github.com/tyrannosaurus-becks/meshcore-situation-map/internal/commands"
	"github.com/tyrannosaurus-becks/meshcore-situation-map/internal/models"
)

const (
	// TODO use envconfig
	addr     = "localhost:9000"
	portPath = "/dev/cu.usbmodem1201"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := bridge.Start(ctx, addr, portPath); err != nil {
		log.Fatal(err)
	}

	c, err := client.New(ctx, addr)
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	for msg := range c.Messages() {
		fmt.Println(msg.String())

		responses := commands.Process(msg)
		for _, response := range responses {
			resp := &models.Message{
				Timestamp: msg.Timestamp,
				Channel:   msg.Channel,
				Sender:    msg.Sender,
				Content:   response,
			}
			if err := c.Send(ctx, resp); err != nil {
				fmt.Println(err)
			}
			fmt.Printf("sent successfully: %+v\n", resp)

			// don't send too fast or messages get dropped.
			time.Sleep(time.Second)
		}
	}

	<-ctx.Done()
	fmt.Println("\nShutting down...")
}
