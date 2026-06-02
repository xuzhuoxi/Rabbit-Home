// Package verifier provides IP and key verification configuration for Rabbit-Home.
// Package verifier 提供 Rabbit-Home 的 IP 与密钥校验配置。
//
// IpVerifier supports allow/block lists with IPv4 and IPv6 range syntax.
// InternalKeyVerifier and ExternalKeyVerifier describe RSA key paths and signing options
// for internal server registration and external route queries.
// IpVerifier 支持 IPv4/IPv6 范围语法的白名单与黑名单；InternalKeyVerifier 与
// ExternalKeyVerifier 描述内部服务注册与外网路由查询所用的 RSA 密钥路径及签名校验选项。
//
// Create on 2025/2/12
// @author xuzhuoxi
package verifier
