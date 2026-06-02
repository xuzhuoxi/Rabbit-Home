package cmd

import (
	"fmt"

	"github.com/xuzhuoxi/Rabbit-Home/core/home"
	"github.com/xuzhuoxi/infra-go/cmdx"
)

const (
	kickId = "id"
)

// OnCmdKick handles the kick command to remove an entity by id.
// OnCmdKick 处理 kick 命令，按实例 Id 踢除注册。
// Usage: -id=Name
// 用法：-id=Name
func OnCmdKick(flagSet *cmdx.FlagSetExtend, args []string) {
	id := flagSet.String(kickId, "", "-n=Name")
	flagSet.Parse(args)
	if *id == "" && !flagSet.CheckKey(kickId) {
		fmt.Println("Command \"" + flagSet.Name() + "\" args error!")
		return
	}

	entity, ok := home.GlobalHomeServer.RemoveEntity(*id)
	if !ok || nil == entity {
		fmt.Println(fmt.Sprintf("Kick Entity(%s) fail! Entity is not exist!", *id))
		return
	}
	fmt.Println(fmt.Sprintf("Kick Entity(%s) Succ!", *id))
}
