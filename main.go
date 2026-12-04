package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/OwlShack/meshcore-go/companion"
	"github.com/OwlShack/meshcore-go/companion/client"
	"github.com/OwlShack/meshcore-go/companion/transport"
	"github.com/jdkato/prose/v3"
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

type MapPin struct {
	Place string  `json:"place"`
	Need  string  `json:"need"`
	Color string  `json:"color"`
	Lat   float64 `json:"lat"`
	Lon   float64 `json:"lon"`
}

func toMapPin(ctx context.Context, message client.WaitingMessage) (*MapPin, bool) {
	// TODO
	return nil, false
}

func addToMap(ctx context.Context, pin *MapPin) error {
	// TODO
	return nil
}

var localPlaces = map[string][2]float64{
	"legacy emanuel hospital": {45.5436, -122.6754},
}

func classifyNeed(text string) (need string, color string) {
	lower := strings.ToLower(text)
	switch {
	case strings.Contains(lower, "volunteer"):
		return "volunteers", "blue"
	case strings.Contains(lower, "suppl"):
		return "supplies", "red"
	default:
		return "other", "green"
	}
}

func extractPlace(text string) string {
	doc, err := prose.NewDocument(text)
	if err == nil {
		var parts []string
		for _, ent := range doc.Entities() {
			if ent.Label == "FAC" || ent.Label == "ORG" || ent.Label == "GPE" || ent.Label == "LOC" {
				parts = append(parts, ent.Text)
			}
		}
		if len(parts) > 0 {
			return strings.Join(parts, " ")
		}
	}
	// Fallback before action verb if NER misses a facility name
	if idx := strings.Index(strings.ToLower(text), " needs "); idx > 0 {
		return strings.TrimSpace(text[:idx])
	}
	return text
}

func foo() {
	input := "Legacy Emanuel Hospital needs volunteers"
	place := extractPlace(input)
	need, color := classifyNeed(input)

	pin := MapPin{
		Place: place,
		Need:  need,
		Color: color,
	}
	if coords, ok := localPlaces[strings.ToLower(place)]; ok {
		pin.Lat = coords[0]
		pin.Lon = coords[1]
	}

	out, _ := json.MarshalIndent(pin, "", "  ")
	fmt.Println(string(out))
}
