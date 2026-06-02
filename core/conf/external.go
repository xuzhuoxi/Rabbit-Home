package conf

import (
	"net/http"

	"github.com/xuzhuoxi/Rabbit-Home/core/conf/verifier"
)

// ExternalVerifier configures access control for external clients.
// ExternalVerifier 为外网客户端配置访问控制。
type ExternalVerifier struct {
	Post        bool                          `yaml:"post"`       // 接受的HTTP请求方式
	IpVerifier  *verifier.IpVerifier          `yaml:"ip-verify"`  // IP访问控制
	KeyVerifier *verifier.ExternalKeyVerifier `yaml:"key-verify"` // 密钥验证配置
}

// PreProcess normalizes nested IP and key verifier settings.
// PreProcess 对原始数据进行预处理。
func (o *ExternalVerifier) PreProcess() {
	if nil != o.IpVerifier {
		o.IpVerifier.PreProcess()
	}
	if nil != o.KeyVerifier {
		o.KeyVerifier.PreProcess()
	}
}

// VerifyPost reports whether the request HTTP method matches configuration.
// VerifyPost 检查请求是否为 POST 请求。
// When Post is true the method must be POST; otherwise it must be GET.
// 合格要求：1. 若配置启用 POST，则必须为 POST；2. 若配置禁用 POST，则必须为 GET。
func (o *ExternalVerifier) VerifyPost(req *http.Request) bool {
	if o.Post {
		return req.Method == http.MethodPost
	}
	return req.Method == http.MethodGet
}

// CheckIpAddr reports whether ipAddr passes external IP rules.
// CheckIpAddr 检查请求的 IP 地址是否合法。
// When IpVerifier is nil all addresses are allowed.
// 合格要求：1. 未配置 IP 控制则直接通过；2. 已配置则按 IpVerifier.CheckIpAddr 判断。
func (o *ExternalVerifier) CheckIpAddr(ipAddr string) bool {
	if nil == o.IpVerifier {
		return true
	}
	return o.IpVerifier.CheckIpAddr(ipAddr)
}
