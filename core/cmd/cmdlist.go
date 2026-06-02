package cmd

import (
	"fmt"

	"github.com/xuzhuoxi/Rabbit-Home/core/home"
	"github.com/xuzhuoxi/infra-go/cmdx"
)

const (
	listName       = "name"
	listOn         = "on"
	listPlatformId = "pid"
)

// OnCmdList handles the list command to print registered entities.
// OnCmdList 处理 list 命令，打印已注册实例列表。
// Usage: list -name=Name -on=[true|false] -pid=PID
// 用法：list -name=Name -on=[true|false] -pid=PID
func OnCmdList(flagSet *cmdx.FlagSetExtend, args []string) {
	name := flagSet.String(listName, "", "-name=Name")
	on := flagSet.Bool(listOn, false, "-on=[true|false]")
	pId := flagSet.String(listPlatformId, "", "-pid=PlatformId")
	flagSet.Parse(args)

	bName := flagSet.CheckKey(listName)
	bOn := flagSet.CheckKey(listOn)
	bPId := flagSet.CheckKey(listPlatformId)

	entities := home.GlobalHomeServer.GetEntities(func(each home.RegisteredEntity) bool {
		if bName && each.TypeName != *name {
			return false
		}
		if bOn && each.IsTimeout() != *on {
			return false
		}
		if bPId && each.PlatformId == *pId {
			return false
		}
		return true
	})
	if len(entities) == 0 {
		return
	}
	for _, entity := range entities {
		fmt.Println(entity.String())
	}
}
