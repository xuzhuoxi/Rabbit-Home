package home

import (
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/xuzhuoxi/Rabbit-Home/core"
	"github.com/xuzhuoxi/infra-go/netx/httpx"
)

// IRabbitHomeServer is the Rabbit-Home registry and HTTP server API.
// IRabbitHomeServer 为 Rabbit-Home 注册中心与 HTTP 服务器接口。
type IRabbitHomeServer interface {
	// Init wires default HTTP handlers from RegisterMapHandler.
	// Init 初始化并绑定已注册的 Pattern 处理器。
	Init()
	// MapHandle registers an http.Handler for a URL pattern.
	// MapHandle 绑定 Pattern 与 http.Handler。
	MapHandle(pattern string, handler http.Handler)
	// MapFunc registers a handler function for a URL pattern.
	// MapFunc 绑定 Pattern 与处理函数。
	MapFunc(pattern string, f func(w http.ResponseWriter, r *http.Request))
	// Start listens on DefaultAddr.
	// Start 在默认地址上启动服务。
	Start() error
	// StartByPort listens on :port.
	// StartByPort 在指定端口上启动服务。
	StartByPort(port int) error
	// StartByAddr listens on addr.
	// StartByAddr 在指定地址上启动服务。
	StartByAddr(addr string) error
	// Stop shuts down the HTTP server.
	// Stop 停止 HTTP 服务。
	Stop() error

	IEntityGetter
	IEntitySetter
	IEntityStateUpdate
	IEntityQuery
	// GetHomeKeys returns the RSA/AES key manager.
	// GetHomeKeys 获取密钥管理器。
	GetHomeKeys() *RabbitHomeKeys
}

// NewRabbitHomeServer creates a new Rabbit-Home server with an empty entity list.
// NewRabbitHomeServer 创建一个带空实例列表的 Rabbit-Home 服务器实例。
func NewRabbitHomeServer() IRabbitHomeServer {
	return &RabbitHomeServer{EntityList: NewEntityList(), Keys: NewRabbitHomeKeys()}
}

// RabbitHomeServer is the default IRabbitHomeServer implementation.
// RabbitHomeServer 为 IRabbitHomeServer 的默认实现。
type RabbitHomeServer struct {
	EntityList IEntityList       // 已经注册的实体列表
	Keys       *RabbitHomeKeys   // 密钥管理器
	HttpServer *httpx.HttpServer // Http服务器
	lock       sync.RWMutex
}

// String returns a debug summary of server run state.
// String 返回服务运行状态的调试摘要。
func (o *RabbitHomeServer) String() string {
	return fmt.Sprintf("{Running=%v, ListenAddr=%s, Size=%d}",
		o.HttpServer.Running(), o.HttpServer.Server.Addr, o.EntityList.Size())
}

// GetHomeKeys returns the key manager attached to this server.
// GetHomeKeys 返回本服务器附带的密钥管理器。
func (o *RabbitHomeServer) GetHomeKeys() *RabbitHomeKeys {
	return o.Keys
}

// Init wires HTTP handlers and prepares the underlying HttpServer.
// Init 初始化 HTTP 服务并注册处理器。
func (o *RabbitHomeServer) Init() {
	o.lock.Lock()
	defer o.lock.Unlock()
	if nil != o.HttpServer {
		return
	}
	o.HttpServer = httpx.NewHttpServer().(*httpx.HttpServer)
	for _, handler := range mapHandlerList {
		o.HttpServer.MapHandle(handler.Pattern, handler.Handler())
	}
}

// MapHandle registers an http.Handler under the server lock.
// MapHandle 在服务器锁保护下注册 http.Handler。
func (o *RabbitHomeServer) MapHandle(pattern string, handler http.Handler) {
	o.lock.RLock()
	defer o.lock.RUnlock()
	o.HttpServer.MapHandle(pattern, handler)
}

// MapFunc registers a handler function under the server lock.
// MapFunc 在服务器锁保护下注册处理函数。
func (o *RabbitHomeServer) MapFunc(pattern string, f func(w http.ResponseWriter, r *http.Request)) {
	o.lock.RLock()
	defer o.lock.RUnlock()
	o.HttpServer.MapFunc(pattern, f)
}

// Start listens on DefaultAddr.
// Start 在默认地址上启动服务。
func (o *RabbitHomeServer) Start() error {
	o.lock.RLock()
	defer o.lock.RUnlock()
	return o.start(DefaultAddr)
}

// StartByPort listens on :port.
// StartByPort 在指定端口上启动服务。
func (o *RabbitHomeServer) StartByPort(port int) error {
	o.lock.RLock()
	defer o.lock.RUnlock()
	return o.start(fmt.Sprintf(":%d", port))
}

// StartByAddr listens on addr.
// StartByAddr 在指定地址上启动服务。
func (o *RabbitHomeServer) StartByAddr(addr string) error {
	o.lock.RLock()
	defer o.lock.RUnlock()
	return o.start(addr)
}

// Stop shuts down the HTTP server.
// Stop 停止 HTTP 服务。
func (o *RabbitHomeServer) Stop() error {
	o.lock.Lock()
	defer o.lock.Unlock()
	return o.stop()
}

// -------------------------

func (o *RabbitHomeServer) GetEntityById(id string) (entity RegisteredEntity, ok bool) {
	return o.EntityList.GetEntityById(id)
}

func (o *RabbitHomeServer) GetEntities(funcEach FuncEach) (entities []RegisteredEntity) {
	return o.EntityList.GetEntities(funcEach)
}

func (o *RabbitHomeServer) GetEntityByName(name string) (entity []RegisteredEntity) {
	return o.EntityList.GetEntityByName(name)
}

func (o *RabbitHomeServer) GetEntitiesByPlatform(platformId string) (entities []RegisteredEntity) {
	return o.GetEntitiesByPlatform(platformId)
}

func (o *RabbitHomeServer) AddEntity(entity *RegisteredEntity) error {
	return o.EntityList.AddEntity(entity)
}

func (o *RabbitHomeServer) ReplaceEntity(entity *RegisteredEntity) error {
	return o.EntityList.ReplaceEntity(entity)
}

func (o *RabbitHomeServer) AddOrReplaceEntity(entity *RegisteredEntity) (add bool, err error) {
	return o.EntityList.AddOrReplaceEntity(entity)
}

func (o *RabbitHomeServer) RemoveEntity(id string) (entity *RegisteredEntity, ok bool) {
	return o.EntityList.RemoveEntity(id)
}

func (o *RabbitHomeServer) UpdateState(state core.UpdateInfo) bool {
	return o.EntityList.UpdateState(state)
}

func (o *RabbitHomeServer) UpdateDetailState(detail core.UpdateDetailInfo) bool {
	return o.EntityList.UpdateDetailState(detail)
}

func (o *RabbitHomeServer) SetSortFunc(f FuncSortEntity) {
	o.EntityList.SetSortFunc(f)
}

func (o *RabbitHomeServer) QuerySmartEntity(platformId string, typeName string) (entity RegisteredEntity, ok bool) {
	return o.EntityList.QuerySmartEntity(platformId, typeName)
}

// -------------------------

func (o *RabbitHomeServer) start(addr string) error {
	if nil == o.HttpServer {
		return errors.New("HttpServer is not exist! ")
	}
	if o.HttpServer.Running() {
		return errors.New("HttpServer is running! ")
	}
	o.loadKeys()
	return o.HttpServer.StartServer(addr)
}
func (o *RabbitHomeServer) loadKeys() {
	if nil != o.Keys {
		internalVerifier := GlobalHomeConfig.InternalVerifier.KeyVerifier
		if internalVerifier.Enable {
			o.Keys.LoadInternalDefaultPublicKeys()
		}
		externalVerifier := GlobalHomeConfig.ExternalVerifier.KeyVerifier
		if externalVerifier.Enable {
			o.Keys.LoadSelfPrivateKey()
		}
	}
}

func (o *RabbitHomeServer) stop() error {
	if nil == o.HttpServer {
		return errors.New("HttpServer is not exist! ")
	}
	if !o.HttpServer.Running() {
		return errors.New("HttpServer is not running! ")
	}
	return o.HttpServer.StopServer()
}
