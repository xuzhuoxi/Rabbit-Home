// Package utils provides parsing, serialization, and cryptographic helpers for Rabbit-Home.
// Package utils 提供 Rabbit-Home 使用的解析、序列化与密码学辅助函数。
//
// It loads RSA public/private keys by type, derives session keys, and encodes or decodes
// HomeResponseInfo and other payloads with optional symmetric encryption.
// 支持按类型加载 RSA 公钥/私钥、派生会话密钥，并对 HomeResponseInfo 等载荷进行可选对称加密的编解码。
//
// Create on 2025/4/13
// @author xuzhuoxi
package utils
