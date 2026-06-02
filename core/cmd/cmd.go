package cmd

import (
	"github.com/xuzhuoxi/Rabbit-Home/core"
	"github.com/xuzhuoxi/infra-go/cmdx"
)

// StartCmdListener starts the blocking interactive command-line listener.
// StartCmdListener 启动阻塞式交互命令行监听（list、info、kick）。
func StartCmdListener() {
	cmdLine := cmdx.CreateCommandLineListener("请输入命令：", 0)
	cmdLine.MapCommand(core.CmcList, OnCmdList)
	cmdLine.MapCommand(core.CmdInfo, OnCmdInfo)
	cmdLine.MapCommand(core.CmdKick, OnCmdKick)

	cmdLine.StartListen() //这里会发生阻塞，保证程序不会结束
}
