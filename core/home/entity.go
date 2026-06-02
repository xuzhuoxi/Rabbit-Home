package home

import (
	"fmt"
	"strings"
	"time"

	"github.com/xuzhuoxi/Rabbit-Home/core"
	"github.com/xuzhuoxi/infra-go/cryptox/symmetric"
)

var (
	// EntityEmpty is returned when no registered entity matches a lookup.
	// EntityEmpty 在未找到已注册实例时作为占位返回值。
	EntityEmpty = RegisteredEntity{}
)

// NewRegisteredEntity builds a registered entity from link info with fresh timestamps.
// NewRegisteredEntity 根据连接信息创建已注册实例并初始化时间戳。
func NewRegisteredEntity(entity core.LinkInfo) *RegisteredEntity {
	rs := &RegisteredEntity{LinkInfo: entity, lastUpdateNano: time.Now().UnixNano()}
	rs.State.Id = rs.Id
	return rs
}

// RegisteredEntity is a Rabbit-Server instance stored in the home registry.
// RegisteredEntity 表示注册中心中的 Rabbit-Server 实例。
type RegisteredEntity struct {
	core.LinkInfo                       // 由 Rabbit-Server 发送来的信息
	State         core.UpdateInfo       // 实例简单状态
	Detail        core.UpdateDetailInfo // 实例详细状态

	internalSK       []byte // 内部临时对称密钥
	internalBase64SK string // 内部临时对称密钥base64字符串
	openSK           []byte // 对外临时对称密钥
	openBase64SK     string // 对外临时对称密钥base64字符串
	lastUpdateNano   int64  // 上一次更新时间戳
	hit              int    // 命中次数
}

// String returns a short debug summary of the entity.
// String 返回实例的简短调试摘要。
func (o *RegisteredEntity) String() string {
	return fmt.Sprintf("{Id=%s, PlatformId=%s, Type=%s, Weight=%f, Link=%d}", o.Id, o.PlatformId, o.TypeName, o.State.Weight, o.Detail.Links)
}

// DetailString returns link, state, and detail debug text.
// DetailString 返回连接信息、状态与详情的调试字符串。
func (o *RegisteredEntity) DetailString() string {
	return fmt.Sprintf("{Base=%s, State=%s, Detail=%s}", o.LinkInfo.String(), o.State.String(), o.Detail.String())
}

// IsTimeout reports whether the entity exceeded the configured heartbeat window.
// IsTimeout 报告实例是否已超过配置的心跳超时时长。
func (o *RegisteredEntity) IsTimeout() bool {
	if core.LinkedTimeout <= 0 {
		return false
	}
	return (time.Now().UnixNano() - o.lastUpdateNano) >= GlobalHomeConfig.InternalVerifier.Timeout()
}

func (o *RegisteredEntity) SaveInternalSK(sk []byte) {
	o.internalSK = sk
	if len(sk) == 0 {
		o.internalBase64SK = ""
	} else {
		o.internalBase64SK = core.Base64Encoding.EncodeToString(sk)
	}
}

func (o *RegisteredEntity) SaveOpenSK(sk []byte) {
	o.openSK = sk
	if len(sk) == 0 {
		o.openBase64SK = ""
	} else {
		o.openBase64SK = core.Base64Encoding.EncodeToString(sk)
	}
}

// GetInternalBase64SK returns the internal session key as Base64.
// GetInternalBase64SK 返回内部会话密钥的 Base64 表示。
func (o *RegisteredEntity) GetInternalBase64SK() string {
	return o.internalBase64SK
}

// GetOpenBase64SK returns the open session key as Base64.
// GetOpenBase64SK 返回对外会话密钥的 Base64 表示。
func (o *RegisteredEntity) GetOpenBase64SK() string {
	return o.openBase64SK
}

// GetOpenSK returns a copy of the open session key bytes.
// GetOpenSK 返回对外会话密钥字节的副本。
func (o *RegisteredEntity) GetOpenSK() []byte {
	if nil == o.openSK {
		return nil
	}
	if len(o.openSK) == 0 {
		return []byte{}
	}
	rs := make([]byte, len(o.openSK))
	copy(rs, o.openSK)
	return rs
}

// GetInternalAesCipher returns an AES cipher for the internal session key when present.
// GetInternalAesCipher 在存在内部会话密钥时返回 AES 加解密器。
func (o *RegisteredEntity) GetInternalAesCipher() (cipher symmetric.IAESCipher, ok bool) {
	if len(o.internalSK) == 0 {
		return nil, false
	}
	return symmetric.NewAESCipher(o.internalSK), true
}

// UpdateState applies a simple weight update for matching id.
// UpdateState 对匹配 Id 的实例应用简单状态（权重）更新。
func (o *RegisteredEntity) UpdateState(state core.UpdateInfo) {
	if o.Id != state.Id {
		return
	}
	o.State.Weight = state.Weight
	o.lastUpdateNano = time.Now().UnixNano()
}

// UpdateDetailState merges selective detail fields listed in EnableKeys.
// UpdateDetailState 按 EnableKeys 列表合并指定的详细状态字段。
func (o *RegisteredEntity) UpdateDetailState(detail core.UpdateDetailInfo) {
	if o.Id != detail.Id || len(detail.EnableKeys) == 0 {
		return
	}
	keys := strings.Split(detail.EnableKeys, ",")
	for idx := range keys {
		switch keys[idx] {
		case "start":
			o.Detail.StartTimestamp = detail.StartTimestamp
		case "max_links":
			o.Detail.MaxLinks = detail.MaxLinks
		case "total_reg":
			o.Detail.TotalReqCount = detail.TotalReqCount
		case "total_resp":
			o.Detail.TotalRespTime = detail.TotalRespTime
		case "max_resp":
			o.Detail.MaxRespTime = detail.MaxRespTime
		case "links":
			o.Detail.Links = detail.Links

		case "sta_start":
			o.Detail.StatsTimestamp = detail.StatsTimestamp
		case "sta_req":
			o.Detail.StatsReqCount = detail.StatsReqCount
		case "sta_resp":
			o.Detail.StatsRespUnixNano = detail.StatsRespUnixNano
		case "sta_interval":
			o.Detail.StatsInterval = detail.StatsInterval
		}
	}
	o.lastUpdateNano = time.Now().UnixNano()
}

// AddHit increments the smart-route hit counter.
// AddHit 增加智能路由命中次数。
func (o *RegisteredEntity) AddHit() {
	o.hit += 1
}
