package client

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/OwlShack/meshcore-go"
	"github.com/OwlShack/meshcore-go/companion"
	"github.com/OwlShack/meshcore-go/companion/client"
	"github.com/OwlShack/meshcore-go/companion/transport"
	"github.com/tyrannosaurus-becks/meshcore-situation-map/internal/models"
)

const (
	directMsgFlag = "direct message"
	msgBufferSize = 100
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

	contactCache := make(map[[32]byte]string)
	contacts, err := c.GetContacts(ctx)
	if err != nil {
		log.Fatalf("get contacts: %v", err)
	}
	for _, contact := range contacts {
		contactCache[contact.PublicKey] = contact.AdvertName
	}

	channelCache := make(map[uint8]string)
	for i := 0; i < int(info.MaxChannels); i++ {
		channel, err := c.GetChannel(ctx, byte(i))
		if err != nil {
			log.Fatalf("get channel: %v", err)
		}
		channelCache[uint8(i)] = channel.Name
	}

	waitingMessages := make(chan client.WaitingMessage, msgBufferSize)
	drainWaiting(ctx, c, waitingMessages)

	cachingClient := &Client{
		client:          c,
		channels:        channelCache,
		contacts:        contactCache,
		waitingMessages: waitingMessages,
		messages:        make(chan *models.Message, msgBufferSize),
		closeClient:     c.Close,
		stopAckPush: c.OnPush(companion.PushSendConfirmed, func(resp companion.Response) {
			if ack, ok := resp.Data.(companion.PushSendConfirmedResponse); ok {
				log.Printf("ACK %08x confirmed (RTT %d ms)", ack.AckCode, ack.RoundTrip)
			}
		}),
		stopMsgPush: c.OnPush(companion.PushMsgWaiting, func(companion.Response) {
			drainWaiting(ctx, c, waitingMessages)
		}),
	}

	go func() {
		for waitingMessage := range waitingMessages {
			cachingClient.messages <- cachingClient.parse(waitingMessage)
		}
	}()

	return cachingClient, nil
}

type Client struct {
	client *client.Client

	// cached at startup
	channels map[uint8]string
	contacts map[[32]byte]string

	// surfaces messages we receive
	waitingMessages chan client.WaitingMessage
	messages        chan *models.Message

	// close these at the end
	closeClient func() error
	stopAckPush func()
	stopMsgPush func()
}

func (c *Client) Messages() <-chan *models.Message {
	return c.messages
}

func (c *Client) Send(ctx context.Context, msg *models.Message) error {
	if msg.Channel == directMsgFlag {
		var pubKey [32]byte
		for pk, name := range c.contacts {
			if name == msg.Sender {
				pubKey = pk
				break
			}
		}
		identity := meshcore.NewIdentity(pubKey)
		if _, err := c.client.SendTextMessage(ctx, identity, msg.Content, meshcore.TxtTypePlain); err != nil {
			fmt.Println(err)
		}
	} else {
		// TODO this range isn't the best...
		for channelIdx, channelName := range c.channels {
			if msg.Channel != channelName {
				continue
			}
			if _, err := c.client.SendChannelTextMessage(ctx, channelIdx, msg.Content, meshcore.TxtTypePlain); err != nil {
				fmt.Println(err)
			}
		}

	}

	return nil
}

func (c *Client) Close() {
	_ = c.closeClient()
	c.stopAckPush()
	c.stopMsgPush()
}

func drainWaiting(ctx context.Context, c *client.Client, out chan<- client.WaitingMessage) {
	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	msgs, err := c.GetWaitingMessages(reqCtx)
	if err != nil {
		log.Printf("get waiting messages: %v", err)
		return
	}
	for _, m := range msgs {
		out <- m
	}
}

func (c *Client) parse(msg client.WaitingMessage) *models.Message {
	if msg.IsChannel {
		fields := strings.Split(msg.Channel.Text, ": ")
		return &models.Message{
			Timestamp: msg.Channel.SenderTimestamp,
			Channel:   c.channels[msg.Channel.ChannelIdx],
			Sender:    fields[0],
			Content:   fields[1],
		}
	}
	var sender string
	for pubKey, name := range c.contacts {
		if msg.Contact.PubKeyPrefix == [6]byte(pubKey[:6]) {
			sender = name
			break
		}
	}
	return &models.Message{
		Timestamp: msg.Contact.SenderTimestamp,
		Channel:   directMsgFlag,
		Sender:    sender,
		Content:   msg.Contact.Text,
	}
}
