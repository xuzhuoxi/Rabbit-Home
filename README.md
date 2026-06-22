# Rabbit-Home

[English](./README_EN.md) | [简体中文](./README.md)

## 项目简介

Rabbit-Home 是一个用于管理和监控服务器实例的服务端项目。它支持通过命令行和 HTTP 请求对服务器实例进行注册、状态更新、信息查询和安全管理，适用于分布式服务发现、健康检查和动态路由等场景。项目支持密钥验证、IP 白黑名单、灵活的日志配置，适合中大型后端服务集群的统一管理。

## 技术亮点

- **内外网分离**：内部实例与外网客户端使用不同的 IP 规则与密钥策略（`internal` / `external` YAML 段）。
- **可插拔安全**：RSA 注册验签、AES 更新加密、路由查询 RSA 加密均可通过 YAML 开关。
- **智能路由**：按连接数 / 权重 / 命中次数排序，自动剔除心跳超时实例。
- **库 + 服务**：既可 `go run` 部署，也可 `go get` 引用 `core/client` 集成。

## 技术栈

- **Go 1.24+**：主开发语言
- **YAML**：配置文件格式
- **[infra-go](https://github.com/xuzhuoxi/infra-go)**：日志、HTTP、加密、命令行等基础能力
- **json-iterator/go**：高性能 JSON 序列化
- **gopkg.in/yaml.v2**：YAML 配置解析

## 项目结构

```plaintext
core/                    // 核心业务包
├── client/              // HTTP 客户端：注册、更新、注销、路由查询及响应解析
├── cmd/                 // 交互式命令行：list、info、kick
├── conf/                // YAML 配置结构与 IP/密钥校验器
│   └── verifier/        // IP 白黑名单、密钥验签实现
├── home/                // HTTP 服务、实例注册表与路由逻辑
│   └── service/         // /link、/unlink、/update、/route 请求处理器
├── utils/               // 请求解析、密钥派生等工具
├── info.go              // LinkInfo、UpdateInfo、QueryRouteInfo 等数据结构
└── home.go              // HTTP 参数名、错误码、命令名常量
res/
├── config.yaml          // 主配置文件
├── keys/                // 运行时密钥（公钥目录、Home 私钥等）
└── keys_example/        // 各类型密钥示例与说明
src/
├── main.go              // 程序入口：启动 HTTP 服务并进入命令行
├── main_test.go         // 集成测试（注册/更新/路由等）
└── module/              // 启动模块：Logo、路由注册、服务启动
go.mod                   // Go 模块定义（Go 1.24）
LICENSE                  // MIT 授权协议
README.md / README_EN.md // 说明文档
REMARK.md                // 备忘录
```

- **core/client**：对外 HTTP 调用封装，配合 `ParseLinkBackInfo` 等函数解析响应。
- **core/home**：服务核心；HTTP 路径为 `/link`、`/unlink`、`/update`、`/route`。
- **core/cmd**：阻塞式命令行，`StartCmdListener` 在 `main` 中调用。
- **res/**：配置文件与密钥路径均相对于**进程工作目录**解析，建议从 `res/` 目录启动，或通过 `-conf` 指定配置。

## 快速开始

### 1. 获取源码与依赖

```bash
git clone https://github.com/xuzhuoxi/Rabbit-Home
cd Rabbit-Home
go mod tidy
```

作为库引用：

```bash
go get github.com/xuzhuoxi/Rabbit-Home
```

### 2. 配置

编辑 `res/config.yaml`，配置监听地址、密钥路径、IP 控制、超时与日志等。密钥目录说明见 `res/keys_example/README.md`。

### 3. 运行

未指定 `-conf` 时，服务默认监听 `:80` 且仅使用最小配置；**生产环境请显式加载配置文件**：

```bash
# 推荐：在 res 目录下运行，使 keys/ 等相对路径生效
cd res
go run ../src/main.go -conf config.yaml
```

或在项目根目录：

```bash
go run ./src/main.go -conf res/config.yaml
```

启动参数：

| 参数 | 说明 |
|------|------|
| `-conf` | YAML 配置文件路径（相对路径基于当前工作目录） |
| `-addr` | 未指定 `-conf` 时的监听地址，默认 `:80` |

服务启动后，终端进入交互式命令行，可输入 `list`、`info`、`kick` 等命令。

---


## 使用说明

### 1. 服务器注册与管理

- Rabbit-Server 通过 HTTP 向 Rabbit-Home 注册、更新、注销自身信息
- 支持密钥验证与 IP 白黑名单
- 支持命令行管理实例（列表、查询、踢除）

#### 功能图示
```mermaid
sequenceDiagram
    participant User as User-Client
    participant Home as Rabbit-Home
    participant Server as Rabbit-Server

    %% --- 注册流程 ---
    note left of Home: 持有Rabbit-Server的公钥
    note right of Server: <==注册流程开始
    Server->>Home: 1.发送 LinkInfo<br>Signature字段：使用私钥对LinkInfo的签名
    alt  验证成功，返回HTTP状态码=200
      Home->>Server: 2.返回 LinkBackInfo, 使用Server的公钥加密<br>InternalSK:后续与Home通信的密钥<br>OpenSK:后续与User通信的密钥<br>
    else 验证不成功，返回HTTP状态码!=200
      Home->>Server: 2.返回 HomeResponseInfo, 不加密<br>ExtCode:逻辑错误码<br>Info:错误信息<br>
    end
    note right of Server: <==注册流程结束
    
    %% --- 更新流程 ---
    loop 持续间隔更新
      note right of Server: 持续间隔更新
      Server->>Home: 3.发送 UpdateInfo或UpdateDetailInfo<br>使用InternalSK作为AES密钥加密UpdateInfo
      alt 更新成功，返回HTTP状态码=200
        Home->>Server: 4.返回空数据, HttpCode:200
      else 更新失败，返回HTTP状态码!=200
        Home->>Server: 4.返回 HomeResponseInfo
      end
    end
    
    %% --- 路由查询流程 ---
    note left of User: 持有Rabbit-Home的公钥
    par 用户查询适合服务器 
      User ->>Home: 5.发送 QueryRouteInfo, 使用Rabbit-Home的公钥加密<br>TempAesKey: 为临时生成的AES密钥
      alt 验证通过且查找到合适服务器结果，返回HTTP状态码=200
        Home->>User: 6.返回 QueryRouteBackInfo, 不加密<br>OpenKeyOn: 表示Server是否启用密钥验证<br>OpenBase64SK: 与Server通信用的密钥Base64字符串
      else 验证不通过或未找到合适服务器, 返回HTTP状态码!=200
        Home->>User: 6.返回 HomeResponseInfo
      end
    end
    
    %% --- 注销流程 ---
    note right of Server: <==注销流程开始
    Server->>Home: 7.发送 UnlinkInfo<br>Signature字段为对UnlinkInfo的签名
    alt 验证成功且执行注销成功，返回HTTP状态码=200
      Home->>Server: 8.返回 UnlinkBackInfo，不加密
    else 验证不成功或执行注销失败，返回HTTP状态码!=200
      Home->>Server: 8.返回 HomeResponseInfo
    end
    note right of Server: <==注销流程结束
```

### 2. 命令行操作

启动后在终端输入命令（无需前缀）：

- **列出实例**：`list [-name=TypeName] [-on=true|false] [-pid=PlatformId]`
  + `-name`：按实例类型名称（`TypeName`）过滤
  + `-on`：按在线状态过滤；`false` 表示仍在线（未超时），`true` 表示已超时离线
  + `-pid`：按平台 Id 过滤
  + 省略参数则列出全部实例
- **查询实例**：`info -id=Id`（`-id` 必填）
  + 输出连接信息、简单状态与详细统计
- **踢除实例**：`kick -id=Id`（`-id` 必填）
  + 从注册表移除指定实例（不通知 Rabbit-Server 端）

### 3. 配置说明

- `res/config.yaml` 支持 HTTP 服务、内部/外部实例、密钥、日志等多项配置
- 支持多种密钥类型（pem/rsa/ssh）、热部署、灵活日志策略

#### 3.1 HTTP 服务配置
```yaml
http:
  addr: "127.0.0.1:9000"
```
- addr: 服务器的监听地址和端口。
  + 值: 127.0.0.1:9000
  + 说明: 服务器将在本地地址 127.0.0.1 的端口 9000 上监听 HTTP 请求

### 3.2 内部Rabbit-Server实例 服务配置
```yaml
internal:
  ##### 内部Rabbit-Server实例 Http请求方式
  post: false
  ##### 内部Rabbit-Server实例 超时设置
  timeout: 5m # 支持 Go duration（如 5m、30s）；纯数字则单位为纳秒
  ##### 内部Rabbit-Server实例 Ip访问控制配置
  ip-verify:
    allows-on: false
    allows:
    blocks-on: false
    blocks:
      - "192.168.0.1"
      - "10.0.0.1-20"
      - "2001:0db8:85a3:0000:0000:8a2e:0370:7334"
      - "2001:db8:85a3::8a2e:370:7334"
      - "2001:0db8:85a3:0000:0000:8a2e:0370:0-7334"
      - "2001:0db8:85a3:0000:0000:8a2e:0370:0-7334"
  #### 内部Rabbit-Server实例 密钥校验配置
  key-verify:
    enable: true # 是否开启密钥校验
    share: '00000000000000000000000000000000' # 共享密钥
    key-type: "pem" # 密钥类型：pem,rsa,ssh
    keys-path: "keys/public" # 公钥文件目录
    hot-keys-enable: true # 是否开启密钥的热部署
    hot-keys-path: "keys/hot" # 热部署的公钥文件路径
```
- **post**
  - 值: true|false
  - 说明: 是否要求使用POST请求。
- **timeout**: 实例心跳超时。
  + 值：Go duration 字符串（如 `5m`）或纳秒整数
  + 说明：实例在超时时间内未收到更新则视为离线
- ip-verify
  + **allows-on**: 是否启用内部 IP 白名单。
    - 值: false|true
    - 说明: 为 true 时， allows 配置生效。
  + **allows**: 内部 IP 白名单列表。
    - 值: 数组，内容为ip地址或i地址范围(仅支持最后一组使用'-'表示范围)，不包含接口
    - 说明: 当 allows-on 为 false，白名单列表中的 IP 地址不会生效。
  + **blocks-on**: 是否启用内部 IP 黑名单。
    - 值: false|true
    - 说明: 为 true 时， blocks 配置生效。
  + **blocks**: 内部 IP 黑名单列表。
    - 值: 数组，内容为ip地址或i地址范围(仅支持最后一组使用'-'表示范围)，不包含接口
    - 说明: 当 blocks-on 为 false，黑名单列表中的 IP 地址不会生效
  + **注意：**
    - 优先级：黑名单 > 白名单
- key-verify:
  + **enable**: 是否开启密钥校验
    - 值: true|false
    - 说明: 是否开启密钥校验
  + **share**: 
    - 值: 字符串
    - 说明：共享密钥字符串, 用于派生临时密钥，不应该少于6个字符
  + **key-type**: 密钥类型规范
    - 值: "pem"|"rsa"|"ssh"
    - 说明：
      + pem: 公钥为x.509规范，私钥为PKCS#8规范。
      + rsa: 公钥为RSA规范，私钥为PKCS#1规范。
      + ssh: 公钥为OpenSSH规范，私钥为PKCS#1规范。
  + **keys-path** 
    - 值: 字符串
    - 说明：公钥文件目录, 相对于运行目录的相对路径
  + **hot-keys-enable**
    - 值: true/false
    - 说明：是否开启密钥的热部署支持
  + **hot-keys-path**
    - 值: 字符串
    - 说明：热部署的公钥文件目录路径, 相对于运行目录的相对路径

#### 3.3 外网客户端 服务配置
```yaml
external:
  ##### 外部客户端 Http请求方式
  post: false
  ##### 外部客户端 Ip访问控制配置
  ip-verify:
    allows-on: false
    allows: []
    blocks-on: false
    blocks:
      - "8.8.8.8"
  key-verify:
    enable: true # 是否开启密钥校验
    key-type: "pem" # 密钥类型：pem,rsa,ssh
    key-path: "keys/private/pkcs8_private.pem" # 私钥文件路径
```
- **post**: 是否要求使用POST请求。
- **ip-verify**
  + **allows-on**: 是否启用外部 IP 白名单。
    - 值: false|true
    - 说明: 为 true 时， allows 配置生效。
  + **allows**: 外部 IP 白名单列表。
    - 值: 数组，内容为ip地址或i地址范围(仅支持最后一组使用'-'表示范围)，不包含接口
    - 说明: 当 allows-on 为 false，白名单列表中的 IP 地址不会生效。
  + **blocks-on**: 是否启用外部 IP 黑名单。
    - 值: false|true
    - 说明: 为 true 时， blocks 配置生效。
  + **blocks**: 外部 IP 黑名单列表。
    - 值: 数组，内容为ip地址或i地址范围(仅支持最后一组使用'-'表示范围)，不包含接口
    - 说明: 当 blocks-on 为 false，黑名单列表中的 IP 地址不会生效
  + **注意：**
    - 优先级：黑名单 > 白名单
- key-verify:
  + **enable**
    - 值: true|false
    - 说明：是否开启密钥校验
  + **key-type**: 密钥类型规范
    - 值: "pem"|"rsa"|"ssh"
    - 说明：
      + pem: 公钥为x.509规范，私钥为PKCS#8规范。
      + rsa: 公钥为RSA规范，私钥为PKCS#1规范。
      + ssh: 公钥为OpenSSH规范，私钥为PKCS#1规范。
  + **key-path**
    - 值: 字符串
    - 说明：私钥文件路径, 相对于运行目录的相对路径

#### 3.4 日志记录配置
```yaml
log:
  type: 0   # 0:Console 1:RollingFile 2:DailyFile 3:DailyRollingFile
  level: 2  # 0:All 1:Trace 2:Debug 3:Info 4:Warn 5:Error 6:Fatal 7:Off
  path: "RabbitHome.log"
  size: '1MB' # 1MB
```
- type: 日志记录类型。
  + 值: 
    - 支持 0:Console 1:RollingFile 2:DailyFile 3:DailyRollingFile
  + 说明: 
    - Console: 
      + 输出到控制台。
      + 忽略 path 和 size 配置。
    - RollingFile: 
      + 滚动文件记录，文件名以序号关联命名.
      + 文件大小到达 size 配置值，则创建新的文件，并继续记录日志。
      + 文件保存路径为：path中目录,最新日志文件名为path中文件名。
      + 文件名格式：
        - 最新文件名：(文件名).log, 文件名为path中配置文件名。
        - 历史文件名：(文件名)_(序号).log, 文件名为path中配置文件名，序号从0开始。
    - DailyFile: <br>
      + 每日文件记录，文件名以日期关联命名。
      + 忽略 size 配置。
      + 文件保存路径为：path中目录。
      + 文件名格式：(文件名)_(yyyyMMdd).log, 文件名为path中配置文件名，yyyyMMdd为日期。
    - DailyRollingFile:<br> 
      + 每日滚动文件记录，文件名以日期命名，文件名格式为：文件名_yyyyMMdd_序号.log。
      + 文件大小到达 size 配置值，则创建新的文件，并继续记录日志。
      + 文件保存路径为：path中目录, 最新日志文件名为path中文件名。
      + 文件名格式：
          - 最新文件名：(文件名)_(yyyyMMdd).log, 文件名为path中配置文件名, yyyyMMdd为日期。
          - 历史文件名：(文件名)_(yyyyMMdd)_(序号).log, 文件名为path中配置文件名，yyyyMMdd为日期, 序号从0开始。
- path: 日志文件路径。
  + 值: 
    - 日志文件保存的路径，支持相对路径和绝对路径。
  + 说明: 
    - Console 模式下忽略。
    - 文件名信息参与 RollingFile 和 DailyRollingFile 模式的文件名命名。
- level: 日志级别。
  + 值: 
    - 支持 0:All 1:Trace 2:Debug 3:Info 4:Warn 5:Error 6:Fatal 7:Off
  + 说明: 只记录 >= 值级别的日志信息。
- size: 日志文件大小。
  + 格式：数值[单位]
  + 说明: 
    - 数值: 支持小数
    - 单位: 支持 KB, MB, GB, TB, PB, EB。 不写表示为 Byte，但**不能写**Byte。
    - 在 RollingFile 和 DailyRollingFile 模式下生效，表示滚动文件大小上限。

### 4. HTTP 接口与客户端 API

#### 4.0 HTTP 路径与参数

| 路径 | 用途 | 主要参数 |
|------|------|----------|
| `/link` | Rabbit-Server 注册 | `d`（Base64 JSON LinkInfo），`w`（Base64 权重，可选） |
| `/unlink` | Rabbit-Server 注销 | `d`（Base64 JSON UnlinkInfo） |
| `/update` | 状态更新 | `id`（Base64 实例 Id），`d`（Base64 JSON），`dt`（详细更新标志，可选） |
| `/route` | 客户端路由查询 | `q`（Base64 JSON QueryRouteInfo，可 RSA 加密） |

- GET/POST 由 `internal.post` / `external.post` 分别控制内部与外部接口。
- 载荷编码使用 `core.Base64Encoding`（RawURLEncoding）。
- 详细字段更新时，`EnableKeys` 以逗号分隔，支持 `start`、`links`、`max_links`、`total_reg`、`total_resp`、`max_resp`、`sta_start`、`sta_req`、`sta_resp`、`sta_interval` 等键名。

#### 4.1 核心数据结构

##### RegisteredEntity
Rabbit-Home 记录的实例信息为 RegisteredEntity
```go
// RegisteredEntity 已注册实例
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

// LinkInfo
// 连接到Rabbit-Home要求的信息
type LinkInfo struct {
    Id          string `json:"id"`           // 实例Id(唯一)
    PlatformId  string `json:"pid"`          // 平台Id
    TypeName    string `json:"type-name"`    // 实例类型名称(不唯一)
    OpenNetwork string `json:"open-network"` // 开放连接通信协议
    OpenAddr    string `json:"open-addr"`    // 开放连接地址
    OpenKeyOn   bool   `json:"open-key-on"`  // 针对客户端是否启用密钥验证
    Signature   string `json:"signature"`    // 签名
}

// LinkBackInfo
// 连接结果信息，从 Rabbit-Home 返回；响应体可经 Rabbit-Server 公钥 RSA 解密
type LinkBackInfo struct {
    Id         string `json:"id"`          // 实例Id(唯一), 明文
    InternalSK []byte `json:"internal-sk"` // 内部通信对称密钥（AES）
    OpenSK     []byte `json:"open-sk"`     // 对外通信对称密钥（AES）
    Extend     string `json:"extend"`      // 扩展信息, 明文
}

// UnlinkInfo 注销请求
type UnlinkInfo struct {
    Id        string `json:"id"`        // 实例Id(唯一)
    Signature string `json:"signature"` // 签名
}

// UpdateInfo 实例状态
type UpdateInfo struct {
    Id     string  `json:"id"`     // 实例Id
    Weight float64 `json:"weight"` // 压力系数
}

// UpdateDetailInfo 实例详细状态
type UpdateDetailInfo struct {
    Id             string `json:"id"`           // 实例Id
    StartTimestamp int64  `json:"start"`        // 启动时间戳(纳秒)
    StatsInterval  int64  `json:"sta-interval"` // 统计间隔
    
    MaxLinks      uint64 `json:"max-links"`  // 最大连接数
    TotalReqCount int64  `json:"total-reg"`  // 总请求数
    TotalRespTime int64  `json:"total-resp"` // 总响应时间
    MaxRespTime   int64  `json:"max-resp"`   // 最大响应时间(纳秒)
    Links         uint64 `json:"links"`      // 连接数
    
    StatsTimestamp    int64 `json:"sta-start"` // 统计开始时间戳(纳秒)
    StatsReqCount     int64 `json:"sta-req"`   // 统计请求数
    StatsRespUnixNano int64 `json:"sta-resp"`  // 统计响应时间(纳称)
    
    EnableKeys string `json:"enable-keys"` // 属性启用标记
}

// QueryRouteInfo
// 查找合适的Rabbit-Server的实例
type QueryRouteInfo struct {
    PlatformId string `json:"pid"`       // 服务平台Id
    TypeName   string `json:"type-name"` // 类型名称
    TempAesKey []byte `json:"temp-key"`  // 临时AES密钥，用于Rabbit-Home返回数据时加密, 如果不提供，返回的密钥数据将以Base64字符串返回
}

// QueryRouteBackInfo 查找结果
// 查找合适的Rabbit-Server的实例返回信息，从Rabbit-Home返回
type QueryRouteBackInfo struct {
    Id           string `json:"id"`           // 实例Id(唯一)
    PlatformId   string `json:"pid"`          // 服务平台Id
    TypeName     string `json:"type-name"`    // 实例类型名称(不唯一)
    OpenNetwork  string `json:"open-network"` // 开放连接通信协议
    OpenAddr     string `json:"open-addr"`    // 开放连接地址
    OpenKeyOn    bool   `json:"open-key-on"`  // 针对客户端是否启用密钥验证
    OpenBase64SK string `json:"open-sk"`      // 临时密钥的Base64字符串表示，用于对称加密数据。如果请求时有设置临时密钥，则经过加密
    OpenSK       []byte // 临时密钥，执行ComputeOpenSK后更新，用于对称加密数据
}

```

- RegisteredEntity: 已注册实例。
  + core.LinkInfo: 由 Rabbit-Server 发送来的信息
  + State: 实例简单状态
  + Detail: 实例详细状态
  + internalSK: 内部临时对称密钥
  + internalBase64SK: 内部临时对称密钥base64字符串
  + openSK: 对外临时对称密钥
  + openBase64SK: 对外临时对称密钥base64字符串
  + lastUpdateNano: 上一次更新时间戳
  + hit: 命中次数
- LinkInfo: 实例连接信息。
  + Id: 实例Id(唯一)
  + PlatformId: 平台Id
  + TypeName: 实例类型名称(不唯一)
  + OpenNetwork: 连接类型
  + OpenAddr: 连接地址
  + OpenKeyOn: 针对客户端是否启用密钥验证
  + Signature: 签名
- LinkBackInfo: 连接结果信息。
  + Id: 实例Id(唯一), 明文
  + InternalSK: 内部通信对称密钥（AES），响应体经 RSA 加密
  + OpenSK: 对外通信对称密钥（AES）
- UnlinkInfo: 注销请求。
  + Id: 实例Id(唯一)
  + Signature: 签名
- UpdateInfo: 实例简单状态。
  + Id: 实例Id
  + Weight: 压力系数。
- UpdateDetailInfo: 实例详细状态。
  + Id: 实例Id
  + StartTimestamp: 启动时间戳(纳秒)
  + StatsInterval: 统计间隔
  + MaxLinks: 最大连接数
  + TotalReqCount: 总请求数
  + TotalRespTime: 总响应时间
  + MaxRespTime: 最大响应时间(纳秒)
  + Links: 连接数
  + StatsTimestamp: 统计开始时间戳(纳秒)
  + StatsReqCount: 统计请求数
  + StatsRespUnixNano: 统计响应时间(纳秒)
  + EnableKeys: 属性启用标记
- QueryRouteInfo: 查找合适的Rabbit-Server的实例。
  + PlatformId: 服务平台Id
  + TypeName: 实例类型名称
  + TempAesKey: 临时AES密钥，用于Rabbit-Home返回数据时加密, 如果不提供，返回的密钥数据将以Base64字符串返回
- QueryRouteBackInfo: 查找结果。
  + Id: 实例Id(唯一)
  + PlatformId: 服务平台Id
  + TypeName: 实例类型名称(不唯一)
  + OpenNetwork: 连接类型
  + OpenAddr: 连接地址
  + OpenKeyOn: 针对客户端是否启用密钥验证
  + OpenBase64SK: 临时密钥的Base64字符串表示，用于对称加密数据。如果请求时有设置临时密钥，则经过加密
  + OpenSK: 临时密钥，执行ComputeOpenSK后更新，用于对称加密数据

#### 4.2 Rabbit-Server 客户端 API（`core/client`）

以下 `{homeAddrUrl}` 为 Rabbit-Home 根地址（不含路径），路径常量见 `core/home`：`PatternLink`=`/link`，`PatternUnlink`=`/unlink`，`PatternUpdate`=`/update`。

| 函数 | 说明 |
|------|------|
| `LinkWithGet/Post` | 注册实例；需 `LinkInfo` 与初始 `weight` |
| `UnlinkWithGet/Post` | 注销实例；需 `UnlinkInfo` |
| `UpdateWithGet/Post` | 简单状态更新；需 `UpdateInfo` 与可选 `encryptCipher`（注册返回的 InternalSK AES 加密器） |
| `UpdateDetailWithGet/Post` | 详细状态更新；需 `UpdateDetailInfo` 与可选 `encryptCipher` |
| `ParseLinkBackInfo` | 解析注册响应（成功时 RSA 解密 `LinkBackInfo`） |
| `ParseUnlinkBackInfo` | 解析注销响应 |
| `ParseUpdateBackInfo` | 解析更新响应（成功时 body 为空） |

示例（注册后更新）：

```go
err := client.LinkWithGet(homeUrl, linkInfo, weight, func(res *http.Response, body *[]byte) {
    suc, fail, err := client.ParseLinkBackInfo(res, body, privateRsaCipher)
    // suc.InternalSK 用于构造 symmetric.NewAESCipher，后续 Update 加密
})
err = client.UpdateWithGet(homeUrl, updateInfo, aesCipher, callback)
```

#### 4.3 路由查询客户端 API（`core/client`）

| 函数 | 说明 |
|------|------|
| `QueryRouteWithGet/Post` | 查询合适实例；需 `QueryRouteInfo` 与可选 `publicRsaCipher`（Rabbit-Home 公钥） |
| `ParseQueryRouteBackInfo` | 解析路由响应 |
| `QueryRouteBackInfo.ComputeOpenSK` | 解码/解密 `OpenBase64SK` 得到 `OpenSK` |

示例：

```go
err := client.QueryRouteWithGet(homeUrl, queryInfo, publicRsaCipher, func(res *http.Response, body *[]byte) {
    suc, fail, err := client.ParseQueryRouteBackInfo(res, body)
    _ = suc.ComputeOpenSK(queryInfo.TempAesKey)
})
```

完整集成示例见 `src/main_test.go`。

## 贡献指南

欢迎社区开发者参与 Rabbit-Home 的开发与优化！

1. Fork 本仓库并新建分支
2. 提交代码前请确保通过 `go fmt` 和相关测试
3. 提交 Pull Request 并详细描述变更内容
4. 如有问题或建议，请通过 Issue 反馈

## 依赖库

- [infra-go](https://github.com/xuzhuoxi/infra-go) — 日志、HTTP、加密、命令行等基础库
- [json-iterator/go](https://github.com/json-iterator/go) — JSON 序列化
- [yaml.v2](https://gopkg.in/yaml.v2) — YAML 配置解析

## 联系方式

- 作者：xuzhuoxi
- 邮箱：xuzhuoxi@gmail.com / mailxuzhuoxi@163.com / m_xuzhuoxi@outlook.com

## 文档索引

| 文档 | 内容 |
|------|------|
| [README.md](./README.md) | 安装、配置项、HTTP 参数、错误码 |
| [ARCHITECTURE.md](./ARCHITECTURE.md) | 模块图、启动流程、请求生命周期、部署拓扑 |
| [res/keys_example/README.md](./res/keys_example/README.md) | 密钥生成与目录说明 |

## 授权协议

本项目基于 MIT 协议开源，详见 [LICENSE](/LICENSE)。