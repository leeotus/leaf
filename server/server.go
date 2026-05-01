package main

import (
	"fmt"
	"leaf"
	lconf "leaf/conf"
	"leaf/server/conf"
	"leaf/server/game"
	"leaf/server/gate"
	"leaf/server/login"
)

func main() {
	lconf.LogLevel = conf.Server.LogLevel
	lconf.LogPath = conf.Server.LogPath
	lconf.LogFlag = conf.LogFlag
	lconf.ConsolePort = conf.Server.ConsolePort
	lconf.ProfilePath = conf.Server.ProfilePath

	fmt.Println("leaf server starting ...")

	leaf.Run(
		game.Module,
		gate.Module,
		login.Module,
	)
}
