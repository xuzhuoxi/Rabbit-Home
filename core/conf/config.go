package conf

import (
	"github.com/xuzhuoxi/infra-go/logx"
)

// HttpConfig holds settings to start the Rabbit-Home HTTP listener.
// HttpConfig 为启动 HTTP 服务所需的配置。
// Used by both internal and external API surfaces.
// 服务于 Internal 与 External 两类接口。
type HttpConfig struct {
	Addr string `yaml:"addr"` // 服务器启动监听地址
}

// HomeConfig is the root YAML configuration for Rabbit-Home.
// HomeConfig 为 Rabbit-Home 的根配置。
// Typically loaded from config.yaml in the working directory.
// 一般对应运行目录下名为 config.yaml 的文件。
type HomeConfig struct {
	Http             HttpConfig        `yaml:"http"`     // http服务配置
	InternalVerifier *InternalVerifier `yaml:"internal"` // 内部Rabbit-Server访问控制配置
	ExternalVerifier *ExternalVerifier `yaml:"external"` // 外网查询访问控制配置
	CfgLog           *logx.CfgLog      `yaml:"log"`      // 日志记录配置
}

// PreProcess normalizes nested verifier settings after YAML load.
// PreProcess 在 YAML 加载后对嵌套校验配置做预处理。
func (o *HomeConfig) PreProcess() {
	if o.InternalVerifier != nil {
		o.InternalVerifier.PreProcess()
	}
	if o.ExternalVerifier != nil {
		o.ExternalVerifier.PreProcess()
	}
}

// VerifyInternalIP reports whether ipAddr is allowed for internal Rabbit-Server calls.
// VerifyInternalIP 检查内部 Rabbit-Server 来源 IP 是否合法。
func (o *HomeConfig) VerifyInternalIP(ipAddr string) bool {
	if len(ipAddr) == 0 {
		return false
	}
	if nil == o.InternalVerifier {
		return true
	}
	return o.InternalVerifier.CheckIpAddr(ipAddr)
}

// VerifyExternalIP reports whether ipAddr is allowed for external client calls.
// VerifyExternalIP 检查外网客户端来源 IP 是否合法。
func (o *HomeConfig) VerifyExternalIP(ipAddr string) bool {
	if len(ipAddr) == 0 {
		return false
	}
	if len(ipAddr) == 0 {
		return false
	}
	if nil == o.ExternalVerifier {
		return true
	}
	return o.ExternalVerifier.CheckIpAddr(ipAddr)
}
