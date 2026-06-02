package home

import (
	"net/http"
	"sync"

	"github.com/xuzhuoxi/Rabbit-Home/core/conf"
	"github.com/xuzhuoxi/infra-go/logx"
)

const (
	// DefaultPort is the default HTTP listen port.
	// DefaultPort 为默认 HTTP 监听端口。
	DefaultPort = 80
	// DefaultAddr is the default HTTP listen address.
	// DefaultAddr 为默认 HTTP 监听地址。
	DefaultAddr = ":80"

	// PatternLink is the HTTP path for instance registration.
	// PatternLink 为实例注册的 HTTP 路径。
	PatternLink = "/link"
	// PatternUnlink is the HTTP path for instance unregister.
	// PatternUnlink 为实例注销的 HTTP 路径。
	PatternUnlink = "/unlink"
	// PatternUpdate is the HTTP path for instance state update.
	// PatternUpdate 为实例状态更新的 HTTP 路径。
	PatternUpdate = "/update"
	// PatternRoute is the HTTP path for client route lookup.
	// PatternRoute 为客户端路由查询的 HTTP 路径。
	PatternRoute = "/route"
)

var (
	// GlobalHomeServer is the process-wide Rabbit-Home server instance.
	// GlobalHomeServer 为进程级 Rabbit-Home 服务实例。
	GlobalHomeServer IRabbitHomeServer
	// GlobalHomeConfig holds the loaded YAML configuration.
	// GlobalHomeConfig 为已加载的 YAML 配置。
	GlobalHomeConfig *conf.HomeConfig
	// GlobalLogger is the process-wide logger.
	// GlobalLogger 为进程级日志记录器。
	GlobalLogger logx.ILogger

	// GlobalLock guards link and unlink critical sections.
	// GlobalLock 保护注册与注销的临界区。
	GlobalLock sync.RWMutex
)

type mapHandleInfo struct {
	Pattern string
	Handler func() http.Handler
}

var (
	mapHandlerList []mapHandleInfo
)

func init() {
	GlobalLogger = logx.NewLogger()
	GlobalLogger.SetConfig(logx.LogConfig{Type: logx.TypeConsole, Level: logx.LevelAll})
}

// RegisterMapHandler registers an HTTP pattern and handler factory before StartHomeServer.
// RegisterMapHandler 在启动前注册 HTTP 路径与处理器工厂函数。
func RegisterMapHandler(pattern string, newHandler func() http.Handler) {
	mapHandlerList = append(mapHandlerList, mapHandleInfo{Pattern: pattern, Handler: newHandler})
}

// StartHomeServer initializes config, logger, and blocks serving HTTP.
// StartHomeServer 初始化配置与日志并阻塞启动 HTTP 服务。
func StartHomeServer() {
	if nil == GlobalHomeServer {
		GlobalHomeServer = NewRabbitHomeServer()
		GlobalHomeServer.Init()
	}
	initConfig()
	updateLogger()
	err := GlobalHomeServer.StartByAddr(GlobalHomeConfig.Http.Addr)
	if nil != err {
		panic(err)
	}
}

// StopHomeServer stops the global home HTTP server.
// StopHomeServer 停止全局 Home HTTP 服务。
func StopHomeServer() {
	if nil == GlobalHomeServer {
		return
	}
	err := GlobalHomeServer.Stop()
	if nil != err {
		panic(err)
	}
}
