package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/OwlShack/meshcore-go/companion/client"
	"github.com/OwlShack/meshcore-go/companion/transport"
)

func main() {
	t := transport.NewTCPTransport(transport.TCPConfig{Address: "localhost:5000"})

	c := client.New(t)
	c.SetErrorHandler(func(err error) { log.Printf("error: %v", err) })

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := c.Connect(ctx); err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	info, err := c.DeviceQuery(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Firmware %s (%s), %d contacts max\n",
		info.FirmwareVersionStr, info.FirmwareBuildDate, info.MaxContacts)

	contacts, err := c.GetContacts(ctx)
	if err != nil {
		log.Fatal(err)
	}
	for _, ct := range contacts {
		fmt.Printf("  %s (%x)\n", ct.AdvertName, ct.PublicKey[:6])
	}

	// Based on https://github.com/OwlShack/meshcore-go#push-handlers
	//stop := c.OnPush(companion.PushSendConfirmed, func(resp companion.Response) {
	//	ack := resp.Data.(companion.PushSendConfirmedResponse)
	//	log.Printf("ACK %08x confirmed, round trip %d ms", ack.AckCode, ack.RoundTrip)
	//})
	//defer stop()
	//
	//c.OnPush(companion.PushMsgWaiting, func(companion.Response) {
	//	msgs, err := c.GetWaitingMessages(ctx)
	//	// msgs holds contact texts, channel texts and channel datagrams
	//})
}
