package cmd

import (
	"fmt"

	"github.com/xuzhuoxi/Rabbit-Home/core/home"
	"github.com/xuzhuoxi/infra-go/cmdx"
)

const (
	infoId = "id"
)

// OnCmdInfo handles the info command to print one entity's details.
// OnCmdInfo 处理 info 命令，打印单个实例的详细信息。
// Usage: info -id=ID
// 用法：info -id=ID
func OnCmdInfo(flagSet *cmdx.FlagSetExtend, args []string) {
	id := flagSet.String(infoId, "", "-id=Id")
	flagSet.Parse(args)
	if *id == "" && !flagSet.CheckKey(infoId) {
		fmt.Println("Command \"" + flagSet.Name() + "\" args error!")
		return
	}
	entity, ok := home.GlobalHomeServer.GetEntityById(*id)
	if !ok {
		fmt.Println("no such id")
		return
	}
	fmt.Println(entity.DetailString())
}
