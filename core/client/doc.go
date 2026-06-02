// Package client implements HTTP clients and response parsers for Rabbit-Home APIs.
// Package client 实现访问 Rabbit-Home API 的 HTTP 客户端与响应解析。
//
// It supports GET and POST for link, unlink, update, and route operations, plus helpers
// to decode success and failure payloads from HTTP responses.
// 支持通过 GET/POST 完成注册、注销、状态更新与路由查询，并提供从 HTTP 响应中解析成功与失败数据的辅助函数。
//
// Create on 2023/6/16
// @author xuzhuoxi
package client
