# Rabbit-Home

[English](./README_EN.md) | [简体中文](./README.md)

## Project Introduction

Rabbit-Home is a server-side project for managing and monitoring server instances. It supports registering, updating status, querying information, and security management of server instances through command line and HTTP requests. It is suitable for distributed service discovery, health checks, and dynamic routing scenarios. The project supports key verification, IP whitelist/blacklist, flexible log configuration, and is suitable for unified management of medium and large-scale backend service clusters.

## Technology Stack

- **Go (Golang)**: Main development language, concise and efficient, suitable for high-concurrency server-side development
- **YAML**: Configuration file format, easy to read and maintain
- **json-iterator/go**: High-performance JSON parsing library
- **infra-go**: Basic functionality support library
- **gopkg.in/yaml.v2**: YAML configuration parsing library
- **goxc**: Cross-compilation and packaging tool

## Project Structure

```plaintext
core/               // Core logic, including client, command line, configuration management and server-related logic.
├── client/         // Client communication logic, for connecting, disconnecting and updating server instance status.
├── cmd/            // Command line management logic, for managing server instances through command line.
├── conf/           // Configuration parsing and validation, for parsing and managing parameters in configuration files.
├── home/           // Server main logic and entity management, for starting server, handling HTTP requests and managing server instances.
└── core.go         // Core interfaces and struct definitions
res/
└── keys/           // Runtime key files
└── keys_example/   // Example keys and documentation
└── config.yaml     // Main configuration file, for configuring server listening address, internal and external IP control, timeout parameters and log recording parameters.
src/
├── main.go         // Project entry file, starts server and begins command line listening.
└── main_test.go    // Test cases, for testing connection functionality.
LICENSE             // MIT License
README.md           // Chinese documentation
README_EN.md        // English documentation
REMARK.md           // Memo
```

- **core**: Core package, containing client, command line, configuration management and server-related logic.
  + **client**: Client-related logic, such as connecting, disconnecting and updating status.
  + **cmd**: Command line-related logic, such as listing, information querying and kicking instances.
  + **conf**: Configuration-related logic, such as IP verifiers and configuration parsing.
  + **home**: Server-related logic, such as server startup, request handling and entity management.
  + **core.go**: Core package open interfaces and struct definitions
- **res**: Contains configuration files, for configuring server listening address, internal and external IP control, timeout parameters and log recording parameters.
  + **config.yaml**: Configuration file, for configuring server listening address, internal and external IP control, timeout parameters and log recording parameters.
- **src**: Contains project entry files, starts server and begins command line listening.
  + **main.go**: Project entry file, starts server and begins command line listening.
  + **main_test.go**: Test cases, for testing connection functionality.

## Installation and Running
Use `go mod` or clone the entire repository to `gopath` to use Rabbit-Home in your project.

### 1. Clone Project and Install Dependencies
Supports using go.mod or gopath to manage repository

- Load repository via gopath
``` bash
go get -u github.com/xuzhuoxi/Rabbit-Home
```

- Load repository via go.mod
  Clone project to local and install dependencies
``` bash
git clone github.com/xuzhuoxi/Rabbit-Home 
cd Rabbit-Home
go mod tidy
```

### 2. Configuration

Edit `res/config.yaml` to configure listening address, keys, IP control, logging and other parameters according to actual needs.

### Run Project
``` bash
go run src/main.go
```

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

- List instances: `list -name=Name -on=[true|false] -pid=PID`
  + Example: `list -name=Name -on=[true|false] -pid=PID`
  + -name: Instance name.
  + -on: Whether instance is online.
  + -pid: Instance platform ID.
  + If the above parameters are not written, all matching instances will be listed.
- Query instance: `info -id=Id`
  + Example: `info -id=Id`
  + -id: Instance ID.
  + id parameter is required.
- Kick instance: `kick -id=Id` (function not implemented)
  + Example: `kick -id=Id`
  + -id: Instance ID.
  + id parameter is required.
  + **Function not implemented**.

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
  timeout: 300000000000 # 5 minutes, unit: nanoseconds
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
- **timeout**: Instance timeout time.
  + Value: Number of nanoseconds (i.e., 5 minutes)
  + Description: If an instance does not send information updates to the server within the timeout time, it is considered disconnected.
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
  + **blocks**: Internal IP blacklist.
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

### 4. API Interaction

- See `core/client/` package for details, supports GET/POST methods for registration, update, deregistration, route query
- For specific interfaces and parameters, please refer to [API Description](#api-description) or source code comments

#### 4.1 Configuration-related API interfaces or structures:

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
// Connection result information, returned from Rabbit-Home, encrypted with RSA
type LinkBackInfo struct {
    Id         string `json:"id"`          // Instance ID (unique), plaintext
    InternalSK []byte `json:"internal-sk"` // Temporary RSA key, used for internal encryption
    OpenSK     []byte `json:"open-sk"`     // Temporary RSA key, used for external encryption
    Extend     string `json:"extend"`      // Extended information, plaintext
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
- LinkBackInfo: Connection result information.
  + Id: Instance ID (unique), plaintext
  + InternalSK: Temporary RSA key, used for internal encryption
  + OpenSK: Temporary RSA key, used for external encryption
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

#### 4.2 Server-related API interfaces
Instances can communicate with Rabbit-Home through APIs under the core/client/ package.<br>
The following uses {homeAddrUrl} to represent the address associated with http.addr configured in config.yaml.
- Server connects to Rabbit-Home: "d" parameter in url is necessary, "w" is optional
  + `LinkWithGet(homeAddrUrl string, info core.LinkInfo, weight float64, cb httpx.ReqCallBack) error`
    - homeAddrUrl: Rabbit-Home server address, does not need to include Pattern, actual Pattern is home.PatternLink, i.e., "/link"
    - info: Game server instance basic information
    - weight: Instance load factor, higher value means higher server load
    - cb: Callback, pass nil to ignore
    - Return value: Returns error information if call fails
  + `LinkWithPost(homeAddrUrl string, info core.LinkInfo, weight float64, cb httpx.ReqCallBack) error`
    - homeAddrUrl: Rabbit-Home server address, does not need to include Pattern, actual Pattern is home.PatternLink, i.e., "/link"
    - info: Game server instance basic information
    - weight: Instance load factor, higher value means higher server load
    - cb: Callback, pass nil to ignore
    - Return value: Returns error information if call fails
- Server disconnects from Rabbit-Home: "d" parameter in url is necessary
  + `UnlinkWithGet(homeAddrUrl string, info UnlinkInfo, cb httpx.ReqCallBack) error`
    - homeAddrUrl: Rabbit-Home server address, does not need to include Pattern, actual Pattern is home.PatternUnlink, i.e., "/unlink"
    - info: Basic information required to disconnect server instance
    - cb: Callback, pass nil to ignore
    - Return value: Returns error information if call fails
  + `UnlinkWithPost(homeAddrUrl string, info UnlinkInfo, cb httpx.ReqCallBack) error`
    - homeAddrUrl: Rabbit-Home server address, does not need to include Pattern, actual Pattern is home.PatternUnlink, i.e., "/unlink"
    - id: Basic information required to disconnect server instance
    - cb: Callback, pass nil to ignore
    - Return value: Returns error information if call fails
- Server updates information to Rabbit-Home: "id" and "d" parameters in url are necessary, "dt" is necessary for detailed updates
  + `UpdateWithGet(homeAddrUrl string, info core.UpdateInfo, cb httpx.ReqCallBack) error`
    - homeAddrUrl: Rabbit-Home server address, does not need to include Pattern, actual Pattern is home.PatternUpdate, i.e., "/update"
    - info: Server instance update information
    - cb: Callback, pass nil to ignore
    - Return value: Returns error information if call fails
  + `UpdateWithPost(homeAddrUrl string, info core.UpdateInfo, cb httpx.ReqCallBack) error`
    - homeAddrUrl: Rabbit-Home server address, does not need to include Pattern, actual Pattern is home.PatternUpdate, i.e., "/update"
    - info: Server instance update information
    - cb: Callback, pass nil to ignore
    - Return value: Returns error information if call fails
  + `UpdateDetailWithGet(homeAddrUrl string, detail core.UpdateDetailInfo, cb httpx.ReqCallBack) error`
    - homeAddrUrl: Rabbit-Home server address, does not need to include Pattern, actual Pattern is home.PatternUpdateDetail, i.e., "/update"
    - detail: Server instance detailed update information
    - cb: Callback, pass nil to ignore
    - Return value: Returns error information if call fails
  + `UpdateDetailWithPost(homeAddrUrl string, detail core.UpdateDetailInfo, cb httpx.ReqCallBack) error`
    - homeAddrUrl: Rabbit-Home server address, does not need to include Pattern, actual Pattern is home.PatternUpdateDetail, i.e., "/update"
    - detail: Server instance detailed update information
    - cb: Callback, pass nil to ignore
    - Return value: Returns error information if call fails

#### 4.3 Client-related API interfaces
Instances can communicate with Rabbit-Home through APIs under the core/client/ package to obtain information about server instances they should connect to.<br>
The following uses {homeAddrUrl} to represent the address associated with http.addr configured in config.yaml.
- Client requests server instance: "d" parameter in url is necessary
  + `RouteWithGet(homeAddrUrl string, cb httpx.ReqCallBack) error`
    - homeAddrUrl: Rabbit-Home server address, does not need to include Pattern, actual Pattern is home.PatternRoute, i.e., "/route"
    - cb: Callback, contains server instance information
    - Return value: Returns error information if call fails
  + `RouteWithPost(homeAddrUrl string, cb httpx.ReqCallBack) error`
    - homeAddrUrl: Rabbit-Home server address, does not need to include Pattern, actual Pattern is home.PatternRoute, i.e., "/route"
    - cb: Callback, contains server instance information
    - Return value: Returns error information if call fails

## Contributing Guidelines

Welcome community developers to participate in the development and optimization of Rabbit-Home!

1. Fork this repository and create a new branch
2. Before submitting code, ensure it passes `go fmt` and related tests
3. Submit Pull Request and describe changes in detail
4. If you have questions or suggestions, please provide feedback through Issues

## Dependencies
- infra-go [https://github.com/xuzhuoxi/infra-go](https://github.com/xuzhuoxi/infra-go)<br>
  Basic library support library.
- goxc [https://github.com/laher/goxc](https://github.com/laher/goxc)<br>
  Packaging dependency library, mainly used for cross-compilation
- json-iterator [https://github.com/json-iterator/go](https://github.com/json-iterator/go)<br>
  Json parsing library with corresponding structs
- yaml.v2 [https://gopkg.in/yaml.v2](https://gopkg.in/yaml.v2)<br>
  YAML configuration parsing library

## Contact Information

- Author: xuzhuoxi
- Email: xuzhuoxi@gmail.com / mailxuzhuoxi@163.com / m_xuzhuoxi@outlook.com

## License

This project is open source under the MIT License, see [LICENSE](/LICENSE) for details.
