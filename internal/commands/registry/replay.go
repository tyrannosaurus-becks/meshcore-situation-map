package registry

import (
	"strconv"
	"strings"

	"github.com/tyrannosaurus-becks/meshcore-situation-map/internal/models"
)

const maxCacheSize = 32

func NewReplayHandler() *ReplayHandler {
	return &ReplayHandler{
		cache: make(map[string]*fifoCache),
	}
}

type ReplayHandler struct {
	// channel name to a cache of its last 32 messages
	cache map[string]*fifoCache
}

func (r *ReplayHandler) Process(msg *models.Message) (responses []string) {
	r.cacheMessage(msg)
	if !strings.HasPrefix(msg.Content, "/replay") {
		return nil
	}
	numMessages, err := strconv.Atoi(strings.TrimPrefix(msg.Content, "/replay "))
	if err != nil {
		responses = append(responses, "correct use: '/replay 10'")
		return
	}
	messages := r.cache[msg.Channel].Replay(numMessages)
	for _, message := range messages {
		responses = append(responses, message.String())
	}
	return responses
}

func (r *ReplayHandler) cacheMessage(msg *models.Message) {
	messages, exists := r.cache[msg.Channel]
	if !exists {
		messages = &fifoCache{}
	}
	messages.Add(msg)
	r.cache[msg.Channel] = messages
}

type fifoCache struct {
	messages   [maxCacheSize]*models.Message
	totalAdded int
}

func (f *fifoCache) Add(msg *models.Message) {
	copy(f.messages[1:], f.messages[:])
	f.messages[0] = msg
	f.totalAdded++
}

func (f *fifoCache) Replay(numMessages int) []*models.Message {
	if numMessages < 0 {
		numMessages = 0
	}
	if numMessages > maxCacheSize {
		numMessages = maxCacheSize
	}
	if numMessages > f.totalAdded {
		numMessages = f.totalAdded
	}
	return f.messages[:numMessages]
}
