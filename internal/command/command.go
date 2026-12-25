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
	has := commandPrefix == string(content[0])
	return has
}

func Execute(content string) (response string) {
	content = strings.TrimPrefix(content, commandPrefix)
	return registry[content]()
}
