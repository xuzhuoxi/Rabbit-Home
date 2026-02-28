// Package conf
// Create on 2025/4/5
// @author xuzhuoxi
package conf

import (
	"net/http"

	"github.com/xuzhuoxi/Rabbit-Home/core"
	"github.com/xuzhuoxi/Rabbit-Home/core/conf/verifier"
	"github.com/xuzhuoxi/infra-go/timex"
)

// InternalVerifier 内部Rabbit-Server实例 服务配置
type InternalVerifier struct {
	TimeoutStr  string                        `yaml:"timeout"`    // 内部Rabbit-Server实例超时设置
	Post        bool                          `yaml:"post"`       // 接受的HTTP请求方式
	IpVerifier  *verifier.IpVerifier          `yaml:"ip-verify"`  // IP访问控制
	KeyVerifier *verifier.InternalKeyVerifier `yaml:"key-verify"` // 内部Rabbit-Server实例 密钥校验配置

	timeout int64
}

// PreProcess 对原始数据进行预处理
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

func (o *InternalVerifier) Timeout() int64 {
	return o.timeout
}

// VerifyPost 检查请求是否为POST请求
// 合格要求：
// 1. 如果配置启用了POST请求，则必须为POST请求
// 2. 如果配置禁用了POST请求，则必须为GET请求
func (o *InternalVerifier) VerifyPost(req *http.Request) bool {
	if o.Post {
		return req.Method == http.MethodPost
	}
	return req.Method == http.MethodGet
}

// CheckIpAddr 检查请求的IP地址是否合法
// 合格要求：
// 1. 如果没有配置相关IP控制信息，则直接通过
// 2. 如果配置了IP控制信息，则根据IpVerifier.CheckIpAddr函数进行判断
func (o *InternalVerifier) CheckIpAddr(ipAddr string) bool {
	if nil == o.IpVerifier {
		return true
	}
	return o.IpVerifier.CheckIpAddr(ipAddr)
}
