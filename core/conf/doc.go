// Package conf defines YAML-backed configuration for the Rabbit-Home HTTP service.
// Package conf 定义 Rabbit-Home HTTP 服务基于 YAML 的配置结构。
//
// HomeConfig aggregates HTTP listen settings, internal Rabbit-Server access control,
// external client access control, and logging. Verifier types delegate IP and key rules
// to the verifier subpackage.
// HomeConfig 聚合 HTTP 监听、内部 Rabbit-Server 访问控制、外网客户端访问控制及日志配置；
// 校验相关类型将 IP 与密钥规则委托给 verifier 子包处理。
//
// Create on 2023/6/4
// @author xuzhuoxi
package conf
