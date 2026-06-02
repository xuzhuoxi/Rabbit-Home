package conf

import (
	"net/http"

	"github.com/xuzhuoxi/Rabbit-Home/core"
	"github.com/xuzhuoxi/Rabbit-Home/core/conf/verifier"
	"github.com/xuzhuoxi/infra-go/timex"
)

// InternalVerifier configures access control for internal Rabbit-Server instances.
// InternalVerifier 为内部 Rabbit-Server 实例配置访问控制。
type InternalVerifier struct {
	TimeoutStr  string                        `yaml:"timeout"`    // 内部Rabbit-Server实例超时设置
	Post        bool                          `yaml:"post"`       // 接受的HTTP请求方式
	IpVerifier  *verifier.IpVerifier          `yaml:"ip-verify"`  // IP访问控制
	KeyVerifier *verifier.InternalKeyVerifier `yaml:"key-verify"` // 内部Rabbit-Server实例 密钥校验配置

	timeout int64
}

// PreProcess parses timeout and nested verifier settings.
// PreProcess 对原始数据进行预处理。
func (o *InternalVerifier) PreProcess() {
	if len(o.TimeoutStr) == 0 {
		o.timeout = core.LinkedTimeout
	} else {
		o.timeout = int64(timex.ParseDuration(o.TimeoutStr))
	}
	if nil != o.IpVerifier {
		o.IpVerifier.PreProcess()
	}
	if nil != o.KeyVerifier {
		o.KeyVerifier.PreProcess()
	}
}

// Timeout returns the instance heartbeat timeout in nanoseconds.
// Timeout 返回实例心跳超时时长（纳秒）。
func (o *InternalVerifier) Timeout() int64 {
	return o.timeout
}

// VerifyPost reports whether the request HTTP method matches configuration.
// VerifyPost 检查请求是否为 POST 请求。
// When Post is true the method must be POST; otherwise it must be GET.
// 合格要求：1. 若配置启用 POST，则必须为 POST；2. 若配置禁用 POST，则必须为 GET。
func (o *InternalVerifier) VerifyPost(req *http.Request) bool {
	if o.Post {
		return req.Method == http.MethodPost
	}
	return req.Method == http.MethodGet
}

// CheckIpAddr reports whether ipAddr passes internal IP rules.
// CheckIpAddr 检查请求的 IP 地址是否合法。
// When IpVerifier is nil all addresses are allowed.
// 合格要求：1. 未配置 IP 控制则直接通过；2. 已配置则按 IpVerifier.CheckIpAddr 判断。
func (o *InternalVerifier) CheckIpAddr(ipAddr string) bool {
	if nil == o.IpVerifier {
		return true
	}
	return o.IpVerifier.CheckIpAddr(ipAddr)
}
