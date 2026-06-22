# Rabbit-Home

[English](./README_EN.md) | [简体中文](./README.md)

## Project Introduction

Rabbit-Home is a server-side project for managing and monitoring server instances. It supports registering, updating status, querying information, and security management of server instances through command line and HTTP requests. It is suitable for distributed service discovery, health checks, and dynamic routing scenarios. The project supports key verification, IP whitelist/blacklist, flexible log configuration, and is suitable for unified management of medium and large-scale backend service clusters.

## Technical Highlights

- **Internal/External separation**: Internal instances and external clients use different IP rules and key policies (`internal` / `external` YAML sections).
- **Pluggable security**: RSA registration signature verification, AES update encryption, and route query RSA encryption can all be toggled via YAML.
- **Smart routing**: Sort by connection count / weight / hit count; automatically remove instances that miss heartbeat deadlines.
- **Library + service**: Deploy with `go run`, or integrate via `go get` and `core/client`.

## Technology Stack

- **Go 1.24+**: Primary language
- **YAML**: Configuration format
- **[infra-go](https://github.com/xuzhuoxi/infra-go)**: Logging, HTTP, crypto, CLI, and other utilities
- **json-iterator/go**: High-performance JSON serialization
- **gopkg.in/yaml.v2**: YAML configuration parsing

## Project Structure

```plaintext
core/                    // Core packages
├── client/              // HTTP client: link, update, unlink, route query, response parsing
├── cmd/                 // Interactive CLI: list, info, kick
├── conf/                // YAML config and IP/key verifiers
│   └── verifier/        // IP whitelist/blacklist and signature verification
├── home/                // HTTP server, registry, and routing logic
│   └── service/         // Handlers for /link, /unlink, /update, /route
├── utils/               // Request parsing, key derivation, etc.
├── info.go              // LinkInfo, UpdateInfo, QueryRouteInfo, and related types
└── home.go              // HTTP parameter names, error codes, command constants
res/
├── config.yaml          // Main configuration file
├── keys/                // Runtime keys (public keys, Home private key, etc.)
└── keys_example/        // Sample keys and documentation
src/
├── main.go              // Entry point: starts HTTP server and CLI
├── main_test.go         // Integration tests (link/update/route)
└── module/              // Startup modules: logo, route registration, server boot
go.mod                   // Go module definition (Go 1.24)
LICENSE                  // MIT License
README.md / README_EN.md // Documentation
REMARK.md                // Notes
```

- **core/client**: Outbound HTTP helpers; use with `ParseLinkBackInfo` and related parsers.
- **core/home**: Service core; HTTP paths are `/link`, `/unlink`, `/update`, `/route`.
- **core/cmd**: Blocking CLI; `StartCmdListener` is called from `main`.
- **res/**: Config and key paths are resolved relative to the **process working directory**. Run from `res/` or pass `-conf`.

## Quick Start

### 1. Clone and Install Dependencies

```bash
git clone https://github.com/xuzhuoxi/Rabbit-Home
cd Rabbit-Home
go mod tidy
```

As a library dependency:

```bash
go get github.com/xuzhuoxi/Rabbit-Home
```

### 2. Configuration

Edit `res/config.yaml` to set listen address, key paths, IP rules, timeout, and logging. See `res/keys_example/README.md` for key layout.

### 3. Run

Without `-conf`, the server listens on `:80` with minimal settings. **Use an explicit config file in production:**

```bash
# Recommended: run from res/ so relative keys/ paths resolve correctly
cd res
go run ../src/main.go -conf config.yaml
```

Or from the repository root:

```bash
go run ./src/main.go -conf res/config.yaml
```

Flags:

| Flag | Description |
|------|-------------|
| `-conf` | Path to YAML config (relative paths use the current working directory) |
| `-addr` | Listen address when `-conf` is omitted; default `:80` |

After startup, the terminal enters an interactive CLI for `list`, `info`, `kick`, and other commands.

---

## Usage Instructions

### 1. Server Registration and Management

- Rabbit-Server registers, updates, and deregisters itself with Rabbit-Home via HTTP
- Supports key verification and IP whitelist/blacklist
- Supports command line management of instances (list, query, kick)

#### Function Diagram
```mermaid
sequenceDiagram
    participant User as User-Client
    participant Home as Rabbit-Home
    participant Server as Rabbit-Server

    %% --- Registration Process ---
    note left of Home: Holds Rabbit-Server's public key
    note right of Server: <==Registration process starts
    Server->>Home: 1.Send LinkInfo<br>Signature field: signature of LinkInfo using private key
    alt  Verification successful, return HTTP status code=200
      Home->>Server: 2.Return LinkBackInfo, encrypted with Server's public key<br>InternalSK: key for subsequent communication with Home<br>OpenSK: key for subsequent communication with User<br>
    else Verification unsuccessful, return HTTP status code!=200
      Home->>Server: 2.Return HomeResponseInfo, not encrypted<br>ExtCode: logic error code<br>Info: error message<br>
    end
    note right of Server: <==Registration process ends
    
    %% --- Update Process ---
    loop Continuous interval updates
      note right of Server: Continuous interval updates
      Server->>Home: 3.Send UpdateInfo or UpdateDetailInfo<br>Encrypt UpdateInfo using InternalSK as AES key
      alt Update successful, return HTTP status code=200
        Home->>Server: 4.Return empty data, HttpCode:200
      else Update failed, return HTTP status code!=200
        Home->>Server: 4.Return HomeResponseInfo
      end
    end
    
    %% --- Route Query Process ---
    note left of User: Holds Rabbit-Home's public key
    par User queries suitable server 
      User ->>Home: 5.Send QueryRouteInfo, encrypted with Rabbit-Home's public key<br>TempAesKey: temporary AES key generated
      alt Verification passed and suitable server found, return HTTP status code=200
        Home->>User: 6.Return QueryRouteBackInfo, not encrypted<br>OpenKeyOn: indicates whether Server enables key verification<br>OpenBase64SK: Base64 string of key for communication with Server
      else Verification failed or no suitable server found, return HTTP status code!=200
        Home->>User: 6.Return HomeResponseInfo
      end
    end
    
    %% --- Deregistration Process ---
    note right of Server: <==Deregistration process starts
    Server->>Home: 7.Send UnlinkInfo<br>Signature field is signature of UnlinkInfo
    alt Verification successful and deregistration successful, return HTTP status code=200
      Home->>Server: 8.Return UnlinkBackInfo, not encrypted
    else Verification unsuccessful or deregistration failed, return HTTP status code!=200
      Home->>Server: 8.Return HomeResponseInfo
    end
    note right of Server: <==Deregistration process ends
```

### 2. Command Line Operations

After startup, type commands directly in the terminal:

- **List instances**: `list [-name=TypeName] [-on=true|false] [-pid=PlatformId]`
  + `-name`: Filter by instance type name (`TypeName`)
  + `-on`: Filter by online state; `false` = still online (not timed out), `true` = timed out / offline
  + `-pid`: Filter by platform ID
  + Omit flags to list all instances
- **Query instance**: `info -id=Id` (`-id` required)
  + Prints link info, simple state, and detailed statistics
- **Kick instance**: `kick -id=Id` (`-id` required)
  + Removes the instance from the registry (does not notify the Rabbit-Server side)

### 3. Configuration Instructions

- `res/config.yaml` supports HTTP service, internal/external instances, keys, logging and other configurations
- Supports multiple key types (pem/rsa/ssh), hot deployment, flexible logging strategies

#### 3.1 HTTP Service Configuration
```yaml
http:
  addr: "127.0.0.1:9000"
```
- addr: Server listening address and port.
  + Value: 127.0.0.1:9000
  + Description: Server will listen for HTTP requests on local address 127.0.0.1 port 9000

#### 3.2 Internal Rabbit-Server Instance Service Configuration
```yaml
internal:
  ##### Internal Rabbit-Server instance HTTP request method
  post: false
  ##### Internal Rabbit-Server instance timeout settings
  timeout: 5m # Go duration (e.g. 5m, 30s); plain numbers are nanoseconds
  ##### Internal Rabbit-Server instance IP access control configuration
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
  #### Internal Rabbit-Server instance key verification configuration
  key-verify:
    enable: true # Whether to enable key verification
    share: '00000000000000000000000000000000' # Shared key
    key-type: "pem" # Key type: pem,rsa,ssh
    keys-path: "keys/public" # Public key file directory
    hot-keys-enable: true # Whether to enable hot deployment of keys
    hot-keys-path: "keys/hot" # Hot deployment public key file path
```
- **post**
  - Value: true|false
  - Description: Whether to require POST requests.
- **timeout**: Instance heartbeat timeout.
  + Value: Go duration string (e.g. `5m`) or nanoseconds as an integer
  + Description: Instances with no update within this window are treated as offline
- ip-verify
  + **allows-on**: Whether to enable internal IP whitelist.
    - Value: false|true
    - Description: When true, allows configuration takes effect.
  + **allows**: Internal IP whitelist.
    - Value: Array, content is IP address or IP address range (only supports using '-' to indicate range in the last group), does not include interface
    - Description: When allows-on is false, IP addresses in the whitelist will not take effect.
  + **blocks-on**: Whether to enable internal IP blacklist.
    - Value: false|true
    - Description: When true, blocks configuration takes effect.
  + **blocks**: Internal IP blacklist.
    - Value: Array, content is IP address or IP address range (only supports using '-' to indicate range in the last group), does not include interface
    - Description: When blocks-on is false, IP addresses in the blacklist will not take effect
  + **Note:**
    - Priority: Blacklist > Whitelist
- key-verify:
  + **enable**: Whether to enable key verification
    - Value: true|false
    - Description: Whether to enable key verification
  + **share**: 
    - Value: String
    - Description: Shared key string, used to derive temporary keys, should not be less than 6 characters
  + **key-type**: Key type specification
    - Value: "pem"|"rsa"|"ssh"
    - Description:
      + pem: Public key is x.509 specification, private key is PKCS#8 specification.
      + rsa: Public key is RSA specification, private key is PKCS#1 specification.
      + ssh: Public key is OpenSSH specification, private key is PKCS#1 specification.
  + **keys-path** 
    - Value: String
    - Description: Public key file directory, relative path relative to running directory
  + **hot-keys-enable**
    - Value: true/false
    - Description: Whether to enable hot deployment support for keys
  + **hot-keys-path**
    - Value: String
    - Description: Hot deployment public key file directory path, relative path relative to running directory

#### 3.3 External Client Service Configuration
```yaml
external:
  ##### External client HTTP request method
  post: false
  ##### External client IP access control configuration
  ip-verify:
    allows-on: false
    allows: []
    blocks-on: false
    blocks:
      - "8.8.8.8"
  key-verify:
    enable: true # Whether to enable key verification
    key-type: "pem" # Key type: pem,rsa,ssh
    key-path: "keys/private/pkcs8_private.pem" # Private key file path
```
- **post**: Whether to require POST requests.
- **ip-verify**
  + **allows-on**: Whether to enable external IP whitelist.
    - Value: false|true
    - Description: When true, allows configuration takes effect.
  + **allows**: External IP whitelist.
    - Value: Array, content is IP address or IP address range (only supports using '-' to indicate range in the last group), does not include interface
    - Description: When allows-on is false, IP addresses in the whitelist will not take effect.
  + **blocks-on**: Whether to enable external IP blacklist.
    - Value: false|true
    - Description: When true, blocks configuration takes effect.
  + **blocks**: External IP blacklist.
    - Value: Array, content is IP address or IP address range (only supports using '-' to indicate range in the last group), does not include interface
    - Description: When blocks-on is false, IP addresses in the blacklist will not take effect
  + **Note:**
    - Priority: Blacklist > Whitelist
- key-verify:
  + **enable**
    - Value: true|false
    - Description: Whether to enable key verification
  + **key-type**: Key type specification
    - Value: "pem"|"rsa"|"ssh"
    - Description:
      + pem: Public key is x.509 specification, private key is PKCS#8 specification.
      + rsa: Public key is RSA specification, private key is PKCS#1 specification.
      + ssh: Public key is OpenSSH specification, private key is PKCS#1 specification.
  + **key-path**
    - Value: String
    - Description: Private key file path, relative path relative to running directory

#### 3.4 Log Recording Configuration
```yaml
log:
  type: 0   # 0:Console 1:RollingFile 2:DailyFile 3:DailyRollingFile
  level: 2  # 0:All 1:Trace 2:Debug 3:Info 4:Warn 5:Error 6:Fatal 7:Off
  path: "RabbitHome.log"
  size: '1MB' # 1MB
```
- type: Log recording type.
  + Value: 
    - Supports 0:Console 1:RollingFile 2:DailyFile 3:DailyRollingFile
  + Description: 
    - Console: 
      + Output to console.
      + Ignores path and size configuration.
    - RollingFile: 
      + Rolling file recording, file names are associated with sequence numbers.
      + When file size reaches the size configuration value, create a new file and continue recording logs.
      + File save path: directory in path, latest log file name is file name in path.
      + File name format:
        - Latest file name: (filename).log, file name is configured file name in path.
        - Historical file name: (filename)_(sequence).log, file name is configured file name in path, sequence starts from 0.
    - DailyFile: <br>
      + Daily file recording, file names are associated with dates.
      + Ignores size configuration.
      + File save path: directory in path.
      + File name format: (filename)_(yyyyMMdd).log, file name is configured file name in path, yyyyMMdd is date.
    - DailyRollingFile:<br> 
      + Daily rolling file recording, file names are named by date, file name format is: filename_yyyyMMdd_sequence.log.
      + When file size reaches the size configuration value, create a new file and continue recording logs.
      + File save path: directory in path, latest log file name is file name in path.
      + File name format:
          - Latest file name: (filename)_(yyyyMMdd).log, file name is configured file name in path, yyyyMMdd is date.
          - Historical file name: (filename)_(yyyyMMdd)_(sequence).log, file name is configured file name in path, yyyyMMdd is date, sequence starts from 0.
- path: Log file path.
  + Value: 
    - Path where log files are saved, supports relative path and absolute path.
  + Description: 
    - Ignored in Console mode.
    - File name information participates in file name naming in RollingFile and DailyRollingFile modes.
- level: Log level.
  + Value: 
    - Supports 0:All 1:Trace 2:Debug 3:Info 4:Warn 5:Error 6:Fatal 7:Off
  + Description: Only records log information >= value level.
- size: Log file size.
  + Format: number[unit]
  + Description: 
    - Number: Supports decimals
    - Unit: Supports KB, MB, GB, TB, PB, EB. Not writing means Byte, but **cannot write** Byte.
    - Takes effect in RollingFile and DailyRollingFile modes, represents the upper limit of rolling file size.

### 4. HTTP Endpoints and Client API

#### 4.0 HTTP Paths and Parameters

| Path | Purpose | Main parameters |
|------|---------|-----------------|
| `/link` | Rabbit-Server registration | `d` (Base64 JSON LinkInfo), `w` (Base64 weight, optional) |
| `/unlink` | Rabbit-Server deregistration | `d` (Base64 JSON UnlinkInfo) |
| `/update` | State update | `id` (Base64 instance ID), `d` (Base64 JSON), `dt` (detail flag, optional) |
| `/route` | Client route lookup | `q` (Base64 JSON QueryRouteInfo, optionally RSA-encrypted) |

- GET vs POST is controlled by `internal.post` and `external.post` respectively.
- Payload encoding uses `core.Base64Encoding` (RawURLEncoding).
- For partial detail updates, `EnableKeys` is comma-separated; supported keys include `start`, `links`, `max_links`, `total_reg`, `total_resp`, `max_resp`, `sta_start`, `sta_req`, `sta_resp`, `sta_interval`.

#### 4.1 Core Data Structures

##### RegisteredEntity
The instance information recorded by Rabbit-Home is RegisteredEntity
```go
// RegisteredEntity Registered instance
type RegisteredEntity struct {
    core.LinkInfo                       // Information sent by Rabbit-Server
    State         core.UpdateInfo       // Instance simple status
    Detail        core.UpdateDetailInfo // Instance detailed status
    
    internalSK       []byte // Internal temporary symmetric key
    internalBase64SK string // Internal temporary symmetric key base64 string
    openSK           []byte // External temporary symmetric key
    openBase64SK     string // External temporary symmetric key base64 string
    lastUpdateNano   int64  // Last update timestamp
    hit              int    // Hit count
}

// LinkInfo
// Information required to connect to Rabbit-Home
type LinkInfo struct {
    Id          string `json:"id"`           // Instance ID (unique)
    PlatformId  string `json:"pid"`          // Platform ID
    TypeName    string `json:"type-name"`    // Instance type name (not unique)
    OpenNetwork string `json:"open-network"` // Open connection communication protocol
    OpenAddr    string `json:"open-addr"`    // Open connection address
    OpenKeyOn   bool   `json:"open-key-on"`  // Whether to enable key verification for clients
    Signature   string `json:"signature"`    // Signature
}

// LinkBackInfo
// Connection result returned from Rabbit-Home; body may be RSA-decrypted with the Rabbit-Server private key
type LinkBackInfo struct {
    Id         string `json:"id"`          // Instance ID (unique), plaintext
    InternalSK []byte `json:"internal-sk"` // Symmetric key (AES) for internal communication
    OpenSK     []byte `json:"open-sk"`     // Symmetric key (AES) for client communication
    Extend     string `json:"extend"`      // Extended information, plaintext
}

// UnlinkInfo deregistration request
type UnlinkInfo struct {
    Id        string `json:"id"`        // Instance ID (unique)
    Signature string `json:"signature"` // Signature
}

// UpdateInfo Instance status
type UpdateInfo struct {
    Id     string  `json:"id"`     // Instance ID
    Weight float64 `json:"weight"` // Load factor
}

// UpdateDetailInfo Instance detailed status
type UpdateDetailInfo struct {
    Id             string `json:"id"`           // Instance ID
    StartTimestamp int64  `json:"start"`        // Startup timestamp (nanoseconds)
    StatsInterval  int64  `json:"sta-interval"` // Statistics interval
    
    MaxLinks      uint64 `json:"max-links"`  // Maximum connections
    TotalReqCount int64  `json:"total-reg"`  // Total request count
    TotalRespTime int64  `json:"total-resp"` // Total response time
    MaxRespTime   int64  `json:"max-resp"`   // Maximum response time (nanoseconds)
    Links         uint64 `json:"links"`      // Connection count
    
    StatsTimestamp    int64 `json:"sta-start"` // Statistics start timestamp (nanoseconds)
    StatsReqCount     int64 `json:"sta-req"`   // Statistics request count
    StatsRespUnixNano int64 `json:"sta-resp"`  // Statistics response time (nanoseconds)
    
    EnableKeys string `json:"enable-keys"` // Property enable flag
}

// QueryRouteInfo
// Find suitable Rabbit-Server instance
type QueryRouteInfo struct {
    PlatformId string `json:"pid"`       // Service platform ID
    TypeName   string `json:"type-name"` // Type name
    TempAesKey []byte `json:"temp-key"`  // Temporary AES key, used to encrypt data returned by Rabbit-Home, if not provided, returned key data will be returned as Base64 string
}

// QueryRouteBackInfo Query result
// Query result information for finding suitable Rabbit-Server instance, returned from Rabbit-Home
type QueryRouteBackInfo struct {
    Id           string `json:"id"`           // Instance ID (unique)
    PlatformId   string `json:"pid"`          // Service platform ID
    TypeName     string `json:"type-name"`    // Instance type name (not unique)
    OpenNetwork  string `json:"open-network"` // Open connection communication protocol
    OpenAddr     string `json:"open-addr"`    // Open connection address
    OpenKeyOn    bool   `json:"open-key-on"`  // Whether to enable key verification for clients
    OpenBase64SK string `json:"open-sk"`      // Base64 string representation of temporary key, used for symmetric encryption data. If temporary key is set in request, it will be encrypted
    OpenSK       []byte // Temporary key, updated after executing ComputeOpenSK, used for symmetric encryption data
}

```

- RegisteredEntity: Registered instance.
  + core.LinkInfo: Information sent by Rabbit-Server
  + State: Instance simple status
  + Detail: Instance detailed status
  + internalSK: Internal temporary symmetric key
  + internalBase64SK: Internal temporary symmetric key base64 string
  + openSK: External temporary symmetric key
  + openBase64SK: External temporary symmetric key base64 string
  + lastUpdateNano: Last update timestamp
  + hit: Hit count
- LinkInfo: Instance connection information.
  + Id: Instance ID (unique)
  + PlatformId: Platform ID
  + TypeName: Instance type name (not unique)
  + OpenNetwork: Connection type
  + OpenAddr: Connection address
  + OpenKeyOn: Whether to enable key verification for clients
  + Signature: Signature
- LinkBackInfo: Connection result.
  + Id: Instance ID (unique), plaintext
  + InternalSK: Symmetric key (AES) for internal communication; response body is RSA-encrypted
  + OpenSK: Symmetric key (AES) for client communication
- UnlinkInfo: Deregistration request.
  + Id: Instance ID (unique)
  + Signature: Signature
- UpdateInfo: Instance simple status.
  + Id: Instance ID
  + Weight: Load factor.
- UpdateDetailInfo: Instance detailed status.
  + Id: Instance ID
  + StartTimestamp: Startup timestamp (nanoseconds)
  + StatsInterval: Statistics interval
  + MaxLinks: Maximum connections
  + TotalReqCount: Total request count
  + TotalRespTime: Total response time
  + MaxRespTime: Maximum response time (nanoseconds)
  + Links: Connection count
  + StatsTimestamp: Statistics start timestamp (nanoseconds)
  + StatsReqCount: Statistics request count
  + StatsRespUnixNano: Statistics response time (nanoseconds)
  + EnableKeys: Property enable flag
- QueryRouteInfo: Find suitable Rabbit-Server instance.
  + PlatformId: Service platform ID
  + TypeName: Instance type name
  + TempAesKey: Temporary AES key, used to encrypt data returned by Rabbit-Home, if not provided, returned key data will be returned as Base64 string
- QueryRouteBackInfo: Query result.
  + Id: Instance ID (unique)
  + PlatformId: Service platform ID
  + TypeName: Instance type name (not unique)
  + OpenNetwork: Connection type
  + OpenAddr: Connection address
  + OpenKeyOn: Whether to enable key verification for clients
  + OpenBase64SK: Base64 string representation of temporary key, used for symmetric encryption data. If temporary key is set in request, it will be encrypted
  + OpenSK: Temporary key, updated after executing ComputeOpenSK, used for symmetric encryption data

#### 4.2 Rabbit-Server Client API (`core/client`)

`{homeAddrUrl}` is the Rabbit-Home base URL without path. Path constants in `core/home`: `PatternLink`=`/link`, `PatternUnlink`=`/unlink`, `PatternUpdate`=`/update`.

| Function | Description |
|----------|-------------|
| `LinkWithGet/Post` | Register instance; requires `LinkInfo` and initial `weight` |
| `UnlinkWithGet/Post` | Deregister instance; requires `UnlinkInfo` |
| `UpdateWithGet/Post` | Simple state update; requires `UpdateInfo` and optional `encryptCipher` (AES from InternalSK) |
| `UpdateDetailWithGet/Post` | Detailed state update; requires `UpdateDetailInfo` and optional `encryptCipher` |
| `ParseLinkBackInfo` | Parse link response (RSA-decrypts `LinkBackInfo` on success) |
| `ParseUnlinkBackInfo` | Parse unlink response |
| `ParseUpdateBackInfo` | Parse update response (empty body on success) |

Example (link then update):

```go
err := client.LinkWithGet(homeUrl, linkInfo, weight, func(res *http.Response, body *[]byte) {
    suc, fail, err := client.ParseLinkBackInfo(res, body, privateRsaCipher)
    // suc.InternalSK -> symmetric.NewAESCipher for subsequent Update encryption
})
err = client.UpdateWithGet(homeUrl, updateInfo, aesCipher, callback)
```

#### 4.3 Route Query Client API (`core/client`)

| Function | Description |
|----------|-------------|
| `QueryRouteWithGet/Post` | Find a suitable instance; requires `QueryRouteInfo` and optional `publicRsaCipher` (Rabbit-Home public key) |
| `ParseQueryRouteBackInfo` | Parse route response |
| `QueryRouteBackInfo.ComputeOpenSK` | Decode/decrypt `OpenBase64SK` into `OpenSK` |

Example:

```go
err := client.QueryRouteWithGet(homeUrl, queryInfo, publicRsaCipher, func(res *http.Response, body *[]byte) {
    suc, fail, err := client.ParseQueryRouteBackInfo(res, body)
    _ = suc.ComputeOpenSK(queryInfo.TempAesKey)
})
```

See `src/main_test.go` for a full integration example.

## Contributing Guidelines

Welcome community developers to participate in the development and optimization of Rabbit-Home!

1. Fork this repository and create a new branch
2. Before submitting code, ensure it passes `go fmt` and related tests
3. Submit Pull Request and describe changes in detail
4. If you have questions or suggestions, please provide feedback through Issues

## Dependencies

- [infra-go](https://github.com/xuzhuoxi/infra-go) — logging, HTTP, crypto, CLI utilities
- [json-iterator/go](https://github.com/json-iterator/go) — JSON serialization
- [yaml.v2](https://gopkg.in/yaml.v2) — YAML configuration parsing

## Contact Information

- Author: xuzhuoxi
- Email: xuzhuoxi@gmail.com / mailxuzhuoxi@163.com / m_xuzhuoxi@outlook.com

## Documentation Index

| Document | Content |
|----------|---------|
| [README_EN.md](./README_EN.md) | Installation, configuration, HTTP parameters, error codes |
| [ARCHITECTURE_EN.md](./ARCHITECTURE_EN.md) | Module diagram, startup flow, request lifecycle, deployment topology |

## License

This project is open source under the MIT License, see [LICENSE](/LICENSE) for details.
