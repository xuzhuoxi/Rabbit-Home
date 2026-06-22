# Rabbit-Home Architecture

This document describes the module layout, startup flow, runtime structure, and HTTP request lifecycle of [Rabbit-Home](https://github.com/xuzhuoxi/Rabbit-Home). All content is based on the current repository source code.

## 1. Project Purpose

Rabbit-Home is a **service instance registry** for distributed backend clusters. It provides:

| Capability | Description |
|------------|-------------|
| Instance registration / deregistration | Rabbit-Server registers or unregisters with Home via `/link` and `/unlink` |
| Status updates / heartbeat | Reports load weight and detailed runtime metrics via `/update`; timed-out instances are removed automatically |
| Smart routing | External clients query the best instance by `platformId` + `typeName` via `/route` |
| Security controls | Separate internal/external IP whitelist and blacklist, RSA signature verification, AES session keys |

Module path: `github.com/xuzhuoxi/Rabbit-Home`, Go 1.24+.

---

## 2. Directory and Package Responsibilities

```mermaid
flowchart TB
  subgraph src["src/ — executable entry"]
    main["main.go"]
    module["module/ — startup modules"]
  end

  subgraph core["core/ — core business library"]
    home["home/ — HTTP service and registry"]
    service["home/service/ — four HTTP handlers"]
    client["client/ — HTTP client wrapper"]
    cmd["cmd/ — interactive CLI"]
    conf["conf/ — YAML config and verifiers"]
    utils["utils/ — request parsing utilities"]
    info["info.go / home.go — data structures and constants"]
  end

  subgraph res["res/ — runtime resources"]
    config["config.yaml"]
    keys["keys/ — public and private keys"]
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

| Path | Responsibility |
|------|----------------|
| `src/main.go` | Assembles `serialx.IStartupManager`, starts modules in order, then enters the CLI |
| `src/module/` | `ModuleLogo` (placeholder), `ModuleServer` (registers handlers), `ModuleRunner` (starts HTTP) |
| `core/home/` | Global server, instance list `EntityList`, key management, config loading |
| `core/home/service/` | Handlers for `/link`, `/unlink`, `/update`, `/route` |
| `core/client/` | Outbound HTTP calls: `LinkWithPost`, `UpdateWithPost`, `QueryRouteWithPost`, etc. |
| `core/cmd/` | Blocking CLI: `list`, `info`, `kick` |
| `core/conf/` | `HomeConfig` and internal/external access control |
| `core/conf/verifier/` | IP verification, internal/external key signature verification |
| `core/info.go` | Data structures such as `LinkInfo`, `UpdateInfo`, `QueryRouteInfo` |
| `res/` | Configuration and keys; **relative paths are resolved from the process working directory** |

---

## 3. Startup Sequence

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
  Note over HTTP: initConfig() → flag.Parse<br/>load YAML / default addr<br/>StartByAddr() blocks
  Main->>CMD: StartCmdListener() blocks
```

Steps in detail:

1. **`main.init`**: Creates `StartupManager` and appends three modules (Logo → Server → Runner).
2. **`ModuleServer.StartModule`**:
   - Calls `home.SetDefaultFuncSortEntity(home.WeightLess)` (intended to switch to weight-based sorting);
   - Registers four handler factories into `mapHandlerList`.
3. **`ModuleRunner.StartModule`**: Calls `home.StartHomeServer()` in a goroutine.
4. **`StartHomeServer`**:
   - Creates `RabbitHomeServer`, `Init()` binds handlers;
   - `initConfig()` parses `-conf` / `-addr` command-line flags;
   - `updateLogger()` applies YAML logging configuration;
   - `StartByAddr()` blocks and listens for HTTP.
5. **Before `main` returns**: `cmd.StartCmdListener()` blocks on stdin to keep the process alive.

> **Configuration and working directory**: If `-conf config.yaml` is not an absolute path, it is resolved relative to `osxu.GetRunningDir()` (the process working directory). Key paths (e.g. `keys/public`) are also relative to the working directory. **It is recommended to start from the `res/` directory.**

---

## 4. Runtime Architecture

```mermaid
flowchart LR
  subgraph Internal["Internal plane (Rabbit-Server)"]
    RS1[Rabbit-Server A]
    RS2[Rabbit-Server B]
  end

  subgraph HomeProcess["Rabbit-Home process"]
    HTTP[httpx.HttpServer]
    EL[EntityList registry]
    Keys[RabbitHomeKeys]
    IV[InternalVerifier]
    EV[ExternalVerifier]
  end

  subgraph External["External plane (clients)"]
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

### 4.1 Registry (EntityList)

- In-memory structure: `[]*RegisteredEntity`, protected by a read-write lock.
- Each `RegisteredEntity` contains:
  - `LinkInfo`: Id, PlatformId, TypeName, OpenAddr, etc.;
  - `State` (`UpdateInfo`): load weight `Weight`;
  - `Detail` (`UpdateDetailInfo`): connection count, response time, etc.;
  - Internal / external AES session keys (`internalSK`, `openSK`).
- **Heartbeat timeout**: `RegisteredEntity.IsTimeout()` compares against `InternalVerifier.Timeout()` (YAML `internal.timeout`, default 5 minutes); `QuerySmartEntity` calls `clearTimeoutEntities()` to remove expired instances.

### 4.2 Smart Routing Sort

`EntityList.QuerySmartEntity(platformId, typeName)` flow:

1. Filter instances with the same platform and type;
2. Remove timed-out instances;
3. Sort by `funcSort`, take the first;
4. Increment hit count `hit++`.

The default comparison function is `LinkLess` (fewer connections first, then fewer hits). `ModuleServer` calls `SetDefaultFuncSortEntity(WeightLess)` at startup, but `EntityList` is created with the then-current `DefaultFuncSortEntity` (`LinkLess`).

### 4.3 Global Lock

`home.GlobalLock` protects critical sections of `/link`, `/unlink`, and `/update` to avoid concurrent registration / deregistration and status update conflicts.

### 4.4 Key System

| Scenario | Key | Description |
|----------|-----|-------------|
| Internal registration signature | Rabbit-Server public keys under `keys/public/` | `VerifyLinkSign` / `VerifyUnlinkSign` |
| Internal communication encryption | 32-byte AES derived after successful registration | Stored in `RegisteredEntity.internalSK`, used to decrypt `/update` payloads |
| External route query | Home private key `keys/private/` | Client encrypts `QueryRouteInfo` with the public key; Home decrypts with the private key |
| Client session | `OpenSK` | Generated at registration when `OpenKeyOn=true`; returned in route responses (optionally re-encrypted with a client temporary AES key) |

---

## 5. Network Architecture and HTTP Endpoints

### 5.1 Endpoint Overview

| Path | Caller | Verifier | Purpose |
|------|--------|----------|---------|
| `POST/GET /link` | Internal Rabbit-Server | `InternalVerifier` | Register / reconnect instance |
| `POST/GET /unlink` | Internal Rabbit-Server | `InternalVerifier` | Deregister instance |
| `POST/GET /update` | Internal Rabbit-Server | `InternalVerifier` | Update weight or detailed status |
| `POST/GET /route` | External client | `ExternalVerifier` | Smart route query |

HTTP methods are controlled by YAML `internal.post` / `external.post`: `true` allows POST only, `false` allows GET only.

### 5.2 Request Lifecycle: Registration (/link)

```mermaid
sequenceDiagram
  participant RS as Rabbit-Server
  participant H as serverLinkHandler
  participant V as InternalVerifier
  participant K as RabbitHomeKeys
  participant EL as EntityList

  RS->>H: HTTP /link (d=Base64(JSON LinkInfo), w=weight)
  H->>V: VerifyPost + VerifyInternalIP
  H->>H: Parse LinkInfo
  H->>K: VerifyLinkSign (if key-verify.enable)
  K-->>H: internal AES key
  H->>EL: AddOrReplaceEntity
  H->>H: Optionally generate OpenSK
  H-->>RS: Base64(JSON LinkBackInfo), optionally RSA-encrypted
```

### 5.3 Request Lifecycle: Status Update (/update)

```mermaid
sequenceDiagram
  participant RS as Rabbit-Server
  participant H as serverUpdateHandler
  participant EL as EntityList

  RS->>H: id + d (+ dt for detailed update)
  H->>H: Internal IP / method verification
  H->>EL: GetEntityById
  H->>H: AES decrypt d (if internalSK exists)
  alt Simple update
    H->>EL: UpdateState(UpdateInfo)
  else Detailed update dt=true
    H->>EL: UpdateDetailState(UpdateDetailInfo)
  end
  H-->>RS: HTTP 200 empty body
```

### 5.4 Request Lifecycle: Route Query (/route)

```mermaid
sequenceDiagram
  participant C as Client
  participant H as clientRouteHandler
  participant K as Home Private Key
  participant EL as EntityList

  C->>H: q=Base64(RSA-encrypted QueryRouteInfo)
  H->>H: ExternalVerifier IP/method verification
  H->>K: RSA decrypt q
  H->>EL: QuerySmartEntity(platformId, typeName)
  EL-->>H: Best RegisteredEntity
  H-->>C: Base64(JSON QueryRouteBackInfo + OpenBase64SK)
```

### 5.5 Response Format

- Success: `HTTP 200`, body is Base64-encoded JSON (registration response may be RSA-encrypted).
- Failure: `HTTP 4xx`, body is Base64-encoded `HomeResponseInfo` (includes `code` extended error codes; see `core/home.go`).

---

## 6. Dependencies

```mermaid
flowchart TD
  RH[Rabbit-Home]
  IG["infra-go v1.3.0"]
  JI["json-iterator/go"]
  YAML["gopkg.in/yaml.v2"]

  RH --> IG
  RH --> JI
  RH --> YAML

  subgraph infra["infra-go capabilities"]
    httpx["netx/httpx - HTTP Server/Client"]
    logx["logx - logging"]
    cryptox["cryptox - RSA/AES"]
    serialx["serialx - startup management"]
    cmdx["cmdx - command line"]
    filex["filex / osxu - paths"]
    timex["timex - timeout parsing"]
  end

  IG --> httpx
  IG --> logx
  IG --> cryptox
  IG --> serialx
  IG --> cmdx
```

| Dependency | Purpose |
|------------|---------|
| `github.com/xuzhuoxi/infra-go` | HTTP server/client, logging, crypto, startup modules, CLI |
| `github.com/json-iterator/go` | JSON serialization in handlers and client |
| `gopkg.in/yaml.v2` | Parses `config.yaml` |

---

## 7. Deployment Topology

```mermaid
flowchart TB
  subgraph Deploy["Typical deployment"]
    LB[Load balancer / reverse proxy<br/>X-Forwarded-For / X-Real-IP]
    Home[Rabbit-Home single process<br/>:9000 HTTP + stdin CLI]
    RS1[Rabbit-Server cluster]
    Clients[External game clients]
  end

  RS1 -->|Internal /link /update /unlink| LB
  Clients -->|External /route| LB
  LB --> Home
```

Deployment notes:

1. **Single-process model**: One Rabbit-Home process = one HTTP listener + one in-memory registry; multiple Home instances **do not share state** — use a load balancer upstream for distribution.
2. **Recommended startup**:

   ```bash
   cd res
   go run ../src/main.go -conf config.yaml
   ```

3. **Production**: Always load a full YAML config via `-conf`; without it, the default listen address is `:80` with minimal configuration.
4. **IP identification**: Handlers prefer `X-Forwarded-For` and `X-Real-IP`; otherwise they use `RemoteAddr`. Upstream proxies must pass the client IP correctly.
5. **Key files**: Place public key directories and the Home private key under `res/keys/`; see `res/keys_example/` for examples.
6. **Operations CLI**: After startup, enter `list`, `info <id>`, or `kick <id>` in the terminal to manage the registry.

---

## 8. Using as a Library

Other Go projects can call Home services via `core/client`, or embed registry logic via `core/home`. Public API constants and error codes are defined in `core/home.go` and `core/info.go`.

---

## 9. Related Documentation

- [README_EN.md](./README_EN.md) — Installation, configuration, API parameters
