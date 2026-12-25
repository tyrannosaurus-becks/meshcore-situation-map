package client

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/OwlShack/meshcore-go/companion"
	"github.com/OwlShack/meshcore-go/companion/client"
	"github.com/OwlShack/meshcore-go/companion/transport"
)

func New(ctx context.Context, addr string) (*Client, error) {

	t := transport.NewTCPTransport(transport.TCPConfig{Address: addr})
	c := client.New(t)
	c.SetErrorHandler(func(err error) { log.Printf("meshcore error: %v", err) })

	connectCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	if err := c.Connect(connectCtx); err != nil {
		return nil, err
	}

	info, err := c.DeviceQuery(connectCtx)
	if err != nil {
		return nil, err
	}
	fmt.Printf("Firmware %s (%s), %d contacts max\n",
		info.FirmwareVersionStr, info.FirmwareBuildDate, info.MaxContacts)

	contactCache := make(map[[6]byte]string)
	contacts, err := c.GetContacts(ctx)
	if err != nil {
		log.Fatalf("get contacts: %v", err)
	}
	for _, contact := range contacts {
		pubKeyPrefix := [6]byte(contact.PublicKey[:6])
		contactCache[pubKeyPrefix] = contact.AdvertName
	}

	channelCache := make(map[uint8]string)
	for i := 0; i < int(info.MaxChannels); i++ {
		channel, err := c.GetChannel(ctx, byte(i))
		if err != nil {
			log.Fatalf("get channel: %v", err)
		}
		channelCache[uint8(i)] = channel.Name
	}

	cachingClient := &Client{
		client:   c,
		channels: channelCache,
		contacts: contactCache,
		messages: make(chan *Message, 64),
	}

	// 3. Receive: drain any queued messages, then listen for pushes & ACKs.
	cachingClient.drainWaiting(ctx)

	stopMsgPush := c.OnPush(companion.PushMsgWaiting, func(companion.Response) {
		cachingClient.drainWaiting(ctx)
	})

	stopAckPush := c.OnPush(companion.PushSendConfirmed, func(resp companion.Response) {
		if ack, ok := resp.Data.(companion.PushSendConfirmedResponse); ok {
			log.Printf("ACK %08x confirmed (RTT %d ms)", ack.AckCode, ack.RoundTrip)
		}
	})

	cachingClient.close = func() {
		stopAckPush()
		stopMsgPush()
		_ = c.Close()
	}

	return cachingClient, nil
}

type Client struct {
	client *client.Client
	close  func()

	// cached at startup
	channels map[uint8]string
	contacts map[[6]byte]string

	// surfaces messages we receive
	messages chan *Message
}

func (c *Client) Messages() <-chan *Message {
	return c.messages
}

func (c *Client) Send(msg *Message) error {
	// TODO
	return nil
}

func (c *Client) Close() {
	c.close()
}

func (c *Client) drainWaiting(ctx context.Context) {
	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	msgs, err := c.client.GetWaitingMessages(reqCtx)
	if err != nil {
		log.Printf("get waiting messages: %v", err)
		return
	}
	for _, m := range msgs {
		c.messages <- c.parse(m)
	}
}

func (c *Client) parse(msg client.WaitingMessage) *Message {
	if msg.IsChannel {
		fields := strings.Split(msg.Channel.Text, ": ")
		return &Message{
			Timestamp: msg.Channel.SenderTimestamp,
			Channel:   c.channels[msg.Channel.ChannelIdx],
			Sender:    fields[0],
			Content:   fields[1],
		}
	}
	return &Message{
		Timestamp: msg.Contact.SenderTimestamp,
		Channel:   "direct message",
		Sender:    c.contacts[msg.Contact.PubKeyPrefix],
		Content:   msg.Contact.Text,
	}
}
