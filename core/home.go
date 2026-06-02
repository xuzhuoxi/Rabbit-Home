package core

import (
	"encoding/base64"
	"fmt"
)

// HomeResponseInfo is the extended response envelope from Rabbit-Home.
// HomeResponseInfo 表示 Rabbit-Home 返回的扩展响应结构。
type HomeResponseInfo struct {
	ExtCode int    `json:"code"`  // 扩展状态码
	Info    string `json:"value"` // 通常为通过base64转化的json字符串
	Other   string `json:"other"` // 通常为通过base64转化的json字符串
}

// String returns a debug representation of HomeResponseInfo.
// String 返回 HomeResponseInfo 的调试字符串。
func (h HomeResponseInfo) String() string {
	return fmt.Sprintf("HomeResponseInfo{ExtCode=%d,Info='%s',Other='%s'}", h.ExtCode, h.Info, h.Other)
}

var (
	// Base64Encoding is the RawURLEncoding codec used on the wire.
	// Base64Encoding 为线上通信使用的 RawURLEncoding 编解码器。
	Base64Encoding = base64.RawURLEncoding
)

// Cmd ---------- ---------- ---------- ---------- ---------- ----------

const (
	// CmcState is the command name to view server state.
	// CmcState 为查看服务器状态的命令名。
	CmcState = "state"
	// CmcList is the command name to list registered instances.
	// CmcList 为查看实例列表的命令名。
	CmcList = "list"
	// CmdInfo is the command name to view one instance's details.
	// CmdInfo 为查看单个实例信息的命令名。
	CmdInfo = "info"
	// CmdKick is the command name to kick an instance off the registry.
	// CmdKick 为踢除实例的命令名。
	CmdKick = "kick"
)

// Rabbit-Server HTTP keys ---------- ---------- ---------- ---------- ---------- ----------

const (
	// HttpKeyId is the query key for instance id.
	// HttpKeyId 为实例 Id 的查询参数名。
	HttpKeyId = "id"
	// HttpKeyData is the query key for Base64-encoded JSON payload.
	// HttpKeyData 为 Base64 编码 JSON 载荷的查询参数名。
	HttpKeyData = "d"
	// HttpKeyDetail is the query key for the detailed-update flag.
	// HttpKeyDetail 为详细更新标志的查询参数名。
	HttpKeyDetail = "dt"
	// HttpKeyWeight is the query key for instance load weight.
	// HttpKeyWeight 为实例压力系数的查询参数名。
	HttpKeyWeight = "w"
)

const (
	// CodeParamError indicates a generic parameter error.
	// CodeParamError 表示参数错误。
	CodeParamError = 1000 + iota
	// CodeParamLack indicates a missing required parameter.
	// CodeParamLack 表示缺少必要参数。
	CodeParamLack
	// CodeParamInvalid indicates an invalid parameter value.
	// CodeParamInvalid 表示参数无效。
	CodeParamInvalid
	// CodeParamDecrypt indicates parameter decryption failure.
	// CodeParamDecrypt 表示参数解密失败。
	CodeParamDecrypt
	// CodeParamBase64 indicates Base64 decode failure on a parameter.
	// CodeParamBase64 表示参数 Base64 解析错误。
	CodeParamBase64
	// CodeParamJson indicates JSON parse failure on a parameter.
	// CodeParamJson 表示参数 JSON 解析错误。
	CodeParamJson

	// CodeVerifyLinkSignFail indicates link registration signature verification failed.
	// CodeVerifyLinkSignFail 表示注册时验证签名失败。
	CodeVerifyLinkSignFail
	// CodeLinkEntityFail indicates link registration failed.
	// CodeLinkEntityFail 表示注册失败。
	CodeLinkEntityFail
	// CodeVerifyUnlinkSignFail indicates unlink signature verification failed.
	// CodeVerifyUnlinkSignFail 表示取消注册时验证签名失败。
	CodeVerifyUnlinkSignFail
	// CodeUnlinkEntityFail indicates unlink registration failed.
	// CodeUnlinkEntityFail 表示取消注册失败。
	CodeUnlinkEntityFail

	// CodePrivateKeyLack indicates the home server private key is missing.
	// CodePrivateKeyLack 表示缺少 Home 服务端私钥。
	CodePrivateKeyLack
	// CodeEntityQueryFail indicates smart route query found no suitable entity.
	// CodeEntityQueryFail 表示智能路由查询未找到合适实例。
	CodeEntityQueryFail
	// CodeEntityQueryFailKey indicates route query failed due to key handling.
	// CodeEntityQueryFailKey 表示路由查询因密钥处理失败。
	CodeEntityQueryFailKey
)

// Rabbit-Client HTTP keys ---------- ---------- ---------- ---------- ---------- ----------

const (
	// HttpKeyQuery is the query key for route lookup payload.
	// HttpKeyQuery 为路由查询载荷的查询参数名。
	HttpKeyQuery = "q"
)
