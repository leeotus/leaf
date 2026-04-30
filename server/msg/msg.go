package msg

import (
	"leaf/network/json"
)

var Processor = json.NewProcessor()

// 消息体
type Hello struct {
	Name string
}

func init() {
	Processor.Register(&Hello{})
}
