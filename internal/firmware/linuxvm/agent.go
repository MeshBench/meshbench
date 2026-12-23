package linuxvm

import (
	"embed"
	"errors"
)

//go:generate env CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags=-s -o guestbin/meshbench-guest ./guest

// guestbin holds the guest agent, which the release build generates before it
// compiles. The README is there so a checkout without it still compiles.
//
//go:embed guestbin
var guestbin embed.FS

// ErrNoAgent is a build without the agent in it.
var ErrNoAgent = errors.New("this build of MeshBench carries no Linux VM agent: " +
	"run go generate ./internal/firmware/linuxvm before building it")

// Agent is the guest's first process, for the image to carry as /init.
func Agent() ([]byte, error) {
	b, err := guestbin.ReadFile("guestbin/meshbench-guest")
	if err != nil {
		return nil, ErrNoAgent
	}
	return b, nil
}
