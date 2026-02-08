# Architecture Notes

This document describes the current backend architecture, its main components, and a robustness assessment based on code inspection.

## 1. High-level Overview

The server is a Go monolith structured around Uber Fx for dependency injection and lifecycle management. Modules and services self-register via init() by appending to global provider/invoker lists. The HTTP layer is Gin-based. Data flows through a unified storage abstraction that combines cache layers (in-memory and Redis) with a persistence layer (MySQL). Background jobs are scheduled via cron. An in-memory event bus provides lightweight pub/sub for intra-process events.

Key runtime concepts:
- Entry: Cobra CLI with a "server" subcommand.
- Config: Viper reads config.yaml at startup with defaults registered in module init() functions.
- DI: Fx providers/invokers aggregated in global slices and assembled into a single Fx app.
- HTTP: Gin engine with route registration performed by service invokers.

## 2. Boot Sequence (Runtime Flow)

1) Cobra RootCmd executes `server`.
2) Viper loads config.yaml; default values already set in module init() calls.
3) initApp() collects all `global.Providers` and `global.Invokers` into a new Fx app.
4) Fx starts modules and services (OnStart hooks).
5) Engine module starts Gin HTTP server.
6) Service invokers register routes/middlewares with the engine.
7) Scheduler module starts cron jobs (weekly refresh tasks).

## 3. Main Modules and Services

### 3.1 Platform Modules
- Engine: Gin HTTP server, route registration, middleware binding.
- MiddleWareManager: registry for named middleware.
- RouteManager: placeholder registry; currently minimal implementation.
- Logger: zap-based structured logging with Viper-configured outputs.
- Schedule: cron scheduler for background jobs.
- Events: in-memory pub/sub using Watermill gochannel.

### 3.2 Storage and Caching
- UnifiedStorage: combines cache layers (Ristretto in-memory, Redis) and persistence (MySQL via Gorm).
- CacheFactory: collects cache providers; order determined by cache index.
- Compression: MsgPack by default if no compressor provided.

### 3.3 External Integrations
- Blizzard API: OAuth + data/profile APIs, with singleflight dedupe.
- CN API: Netease/NetEase endpoints with singleflight and response validation.

### 3.4 Services (Domain)
- Player, Mythic Dungeon, Leaderboard, Period, Sync Player, System Watcher, etc.
- Services typically:
  - Provide domain logic
  - Register Gin routes in Fx invokers
  - Schedule cron jobs for periodic updates
  - Use UnifiedStorage and third-party modules

## 4. Request and Data Flow

Typical request lifecycle:
1) HTTP request enters Gin router.
2) Middleware chain applied (CORS, singleflight, auth, etc.).
3) Service handler executes domain logic.
4) Read path: UnifiedStorage tries caches -> falls back to MySQL.
5) Write path: UnifiedStorage writes caches and asynchronously persists to MySQL.

Background jobs:
- Cron schedules periodic data sync (e.g., weekly updates).
- Jobs call services that query external APIs and update storage.

## 5. Architecture Diagram

```mermaid
flowchart LR
  CLI[Cobra CLI] --> Viper[Viper Config]
  Viper --> Fx[Fx App]
  Fx --> Engine[Engine Module]
  Fx --> Logger[Logger Module]
  Fx --> Scheduler[Schedule Module]
  Fx --> Events[Events Module]
  Fx --> Storage[UnifiedStorage]
  Storage --> CacheLocal[Ristretto Memory]
  Storage --> CacheRedis[Redis Cache]
  Storage --> MySQL[(MySQL)]

  Engine --> Routes[Service Routes]
  Routes --> Services[Domain Services]
  Services --> Storage
  Services --> Blizzard[Blizzard API]
  Services --> CN[Netease API]
  Services --> Events
  Scheduler --> Services
```

## 6. Robustness Assessment

### Strengths
- Clear module/service separation with Fx lifecycle hooks.
- Unified storage interface hides cache + DB details from services.
- Singleflight used for external calls to reduce duplication.
- Cron scheduling for long-running sync tasks.

### Risks and Gaps
1) Two engine implementations exist (in /engine and /modules/engine). This increases confusion and can lead to mismatched behavior across build tags.
2) Engine module Stop() is empty; HTTP server is not gracefully shut down (no `Shutdown`).
3) RedisCache.Get swallows non-redis.Nil errors by returning nil, which can hide outages.
4) RedisCache.MSet ignores TTL parameter (TTL always 0), so cached items never expire when using MSet.
5) UnifiedStorage.Set persists asynchronously but drops errors and uses the request context in a goroutine, which can cancel writes silently.
6) Several interfaces have unimplemented methods (panic), including BatchGet/BatchSet in cache and persistence layers. If used later, they will crash the process.
7) JWT module generates a new RSA key at each start. Tokens become invalid after restart, which can break clients.
8) Event bus is in-memory only. Any restart loses in-flight events and there is no durability.
9) CORS config is read as string in some paths and string slice in others; this can cause inconsistent behavior depending on module usage.
10) UnifiedStorage.Get calls persistence.Get with no key, relying on the caller to pre-fill primary key fields in the output object; this can be error-prone.

## 7. Suggested Improvements (Prioritized)

1) Consolidate engine implementation to a single module and remove the duplicate path to reduce confusion.
2) Implement graceful shutdown in the Engine module by calling `http.Server.Shutdown` on Stop.
3) Fix Redis error handling and respect TTL for MSet.
4) Make persistence writes reliable: return errors or use a background worker with retries and bounded queue.
5) Implement BatchGet/BatchSet or explicitly block their usage to avoid runtime panics.
6) Persist JWT signing keys (file, env, or KMS) to avoid invalidating tokens on restart.
7) Consider an external event bus (Redis, NATS, Kafka) if event durability or cross-instance scaling is needed.

## 8. Build Tags and Modes

- gin: enables Gin engine and HTTP routing.
- fx: enables Fx DI and lifecycle integration.

When building or running, ensure tags match the intended modules and invokers (e.g., `-tags "fx,gin"`).
