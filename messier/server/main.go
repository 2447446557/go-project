package main

import (
	"github.com/gogf/gf/frame/g"
	_ "messier-server/boot"
	_ "messier-server/router"
)

func main() {
	s := g.Server()
	s.Run()
}
