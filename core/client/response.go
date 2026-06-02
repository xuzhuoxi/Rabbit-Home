package client

import (
	"net/http"

	"github.com/xuzhuoxi/Rabbit-Home/core"
	"github.com/xuzhuoxi/Rabbit-Home/core/utils"
	"github.com/xuzhuoxi/infra-go/cryptox"
)

// ParseLinkBackInfo parses the HTTP response from a link request.
// ParseLinkBackInfo 解析连接（注册）请求的 HTTP 响应。
// sucBackInfo: success payload when status is OK.
// sucBackInfo: 连接成功返回信息，因为无重要信息，不需要加密数据。
// failBackInfo: failure envelope when status is not OK.
// failBackInfo: 连接失败返回信息。
// err: decode or decrypt error.
// err: 数据处理失败错误。
func ParseLinkBackInfo(res *http.Response, body *[]byte, decryptCipher cryptox.IDecryptCipher) (sucBackInfo *core.LinkBackInfo, failBackInfo *core.HomeResponseInfo, err error) {
	if res.StatusCode != http.StatusOK {
		failBackInfo, err = utils.ParseHomeResponseInfo(*body)
		return
	}
	sucBackInfo = &core.LinkBackInfo{}
	err = utils.ParseDate(*body, sucBackInfo, decryptCipher)
	if nil != err {
		return nil, nil, err
	}
	return
}

// ParseUnlinkBackInfo parses the HTTP response from an unlink request.
// ParseUnlinkBackInfo 解析取消连接请求的 HTTP 响应。
// sucBackInfo: success payload when status is OK.
// sucBackInfo: 连接成功返回信息，因为无重要信息，不需要加密数据。
// failBackInfo: failure envelope when status is not OK.
// failBackInfo: 连接失败返回信息。
// err: decode error.
// err: 数据处理失败错误。
func ParseUnlinkBackInfo(res *http.Response, body *[]byte) (sucBackInfo *core.UnlinkBackInfo, failBackInfo *core.HomeResponseInfo, err error) {
	if res.StatusCode != http.StatusOK {
		failBackInfo, err = utils.ParseHomeResponseInfo(*body)
		return
	}
	sucBackInfo = &core.UnlinkBackInfo{}
	err = utils.ParseDate(*body, sucBackInfo, nil)
	if nil != err {
		return nil, nil, err
	}
	return
}

// ParseUpdateBackInfo parses the HTTP response from an update request.
// ParseUpdateBackInfo 解析更新请求的 HTTP 响应。
// failBackInfo: failure envelope when status is not OK.
// failBackInfo: 更新失败返回信息。
// err: decode error.
// err: 数据处理失败错误。
// On success the server returns an empty body and both return values are nil.
// 更新成功时不返回任何信息。
func ParseUpdateBackInfo(res *http.Response, body *[]byte) (failBackInfo *core.HomeResponseInfo, err error) {
	if res.StatusCode != http.StatusOK {
		failBackInfo, err = utils.ParseHomeResponseInfo(*body)
		return
	}
	return nil, nil
}

// ParseQueryRouteBackInfo parses the HTTP response from a route query request.
// ParseQueryRouteBackInfo 解析查询路由请求的 HTTP 响应。
// sucBackInfo: success route payload when status is OK.
// sucBackInfo: 查询路由成功返回信息。
// failBackInfo: failure envelope when status is not OK.
// failBackInfo: 查询路由失败返回信息。
// err: decode error.
// err: 数据处理失败错误。
func ParseQueryRouteBackInfo(res *http.Response, body *[]byte) (sucBackInfo *core.QueryRouteBackInfo, failBackInfo *core.HomeResponseInfo, err error) {
	if res.StatusCode != http.StatusOK {
		failBackInfo, err = utils.ParseHomeResponseInfo(*body)
		return
	}
	sucBackInfo = &core.QueryRouteBackInfo{}
	err = utils.ParseDate(*body, sucBackInfo, nil)
	if nil != err {
		return nil, nil, err
	}
	return
}
