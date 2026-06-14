package client

import (
	"net/url"
	"strconv"

	jsoniter "github.com/json-iterator/go"
	"github.com/xuzhuoxi/Rabbit-Home/core"
	"github.com/xuzhuoxi/Rabbit-Home/core/home"
	"github.com/xuzhuoxi/infra-go/cryptox"
	"github.com/xuzhuoxi/infra-go/cryptox/asymmetric"
	"github.com/xuzhuoxi/infra-go/netx/httpx"
)

// LinkWithPost registers an instance to Rabbit-Home via HTTP POST form.
// LinkWithPost 通过 HTTP POST 表单向 Rabbit-Home 注册实例。
// homeAddrUrl: Rabbit-Home server URL without path; actual path is home.PatternLink ("/link").
// homeAddrUrl: Rabbit-Home 服务器地址，不需要包含 Pattern，实际 Pattern 是 home.PatternLink，即 "/link"。
// info: basic instance info; Signature must be set when signature auth is enabled.
// info: 游戏服务器实例基本信息；启用签名认证时必须设置 Signature。
// weight: load weight; larger values mean higher pressure.
// weight: 实例压力系数，值越大表示服务器压力越高。
// cb: optional response callback; nil ignores the response body handling.
// cb: 回调，传入 nil 表示不处理。
// Returns an error when the HTTP call or serialization fails.
// 返回值：若调用或序列化出错则返回错误信息。
func LinkWithPost(homeAddrUrl string, info core.LinkInfo, weight float64, cb httpx.ReqCallBack) error {
	bs, err := jsoniter.Marshal(info)
	if nil != err {
		return err
	}
	w := core.Base64Encoding.EncodeToString([]byte(strconv.FormatFloat(weight, 'f', -1, 64)))
	data := core.Base64Encoding.EncodeToString(bs)
	value := make(url.Values)
	value.Set(core.HttpKeyData, data)
	value.Set(core.HttpKeyWeight, w)
	httpUrl := homeAddrUrl + home.PatternLink
	return httpx.HttpPostForm(httpUrl, value, cb)
}

// UnlinkWithPost unregisters an instance from Rabbit-Home via HTTP POST form.
// UnlinkWithPost 通过 HTTP POST 表单从 Rabbit-Home 注销实例。
// homeAddrUrl: Rabbit-Home server URL without path; actual path is home.PatternUnlink ("/unlink").
// homeAddrUrl: Rabbit-Home 服务器地址，不需要包含 Pattern，实际 Pattern 是 home.PatternUnlink，即 "/unlink"。
// info: unlink payload; Signature must be set when signature auth is enabled.
// info: 移除服务器必要信息；启用签名认证时必须设置 Signature。
// cb: optional response callback; nil ignores the response body handling.
// cb: 回调，传入 nil 表示不处理。
// Returns an error when the HTTP call or serialization fails.
// 返回值：若调用或序列化出错则返回错误信息。
func UnlinkWithPost(homeAddrUrl string, info core.UnlinkInfo, cb httpx.ReqCallBack) error {
	bs, err := jsoniter.Marshal(info)
	if nil != err {
		return err
	}
	data := core.Base64Encoding.EncodeToString(bs)
	value := make(url.Values)
	value.Set(core.HttpKeyData, data)
	httpUrl := homeAddrUrl + home.PatternUnlink
	return httpx.HttpPostForm(httpUrl, value, cb)
}

// UpdateWithPost updates simple instance state on Rabbit-Home via HTTP POST form.
// UpdateWithPost 通过 HTTP POST 表单更新 Rabbit-Home 上的简单实例状态。
// homeAddrUrl: Rabbit-Home server URL without path; actual path is home.PatternUpdate ("/update").
// homeAddrUrl: Rabbit-Home 服务器地址，不需要包含 Pattern，实际 Pattern 是 home.PatternUpdate，即 "/update"。
// info: simple instance state.
// info: 服务器状态信息。
// encryptCipher: optional AES encryptor; nil sends plaintext JSON after Base64.
// encryptCipher: AES 加密处理器，传入 nil 表示不加密。
// cb: optional response callback; nil ignores the response body handling.
// cb: 回调，传入 nil 表示不处理。
// Returns an error when the HTTP call or serialization fails.
// 返回值：若调用或序列化出错则返回错误信息。
func UpdateWithPost(homeAddrUrl string, info core.UpdateInfo, encryptCipher cryptox.IEncryptCipher, cb httpx.ReqCallBack) error {
	id := core.Base64Encoding.EncodeToString([]byte(info.Id))
	bs, err := jsoniter.Marshal(info)
	if nil != err {
		return err
	}
	if nil != encryptCipher {
		bs, err = encryptCipher.Encrypt(bs)
		if nil != err {
			return err
		}
	}
	data := core.Base64Encoding.EncodeToString(bs)
	value := make(url.Values)
	value.Set(core.HttpKeyId, id)
	value.Set(core.HttpKeyData, data)
	httpUrl := homeAddrUrl + home.PatternUpdate
	return httpx.HttpPostForm(httpUrl, value, cb)
}

// UpdateDetailWithPost updates detailed instance state on Rabbit-Home via HTTP POST form.
// UpdateDetailWithPost 通过 HTTP POST 表单更新 Rabbit-Home 上的详细实例状态。
// homeAddrUrl: Rabbit-Home server URL without path; actual path is home.PatternUpdate ("/update").
// homeAddrUrl: Rabbit-Home 服务器地址，不需要包含 Pattern，实际 Pattern 是 home.PatternUpdate，即 "/update"。
// detail: detailed instance statistics.
// detail: 服务器详细状态信息。
// encryptCipher: optional AES encryptor; nil sends plaintext JSON after Base64.
// encryptCipher: AES 加密处理器，传入 nil 表示不加密。
// cb: optional response callback; nil ignores the response body handling.
// cb: 回调，传入 nil 表示不处理。
// Returns an error when the HTTP call or serialization fails.
// 返回值：若调用或序列化出错则返回错误信息。
func UpdateDetailWithPost(homeAddrUrl string, detail core.UpdateDetailInfo, encryptCipher cryptox.IEncryptCipher, cb httpx.ReqCallBack) error {
	id := core.Base64Encoding.EncodeToString([]byte(detail.Id))
	bs, err := jsoniter.Marshal(detail)
	if nil != err {
		return err
	}
	if nil != encryptCipher {
		bs, err = encryptCipher.Encrypt(bs)
		if nil != err {
			return err
		}
	}
	data := core.Base64Encoding.EncodeToString(bs)
	value := make(url.Values)
	value.Set(core.HttpKeyId, id)
	value.Set(core.HttpKeyData, data)
	value.Set(core.HttpKeyDetail, "true")
	httpUrl := homeAddrUrl + home.PatternUpdate
	return httpx.HttpPostForm(httpUrl, value, cb)
}

// QueryRouteWithPost queries a suitable server instance via HTTP POST form.
// QueryRouteWithPost 通过 HTTP POST 表单发起路由请求，获取合适的服务器实例信息。
// homeAddrUrl: Rabbit-Home server URL without path; actual path is home.PatternRoute ("/route").
// homeAddrUrl: Rabbit-Home 服务器地址，不需要包含 Pattern，实际 Pattern 是 home.PatternRoute，即 "/route"。
// queryRoute: route lookup request.
// queryRoute: 路由请求信息。
// publicRsaCipher: Rabbit-Home RSA public encryptor; nil sends plaintext JSON after Base64.
// publicRsaCipher: 签名公钥，如果启用签名认证，则必须设置。
// cb: optional response callback; nil ignores the response body handling.
// cb: 回调，传入 nil 表示不处理。
// Returns an error when the HTTP call or serialization fails.
// 返回值：若调用或序列化出错则返回错误信息。
func QueryRouteWithPost(homeAddrUrl string, queryRoute core.QueryRouteInfo, publicRsaCipher asymmetric.IRSAPublicCipher, cb httpx.ReqCallBack) error {
	bs, err := jsoniter.Marshal(queryRoute)
	if nil != err {
		return err
	}
	if nil != publicRsaCipher {
		bs, err = publicRsaCipher.Encrypt(bs)
		if nil != err {
			return err
		}
	}
	date := core.Base64Encoding.EncodeToString(bs)
	value := make(url.Values)
	value.Set(core.HttpKeyQuery, date)
	httpUrl := homeAddrUrl + home.PatternRoute
	return httpx.HttpPostForm(httpUrl, value, cb)
}
