# Rabbit-Home 架构说明

本文档描述 [Rabbit-Home](https://github.com/xuzhuoxi/Rabbit-Home) 的模块划分、启动流程、运行时结构与 HTTP 接口生命周期，内容均基于当前仓库源码。

## 1. 项目目的

Rabbit-Home 是一个**服务实例注册中心**，面向分布式后端集群，提供：

| 能力 | 说明 |
|------|------|
| 实例注册 / 注销 | Rabbit-Server 通过 `/link`、`/unlink` 向 Home 注册或下线 |
| 状态更新 / 心跳 | 通过 `/update` 上报负载权重与详细运行指标，超时实例自动剔除 |
| 智能路由 | 外网客户端通过 `/route` 按 `platformId` + `typeName` 查询最优实例 |
| 安全控制 | 内外网分离的 IP 白黑名单、RSA 签名校验、AES 会话密钥 |

模块路径：`github.com/xuzhuoxi/Rabbit-Home`，Go 1.24+。

---

## 2. 目录与包职责

```mermaid
flowchart TB
  subgraph src["src/ — 可执行入口"]
    main["main.go"]
    module["module/ — 启动模块"]
  end

  subgraph core["core/ — 核心业务库"]
    home["home/ — HTTP 服务与注册表"]
    service["home/service/ — 四个 HTTP Handler"]
    client["client/ — HTTP 客户端封装"]
    cmd["cmd/ — 交互式命令行"]
    conf["conf/ — YAML 配置与校验器"]
    utils["utils/ — 请求解析工具"]
    info["info.go / home.go — 数据结构与常量"]
  end

  subgraph res["res/ — 运行时资源"]
    config["config.yaml"]
    keys["keys/ — 公钥、私钥"]
  end

  main --> module
  module --> home
  home --> service
  service --> conf
  client --> home
  cmd --> home
  home --> config
  home --> keys
```

| 路径 | 职责 |
|------|------|
| `src/main.go` | 组装 `serialx.IStartupManager`，依次启动模块，再进入命令行 |
| `src/module/` | `ModuleLogo`（占位）、`ModuleServer`（注册 Handler）、`ModuleRunner`（启动 HTTP） |
| `core/home/` | 全局 Server、实例列表 `EntityList`、密钥管理、配置加载 |
| `core/home/service/` | `/link`、`/unlink`、`/update`、`/route` 处理器实现 |
| `core/client/` | 对外 HTTP 调用：`LinkWithPost`、`UpdateWithPost`、`QueryRouteWithPost` 等 |
| `core/cmd/` | 阻塞式 CLI：`list`、`info`、`kick` |
| `core/conf/` | `HomeConfig` 及 `internal` / `external` 访问控制 |
| `core/conf/verifier/` | IP 校验、内外部密钥验签 |
| `core/info.go` | `LinkInfo`、`UpdateInfo`、`QueryRouteInfo` 等数据结构 |
| `res/` | 配置文件与密钥；**相对路径均相对于进程工作目录** |

---

## 3. 启动顺序

```mermaid
sequenceDiagram
  participant Main as main()
  participant SM as StartupManager
  participant Logo as ModuleLogo
  participant Server as ModuleServer
  participant Runner as ModuleRunner
  participant HTTP as StartHomeServer()
  participant CMD as StartCmdListener()

  Main->>SM: StartManager()
  SM->>Logo: StartModule()
  SM->>Server: StartModule()
  Note over Server: SetDefaultFuncSortEntity<br/>RegisterMapHandler × 4
  SM->>Runner: StartModule()
  Runner->>HTTP: go StartHomeServer()
  Note over HTTP: initConfig() → flag.Parse<br/>load YAML / default addr<br/>StartByAddr() 阻塞
  Main->>CMD: StartCmdListener() 阻塞
```

具体步骤：

1. **`main.init`**：创建 `StartupManager`，追加三个模块（Logo → Server → Runner）。
2. **`ModuleServer.StartModule`**：
   - 调用 `home.SetDefaultFuncSortEntity(home.WeightLess)`（意图切换为权重排序）；
   - 注册四个 Handler 工厂到 `mapHandlerList`。
3. **`ModuleRunner.StartModule`**：在 goroutine 中调用 `home.StartHomeServer()`。
4. **`StartHomeServer`**：
   - 创建 `RabbitHomeServer`，`Init()` 绑定 Handler；
   - `initConfig()` 解析 `-conf` / `-addr` 命令行参数；
   - `updateLogger()` 应用 YAML 日志配置；
   - `StartByAddr()` 阻塞监听 HTTP。
5. **`main` 返回前**：`cmd.StartCmdListener()` 阻塞 stdin，防止进程退出。

> **配置与工作目录**：`-conf config.yaml` 若路径非绝对，则相对 `osxu.GetRunningDir()`（进程工作目录）解析。密钥路径（如 `keys/public`）同样相对工作目录，**推荐在 `res/` 目录下启动**。

---

## 4. 运行时架构

```mermaid
flowchart LR
  subgraph Internal["内部面（Rabbit-Server）"]
    RS1[Rabbit-Server A]
    RS2[Rabbit-Server B]
  end

  subgraph HomeProcess["Rabbit-Home 进程"]
    HTTP[httpx.HttpServer]
    EL[EntityList 注册表]
    Keys[RabbitHomeKeys]
    IV[InternalVerifier]
    EV[ExternalVerifier]
  end

  subgraph External["外网面（客户端）"]
    Client[Game Client]
  end

  RS1 -->|/link /update /unlink| HTTP
  RS2 -->|/link /update /unlink| HTTP
  Client -->|/route| HTTP

  HTTP --> IV
  HTTP --> EV
  HTTP --> EL
  HTTP --> Keys
  EL -->|QuerySmartEntity| Client
```

### 4.1 注册表（EntityList）

- 内存结构：`[]*RegisteredEntity`，读写锁保护。
- 每个 `RegisteredEntity` 包含：
  - `LinkInfo`：Id、PlatformId、TypeName、OpenAddr 等；
  - `State`（`UpdateInfo`）：负载权重 `Weight`；
  - `Detail`（`UpdateDetailInfo`）：连接数、响应时间等；
  - 内部 / 对外 AES 会话密钥（`internalSK`、`openSK`）。
- **心跳超时**：`RegisteredEntity.IsTimeout()` 对比 `InternalVerifier.Timeout()`（YAML `internal.timeout`，默认 5 分钟）；`QuerySmartEntity` 时会 `clearTimeoutEntities()` 剔除过期实例。

### 4.2 智能路由排序

`EntityList.QuerySmartEntity(platformId, typeName)` 流程：

1. 过滤同平台、同类型的实例；
2. 剔除超时实例；
3. 按 `funcSort` 排序，取第一个；
4. 命中计数 `hit++`。

默认比较函数为 `LinkLess`（连接数少者优先，其次 hit 少）。`ModuleServer` 启动时调用 `SetDefaultFuncSortEntity(WeightLess)`，但 `EntityList` 在创建时已绑定当时的 `DefaultFuncSortEntity`（`LinkLess`）。

### 4.3 全局锁

`home.GlobalLock` 保护 `/link`、`/unlink` 及 `/update` 的临界区，避免并发注册 / 注销与状态更新冲突。

### 4.4 密钥体系

| 场景 | 密钥 | 说明 |
|------|------|------|
| 内部注册验签 | `keys/public/` 下 Rabbit-Server 公钥 | `VerifyLinkSign` / `VerifyUnlinkSign` |
| 内部通信加密 | 注册成功后派生的 32 字节 AES | 存于 `RegisteredEntity.internalSK`，用于 `/update` 载荷解密 |
| 外网路由查询 | Home 私钥 `keys/private/` | 客户端用公钥加密 `QueryRouteInfo`，Home 私钥解密 |
| 客户端会话 | `OpenSK` | 注册时若 `OpenKeyOn=true` 则生成，路由响应中返回（可经客户端临时 AES 再加密） |

---

## 5. 网络架构与 HTTP 接口

### 5.1 接口一览

| 路径 | 访问方 | Verifier | 功能 |
|------|--------|----------|------|
| `POST/GET /link` | 内部 Rabbit-Server | `InternalVerifier` | 注册 / 重连实例 |
| `POST/GET /unlink` | 内部 Rabbit-Server | `InternalVerifier` | 注销实例 |
| `POST/GET /update` | 内部 Rabbit-Server | `InternalVerifier` | 更新权重或详细状态 |
| `POST/GET /route` | 外网客户端 | `ExternalVerifier` | 智能路由查询 |

HTTP 方法由 YAML 中 `internal.post` / `external.post` 控制：`true` 仅 POST，`false` 仅 GET。

### 5.2 请求生命周期：注册（/link）

```mermaid
sequenceDiagram
  participant RS as Rabbit-Server
  participant H as serverLinkHandler
  participant V as InternalVerifier
  participant K as RabbitHomeKeys
  participant EL as EntityList

  RS->>H: HTTP /link (d=Base64(JSON LinkInfo), w=weight)
  H->>V: VerifyPost + VerifyInternalIP
  H->>H: 解析 LinkInfo
  H->>K: VerifyLinkSign (若 key-verify.enable)
  K-->>H: internal AES key
  H->>EL: AddOrReplaceEntity
  H->>H: 可选生成 OpenSK
  H-->>RS: Base64(JSON LinkBackInfo)，可选 RSA 加密
```

### 5.3 请求生命周期：状态更新（/update）

```mermaid
sequenceDiagram
  participant RS as Rabbit-Server
  participant H as serverUpdateHandler
  participant EL as EntityList

  RS->>H: id + d (+ dt 表示详细更新)
  H->>H: 内部 IP / 方法校验
  H->>EL: GetEntityById
  H->>H: AES 解密 d（若有 internalSK）
  alt 简单更新
    H->>EL: UpdateState(UpdateInfo)
  else 详细更新 dt=true
    H->>EL: UpdateDetailState(UpdateDetailInfo)
  end
  H-->>RS: HTTP 200 空 body
```

### 5.4 请求生命周期：路由查询（/route）

```mermaid
sequenceDiagram
  participant C as Client
  participant H as clientRouteHandler
  participant K as Home Private Key
  participant EL as EntityList

  C->>H: q=Base64(RSA加密的 QueryRouteInfo)
  H->>H: ExternalVerifier IP/方法校验
  H->>K: RSA 解密 q
  H->>EL: QuerySmartEntity(platformId, typeName)
  EL-->>H: 最优 RegisteredEntity
  H-->>C: Base64(JSON QueryRouteBackInfo + OpenBase64SK)
```

### 5.5 响应格式

- 成功：`HTTP 200`，body 为 Base64 编码的 JSON（注册响应可经 RSA 加密）。
- 失败：`HTTP 4xx`，body 为 Base64 编码的 `HomeResponseInfo`（含 `code` 扩展错误码，见 `core/home.go`）。

---

## 6. 依赖关系

```mermaid
flowchart TD
  RH[Rabbit-Home]
  IG["infra-go v1.3.0"]
  JI["json-iterator/go"]
  YAML["gopkg.in/yaml.v2"]

  RH --> IG
  RH --> JI
  RH --> YAML

  subgraph infra["infra-go 子能力"]
    httpx["netx/httpx - HTTP Server/Client"]
    logx["logx - 日志"]
    cryptox["cryptox - RSA/AES"]
    serialx["serialx - 启动管理"]
    cmdx["cmdx - 命令行"]
    filex["filex / osxu - 路径"]
    timex["timex - 超时解析"]
  end

  IG --> httpx
  IG --> logx
  IG --> cryptox
  IG --> serialx
  IG --> cmdx
```

| 依赖 | 用途 |
|------|------|
| `github.com/xuzhuoxi/infra-go` | HTTP 服务/客户端、日志、加密、启动模块、CLI |
| `github.com/json-iterator/go` | Handler 与 client 的 JSON 序列化 |
| `gopkg.in/yaml.v2` | 解析 `config.yaml` |

---

## 7. 部署拓扑

```mermaid
flowchart TB
  subgraph Deploy["典型部署"]
    LB[负载均衡 / 反向代理<br/>X-Forwarded-For / X-Real-IP]
    Home[Rabbit-Home 单进程<br/>:9000 HTTP + stdin CLI]
    RS1[Rabbit-Server 集群]
    Clients[外网游戏客户端]
  end

  RS1 -->|内网 /link /update /unlink| LB
  Clients -->|外网 /route| LB
  LB --> Home
```

部署要点：

1. **单进程模型**：一个 Rabbit-Home 进程 = 一个 HTTP 监听 + 一个内存注册表；多 Home 实例之间**不共享状态**，需上层负载均衡分流。
2. **推荐启动方式**：

   ```bash
   cd res
   go run ../src/main.go -conf config.yaml
   ```

3. **生产环境**：务必通过 `-conf` 加载完整 YAML；未指定时默认监听 `:80` 且配置最小化。
4. **IP 识别**：Handler 优先读取 `X-Forwarded-For`、`X-Real-IP`，否则使用 `RemoteAddr`；前置代理需正确传递客户端 IP。
5. **密钥文件**：`res/keys/` 下放置公钥目录与 Home 私钥；示例见 `res/keys_example/`。
6. **运维 CLI**：进程启动后可在终端输入 `list`、`info <id>`、`kick <id>` 管理注册表。

---

## 8. 作为库引用

其他 Go 项目可通过 `core/client` 调用 Home 服务，或通过 `core/home` 嵌入注册中心逻辑。对外 API 常量与错误码定义于 `core/home.go` 与 `core/info.go`。

---

## 9. 相关文档

- [README.md](./README.md) — 安装、配置、API 参数说明
- [res/keys_example/README.md](./res/keys_example/README.md) — 密钥配置说明
