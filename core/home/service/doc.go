// Package service provides HTTP handlers for Rabbit-Home internal and external endpoints.
// Package service 提供 Rabbit-Home 内外网 HTTP 端点的请求处理器。
//
// Handlers cover link and unlink (internal), state update (internal), and route query
// (external), including parameter validation, IP/method checks, signature verification,
// and Base64 JSON responses.
// 处理器涵盖内部注册/注销、内部状态更新与外网路由查询，包含参数校验、IP/方法检查、
// 签名校验以及 Base64 JSON 响应。
//
// Create on 2023/6/4
// @author xuzhuoxi
package service
