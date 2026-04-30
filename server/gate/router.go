package gate

import (
	"leaf/server/game"
	"leaf/server/msg"
)

func init() {
	msg.Processor.SetRouter(&msg.Hello{}, game.ChanRPC)
}
