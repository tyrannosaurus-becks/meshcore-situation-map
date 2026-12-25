package command

import (
	"strings"

	"github.com/tyrannosaurus-becks/meshcore-situation-map/internal/command/commands"
)

const commandPrefix = "/"

var registry = map[string]func() string{
	"ping": commands.Ping,
}

func Detected(content string) bool {
	return commandPrefix == string(content[len(commandPrefix)-1])
}

func Execute(content string) (response string) {
	content = strings.TrimPrefix(content, commandPrefix)
	return registry[content]()
}
