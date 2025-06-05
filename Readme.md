# MythicStone.BackEnd

MythicStone.BackEnd is a backend service for managing game character data, developed in Go, supporting high concurrency and efficient data storage.

## Project Overview

- Supports Redis as a hot data cache to improve access speed
- Supports local storage systems for persisting large amounts of player data
- Optimized for server environments with limited memory

## Requirements

- Go 1.24 or above
- Redis 6.x or above
- (Optional) Local storage system, such as SQLite, BoltDB, etc.

## Quick Start

1. Clone the project
   ```bash
   git clone https://github.com/your-repo/MythicStone.BackEnd.git
   cd MythicStone.BackEnd
   ```
2. Install dependencies
   ```bash
   go mod tidy
   ```
3. Configure Redis (recommended max memory: 1GB)
   ```conf
   maxmemory 1gb
   maxmemory-policy allkeys-lru
   ```
4. Start the service
   ```bash
   make
   ```

## Memory Management Strategy

Since the server only has 4GB RAM, Redis is limited to 1GB max memory. Each character's data averages about 300B. Storing data for 1 million players would require about 3GB (Redis only). Therefore:

- Only 10,000 to 100,000 active players' data is kept in Redis to speed up hot data access
- The rest of the player data is stored in the local storage system to reduce memory pressure
- The Redis hot data capacity will be dynamically adjusted based on actual testing

## Configuration Description

The main configuration options are defined in `config.yaml`:

- **api**
  - `blizzard`: Blizzard API authentication and region settings.
    - `auth_url`: OAuth token endpoint.
    - `client_id` / `client_secret`: Blizzard API credentials.
    - `locale`: Language/locale for API requests.
    - `region`: Blizzard API region.
  - `cn`: China-specific API token.
- **cache**
  - `memory`: In-memory cache settings.
    - `enable`: Enable/disable memory cache.
    - `max_size`: Maximum memory cache size (bytes).
    - `buffer_items`, `counters`, `index`: Advanced cache tuning.
  - `redis`: Redis cache settings.
    - `enable`: Enable/disable Redis cache.
    - `host`, `port`, `db`, `password`: Redis connection info.
    - `index`: Redis cache index.
- **cors**: Cross-Origin Resource Sharing settings.
  - `allow_origin`: Allowed origins.
  - `allow_methods`, `allow_headers`, `expose_headers`: CORS headers.
  - `allow_credentials`: Whether to allow credentials.
  - `max_age`: Preflight cache duration.
- **db**
  - `mysql`: MySQL database connection settings.
    - `host`, `port`, `user`, `password`, `dbname`: MySQL connection info.
- **logger**
  - Logging configuration.
    - `level`: Log level (e.g., debug, info).
    - `encoding`, `format`: Log output format.
    - `output`, `erroroutput`: Log output destinations.
    - `stacktracelevel`: Level at which stack traces are included.
    - `timeformat`: Timestamp format.

Adjust these settings in `config.yaml` to match your environment and requirements.

----

# Issue Tracked (known)
 1. when running global sync service, I temp to use mysql as a queue storage (due to infection search, I don't want to one character search multi times)
 2. hot data will store in multiple place (cache , redis) although the data already packed, but still have ways to optimize the memory usage

# PLANNED

---------

## inframe
- [ ] so far all system register still need to be added in app/init.go manually, maybe I can use another way to auto register all system? 
- [ ] use a more smart cache system to reduce memory usage
- [ ] make Module and Service more independent, to make it more convince to develop other modules 
----
## service 
- [ ] rewrite the rated client service, to make it more flexible and easy to use.
- [ ] sync system, I know I have another way to reduce request time. 
- [ ] admin data provided. to watch the system status, and provide a way to manage the system.(see https://github.com/Thenecromance/mythic-stone-web)
- [ ] more data provided, such as character's achievement, and other data.(need to be based on the lua plugin and client, it's a heavy job...)

------


## License

MIT

## Third-Party Dependencies Acknowledgement

This project thanks the following excellent open source projects:

- [gin-gonic/gin](https://github.com/gin-gonic/gin) - Web framework
- [go-redis/redis](https://github.com/redis/go-redis) - Redis client
- [gorm.io/gorm](https://github.com/go-gorm/gorm) - ORM framework
- [spf13/viper](https://github.com/spf13/viper) - Configuration management
- [spf13/cobra](https://github.com/spf13/cobra) - CLI tool
- [uber-go/fx](https://github.com/uber-go/fx) - Application lifecycle management
- [uber-go/zap](https://github.com/uber-go/zap) - Logging library
- [bluele/gcache](https://github.com/bluele/gcache) - Local cache
- [robfig/cron](https://github.com/robfig/cron) - Scheduled tasks
- [gocolly/colly](https://github.com/gocolly/colly) - Web scraping framework
- And more dependencies listed in go.mod

Thanks to all contributors in the open source community!



