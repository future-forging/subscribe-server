package main

import (
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"

	_ "subscribe-server/internal/packed"

	"github.com/gogf/gf/v2/os/gctx"

	"subscribe-server/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
