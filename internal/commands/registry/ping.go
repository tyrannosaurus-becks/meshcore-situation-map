package registry

import "github.com/tyrannosaurus-becks/meshcore-situation-map/internal/models"

type PingHandler struct{}

func (h *PingHandler) Process(msg *models.Message) (responses []string) {
	if msg.Content != "/ping" {
		return nil
	}
	return []string{"pong"}
}
