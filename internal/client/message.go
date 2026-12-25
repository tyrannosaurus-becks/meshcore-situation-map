package client

import (
	"fmt"
	"time"
)

type Message struct {
	Timestamp uint32
	Channel   string
	Sender    string
	Content   string
}

func (m *Message) String() string {
	return fmt.Sprintf("[%s] [%s] %s: %s", m.PrettyTimestamp(), m.Channel, m.Sender, m.Content)
}

func (m *Message) PrettyTimestamp() string {
	localTime := time.Unix(int64(m.Timestamp), 0)
	return fmt.Sprintf(localTime.Format("01/02 15:04"))
}
