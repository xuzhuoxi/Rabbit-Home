package core

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/xuzhuoxi/infra-go/cryptox/symmetric"
)

var (
	LinkedTimeout = int64(5 * time.Minute) // default instance heartbeat timeout
)

// ISignatureInfo exposes raw sign bytes and the Base64 signature string for verification.
// ISignatureInfo 提供用于验签的原始数据与 Base64 签名字符串。
type ISignatureInfo interface {
	OriginalSignData() []byte
	SignatureData() string
}

// Link ---------- ---------- ---------- ---------- ----------

// LinkInfo holds registration data required to connect to Rabbit-Home.
// LinkInfo 保存连接到 Rabbit-Home 所需的信息。
type LinkInfo struct {
	Id          string `json:"id"`           // 实例Id(唯一)
	PlatformId  string `json:"pid"`          // 平台Id
	TypeName    string `json:"type-name"`    // 实例类型名称(不唯一)
	OpenNetwork string `json:"open-network"` // 开放连接通信协议
	OpenAddr    string `json:"open-addr"`    // 开放连接地址
	OpenKeyOn   bool   `json:"open-key-on"`  // 针对客户端是否启用密钥验证
	Signature   string `json:"signature"`    // 签名
}

// String returns a debug representation of LinkInfo.
// String 返回 LinkInfo 的调试字符串。
func (o *LinkInfo) String() string {
	return fmt.Sprintf("{Id=%s,PId=%s,Name=%s,Network=%s,Addr=%s,Signature=%s}",
		o.Id, o.PlatformId, o.TypeName, o.OpenNetwork, o.OpenAddr, o.Signature)
}

// IsInvalid reports whether required link fields are empty.
// IsInvalid 报告必填连接字段是否为空（未通过基本校验）。
func (o *LinkInfo) IsInvalid() bool {
	return len(o.Id) == 0 || len(o.TypeName) == 0
}

// OriginalSignData returns the canonical bytes used to verify LinkInfo.Signature.
// OriginalSignData 返回用于校验 LinkInfo.Signature 的规范原始数据。
func (o *LinkInfo) OriginalSignData() []byte {
	original := []byte(Base64Encoding.EncodeToString([]byte(
		fmt.Sprintf("I=%s,P=%s,N=%s,ON=%s,OA=%s", o.Id, o.PlatformId, o.TypeName, o.OpenNetwork, o.OpenAddr))))
	return original
}

// SignatureData returns the signature field on LinkInfo.
// SignatureData 返回 LinkInfo 上的签名字段。
func (o *LinkInfo) SignatureData() string {
	return o.Signature
}

// LinkBackInfo is the encrypted link result returned from Rabbit-Home.
// LinkBackInfo 为 Rabbit-Home 返回的注册结果信息，响应体可经 RSA 加密。
type LinkBackInfo struct {
	Id         string `json:"id"`          // 实例Id(唯一), 明文
	InternalSK []byte `json:"internal-sk"` // 临时RSA密钥, 用于内部加密
	OpenSK     []byte `json:"open-sk"`     // 临时RSA密钥, 用于外部加密
	Extend     string `json:"extend"`      // 扩展信息, 明文
}

// Unlink ---------- ---------- ---------- ---------- ----------

// UnlinkInfo carries data to notify Rabbit-Home to disconnect an instance.
// UnlinkInfo 保存通知 Rabbit-Home 断开实例连接所需的信息。
type UnlinkInfo struct {
	Id        string `json:"id"`        // 实例Id(唯一),明文
	Signature string `json:"signature"` // 签名
}

// OriginalSignData returns the canonical bytes used to verify UnlinkInfo.Signature.
// OriginalSignData 返回用于校验 UnlinkInfo.Signature 的规范原始数据。
func (o *UnlinkInfo) OriginalSignData() []byte {
	return []byte(Base64Encoding.EncodeToString([]byte(o.Id)))
}

// SignatureData returns the signature field on UnlinkInfo.
// SignatureData 返回 UnlinkInfo 上的签名字段。
func (o *UnlinkInfo) SignatureData() string {
	return o.Signature
}

// UnlinkBackInfo is the unlink result returned from Rabbit-Home.
// UnlinkBackInfo 为 Rabbit-Home 返回的取消注册结果信息。
type UnlinkBackInfo struct {
	Id     string `json:"id"`     // 实例Id(唯一)，明文
	Extend string `json:"extend"` // 扩展信息，明文
}

// Update ---------- ---------- ---------- ---------- ----------

// UpdateInfo carries simple instance state such as load weight.
// UpdateInfo 表示实例的简单状态（如压力系数）。
type UpdateInfo struct {
	Id     string  `json:"id"`     // 实例Id
	Weight float64 `json:"weight"` // 压力系数
}

// String returns a debug representation of UpdateInfo.
// String 返回 UpdateInfo 的调试字符串。
func (o *UpdateInfo) String() string {
	return fmt.Sprintf("{Id=%s,Weight=%v}", o.Id, o.Weight)
}

// IsNotValid reports whether UpdateInfo lacks a valid id.
// IsNotValid 报告 UpdateInfo 是否缺少有效实例 Id。
func (o *UpdateInfo) IsNotValid() bool {
	return len(o.Id) == 0
}

// UpdateDetailInfo carries detailed runtime statistics for an instance.
// UpdateDetailInfo 表示实例的详细运行统计信息。
type UpdateDetailInfo struct {
	Id             string `json:"id"`           // 实例Id
	StartTimestamp int64  `json:"start"`        // 启动时间戳(纳秒)
	StatsInterval  int64  `json:"sta-interval"` // 统计间隔

	Links         uint64 `json:"links"`      // 连接数
	MaxLinks      uint64 `json:"max-links"`  // 最大连接数
	TotalReqCount int64  `json:"total-reg"`  // 总请求数
	TotalRespTime int64  `json:"total-resp"` // 总响应时间
	MaxRespTime   int64  `json:"max-resp"`   // 最大响应时间(纳秒)

	StatsTimestamp    int64 `json:"sta-start"` // 统计开始时间戳(纳秒)
	StatsReqCount     int64 `json:"sta-req"`   // 统计请求数
	StatsRespUnixNano int64 `json:"sta-resp"`  // 统计响应时间(纳称)

	EnableKeys string `json:"enable-keys"` // 属性启用标记, 用","分隔
}

// String returns a debug representation of UpdateDetailInfo.
// String 返回 UpdateDetailInfo 的调试字符串。
func (o *UpdateDetailInfo) String() string {
	return fmt.Sprintf("{Id=%s, MaxLink=%v, Link=%v, TotalReqCount=%v, TotalReqTime=%v, MaxRespTime=%v}",
		o.Id, o.MaxLinks, o.Links, o.TotalReqCount, o.TotalRespTime, o.MaxRespTime)
}

// IsNotValid reports whether UpdateDetailInfo lacks a valid id.
// IsNotValid 报告 UpdateDetailInfo 是否缺少有效实例 Id。
func (o *UpdateDetailInfo) IsNotValid() bool {
	return len(o.Id) == 0
}

// Route ---------- ---------- ---------- ---------- ----------

// QueryRouteInfo describes a client route lookup request.
// QueryRouteInfo 描述客户端查询合适 Rabbit-Server 实例的请求。
type QueryRouteInfo struct {
	PlatformId string `json:"pid"`       // 服务平台Id
	TypeName   string `json:"type-name"` // 实例类型名称
	TempAesKey []byte `json:"temp-key"`  // 临时AES密钥，用于Rabbit-Home返回数据时加密, 如果不提供，返回的密钥数据将以Base64字符串返回
}

// QueryRouteBackInfo is the route lookup result returned from Rabbit-Home.
// QueryRouteBackInfo 为 Rabbit-Home 返回的路由查询结果。
type QueryRouteBackInfo struct {
	Id           string `json:"id"`           // 实例Id(唯一)
	PlatformId   string `json:"pid"`          // 实例服务平台Id
	TypeName     string `json:"type-name"`    // 实例类型名称(不唯一)
	OpenNetwork  string `json:"open-network"` // 开放连接通信协议
	OpenAddr     string `json:"open-addr"`    // 开放连接地址
	OpenKeyOn    bool   `json:"open-key-on"`  // 针对客户端是否启用密钥验证
	OpenBase64SK string `json:"open-sk"`      // 临时密钥的Base64字符串表示，用于对称加密数据。如果请求时有设置临时密钥，则经过加密
	OpenSK       []byte // 临时密钥，执行ComputeOpenSK后更新，用于对称加密数据
}

// ComputeOpenSK decodes OpenBase64SK and optionally decrypts it with tempAesKey.
// ComputeOpenSK 解码 OpenBase64SK，并在提供 tempAesKey 时用其解密后写入 OpenSK。
func (q *QueryRouteBackInfo) ComputeOpenSK(tempAesKey []byte) error {
	if len(q.OpenBase64SK) == 0 || !q.OpenKeyOn {
		return nil
	}
	openSK, err := Base64Encoding.DecodeString(q.OpenBase64SK)
	if nil != err {
		return err
	}
	if len(tempAesKey) == 0 {
		q.OpenSK = openSK
		return nil
	}
	if len(tempAesKey) == 32 {
		openSK, err = symmetric.NewAESCipher(tempAesKey).Decrypt(openSK)
		if nil != err {
			return err
		}
		q.OpenSK = openSK
		return nil
	}
	return errors.New("TempAesKey size error:" + strconv.Itoa(len(tempAesKey)))
}

// String returns a debug representation of QueryRouteBackInfo.
// String 返回 QueryRouteBackInfo 的调试字符串。
func (q *QueryRouteBackInfo) String() string {
	return fmt.Sprintf("{Id=%s，PId=%s, T=%s, Network=%s, Addr=%s, OpenBase64SK=%s}",
		q.Id, q.PlatformId, q.TypeName, q.OpenNetwork, q.OpenAddr, q.OpenBase64SK)
}
