// Package home implements the Rabbit-Home registry server runtime.
// Package home 实现 Rabbit-Home 注册中心服务端运行时。
//
// It manages registered Rabbit-Server entities, HTTP route patterns, global configuration,
// RSA/AES key material, smart routing by platform and type, and server lifecycle
// (start/stop). HTTP handlers are registered from the service subpackage.
// 负责管理已注册的 Rabbit-Server 实例、HTTP 路由模式、全局配置、RSA/AES 密钥、
// 按平台与类型的智能路由以及服务启停；HTTP 处理器由 service 子包注册。
//
// Create on 2023/6/3
// @author xuzhuoxi
package home
