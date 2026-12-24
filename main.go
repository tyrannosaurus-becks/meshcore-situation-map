package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/OwlShack/meshcore-go/companion"
	"github.com/OwlShack/meshcore-go/companion/client"
	"github.com/OwlShack/meshcore-go/companion/transport"
	"github.com/tyrannosaurus-becks/meshcore-situation-map/internal/bridge"
)

const (
	addr       = "localhost:9000"
	channelIdx = 0
	portPath   = "/dev/cu.usbmodem1201"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := bridge.Start(ctx, addr, portPath); err != nil {
		log.Fatal(err)
	}

	// 2. Connect meshcore-go over TCP to localhost:9000.
	t := transport.NewTCPTransport(transport.TCPConfig{Address: addr})
	c := client.New(t)
	c.SetErrorHandler(func(err error) { log.Printf("meshcore error: %v", err) })

	connectCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	if err := c.Connect(connectCtx); err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer c.Close()

	info, err := c.DeviceQuery(connectCtx)
	if err != nil {
		log.Fatalf("device query: %v", err)
	}
	fmt.Printf("Firmware %s (%s), %d contacts max\n",
		info.FirmwareVersionStr, info.FirmwareBuildDate, info.MaxContacts)

	contacts, err := c.GetContacts(ctx)
	if err != nil {
		log.Fatalf("get contacts: %v", err)
	}
	channels := make(map[uint8]string)
	for i := 0; i < int(info.MaxChannels); i++ {
		channel, err := c.GetChannel(ctx, byte(i))
		if err != nil {
			log.Fatalf("get channel: %v", err)
		}
		channels[uint8(i)] = channel.Name
	}

	// 3. Receive: drain any queued messages, then listen for pushes & ACKs.
	drainWaiting(ctx, c, contacts, channels)

	stopMsgPush := c.OnPush(companion.PushMsgWaiting, func(companion.Response) {
		drainWaiting(ctx, c, contacts, channels)
	})
	defer stopMsgPush()

	stopAckPush := c.OnPush(companion.PushSendConfirmed, func(resp companion.Response) {
		if ack, ok := resp.Data.(companion.PushSendConfirmedResponse); ok {
			log.Printf("ACK %08x confirmed (RTT %d ms)", ack.AckCode, ack.RoundTrip)
		}
	})
	defer stopAckPush()

	// 4. Send: read lines from stdin.
	//    Format: "<hex-pubkey-prefix> <message>" for DM, or "<message>" for channel.
	fmt.Printf("Type a message for channel %d, or '<hex-pubkey> <msg>' for DM. Ctrl+C to quit.\n", channelIdx)
	go readStdinAndSend(ctx, c, uint8(channelIdx), contacts)

	<-ctx.Done()
	fmt.Println("\nShutting down...")
}

func drainWaiting(ctx context.Context, c *client.Client, contacts []companion.ContactResponse, channels map[uint8]string) {
	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	msgs, err := c.GetWaitingMessages(reqCtx)
	if err != nil {
		log.Printf("get waiting messages: %v", err)
		return
	}
	for _, m := range msgs {
		if m.IsChannel {
			fmt.Printf("[%s] [%s] %s\n", toTime(m.Channel.SenderTimestamp), channels[m.Channel.ChannelIdx], m.Channel.Text)
		} else {
			fmt.Printf("[%s] [Direct Message] %s: %s\n", toTime(m.Contact.SenderTimestamp), naivelyFindContact(contacts, m.Contact.PubKeyPrefix), m.Contact.Text)
		}
	}
}

// TODO this could be much more efficient with a map.
func naivelyFindContact(contacts []companion.ContactResponse, pubKeyPrefix [6]byte) string {
	for _, ct := range contacts {
		if !bytes.Equal(pubKeyPrefix[:], ct.PublicKey[:len(pubKeyPrefix)]) {
			continue
		}
		return ct.AdvertName
	}
	return "contact name not found"
}

func toTime(timestamp uint32) string {
	localTime := time.Unix(int64(timestamp), 0)
	return fmt.Sprintf(localTime.Format("01/02 15:04"))
}

func readStdinAndSend(ctx context.Context, c *client.Client, channelIdx uint8, contacts []companion.ContactResponse) {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		if ctx.Err() != nil {
			return
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		sendCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		parts := strings.SplitN(line, " ", 2)
		if len(parts) == 2 && isHexPrefix(parts[0]) {
			if pubKey, ok := matchContactPubKey(contacts, parts[0]); ok {
				if err := sendDirectMessage(sendCtx, c, pubKey, parts[1]); err != nil {
					log.Printf("send DM failed: %v", err)
				}
				cancel()
				continue
			}
		}

		if err := sendChannelMessage(sendCtx, c, channelIdx, line); err != nil {
			log.Printf("send channel msg failed: %v", err)
		}
		cancel()
	}
}

func isHexPrefix(s string) bool {
	if len(s) < 6 || len(s)%2 != 0 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

func matchContactPubKey(contacts []companion.ContactResponse, hexPrefix string) ([]byte, bool) {
	target := strings.ToLower(hexPrefix)
	for _, ct := range contacts {
		pubkey := ct.Identity().PublicKey()
		encoded := hex.EncodeToString(pubkey[:])
		if strings.HasPrefix(encoded, target) {
			return pubkey[:], true
		}
	}
	return nil, false
}

// Replace these two helpers with the exact method names/structs in your pinned
// OwlShack/meshcore-go version if your go.mod differs.
func sendChannelMessage(ctx context.Context, c *client.Client, channelIdx uint8, text string) error {
	_ = ctx
	_ = c
	_ = channelIdx
	_ = text
	return fmt.Errorf("wire SendChannelMessage / SendChannelTextMsg to your meshcore-go version")
}

func sendDirectMessage(ctx context.Context, c *client.Client, pubKey []byte, text string) error {
	_ = ctx
	_ = c
	_ = pubKey
	_ = text
	return fmt.Errorf("wire SendTextMsg / SendMessage to your meshcore-go version")
}
