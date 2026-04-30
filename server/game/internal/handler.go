package internal

import (
	"leaf/gate"
	"leaf/log"
	"leaf/server/msg"
	"reflect"
)

func init() {
	handler(&msg.Hello{}, handleHello)
}

func handler(m, h any) {
	skeleton.RegisterChanRPC(reflect.TypeOf(m), h)
}

func handleHello(args []interface{}) {
	m := args[0].(*msg.Hello) // 收到hello消息
	a := args[1].(gate.Agent) // 消息的发送者

	log.Debug("hello %v", m.Name) // 输出收到的消息
	a.WriteMsg(&msg.Hello{        // 给发送者发送一个消息
		Name: "World",
	})
}
