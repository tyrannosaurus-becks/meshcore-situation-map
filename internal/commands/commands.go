package commands

import (
	"github.com/tyrannosaurus-becks/meshcore-situation-map/internal/commands/registry"
	"github.com/tyrannosaurus-becks/meshcore-situation-map/internal/models"
)

type command interface {
	Process(msg *models.Message) (responses []string)
}

var allCommands = func() []command {

	pingHandler := &registry.PingHandler{}
	replayHandler := registry.NewReplayHandler()

	return []command{
		pingHandler,
		replayHandler,
	}
}()

func Process(msg *models.Message) []string {
	var allResponses []string
	for _, c := range allCommands {
		responses := c.Process(msg)
		allResponses = append(allResponses, responses...)
	}
	return allResponses
}
