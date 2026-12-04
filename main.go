package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/OwlShack/meshcore-go/companion"
	"github.com/OwlShack/meshcore-go/companion/client"
	"github.com/OwlShack/meshcore-go/companion/transport"
)

func main() {
	ctx := context.Background()

	meshClient := client.New(transport.NewTCPTransport(transport.TCPConfig{
		Address: "localhost:5000",
	}))
	defer meshClient.Close()
	meshClient.SetErrorHandler(func(err error) { log.Printf("error: %v", err) })

	// Get connected and read device information to validate a successful connection.
	startupCtx, startupCancel := context.WithTimeout(ctx, 10*time.Second)
	defer startupCancel()
	if err := startup(startupCtx, meshClient); err != nil {
		log.Fatal(err)
	}

	// Begin handling all messages that come in.
	meshClient.OnPush(companion.PushMsgWaiting, func(resp companion.Response) {
		if err := handlePushMsgWaiting(ctx, meshClient, resp); err != nil {
			log.Printf("error handling push response: %v", err)
		}
		log.Print("push response handled successfully")
	})

	// TODO serve the map on localhost

	// Wait until a shutdown signal is received.
	<-ctx.Done()
}

func startup(ctx context.Context, meshClient *client.Client) error {
	if err := meshClient.Connect(ctx); err != nil {
		return err
	}
	info, err := meshClient.DeviceQuery(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("Firmware %s (%s), %d contacts max\n",
		info.FirmwareVersionStr, info.FirmwareBuildDate, info.MaxContacts)
	return nil
}

func handlePushMsgWaiting(ctx context.Context, meshClient *client.Client, _ companion.Response) error {
	msgs, err := meshClient.GetWaitingMessages(ctx)
	if err != nil {
		return err
	}
	for _, msg := range msgs {
		pin, ok := toMapPin(ctx, msg)
		if !ok {
			// It's a normal message, not one useful for mapping.
			continue
		}
		if err := addToMap(ctx, pin); err != nil {
			// TODO continue
		}
	}
	return nil
}

// TODO this is just a placeholder for whatever it'll be.
type mapPin struct{}

func toMapPin(ctx context.Context, message client.WaitingMessage) (*mapPin, bool) {
	// TODO
	return nil, false
}

func addToMap(ctx context.Context, pin *mapPin) error {
	// TODO
	return nil
}
