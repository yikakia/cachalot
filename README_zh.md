# cachalot

一个面向 Golang 的通用缓存门面库，支持开箱即用，也支持深度扩展。

[![MIT license](https://img.shields.io/badge/license-MIT-brightgreen.svg)](https://opensource.org/licenses/MIT)
[![CI](https://github.com/yikakia/cachalot/actions/workflows/ci.yml/badge.svg)](https://github.com/yikakia/cachalot/actions/workflows/ci.yml)
[![Go.Dev reference](https://img.shields.io/badge/go.dev-reference-blue?logo=go&logoColor=white)](https://pkg.go.dev/github.com/yikakia/cachalot?tab=doc)
[![Ask DeepWiki](https://deepwiki.com/badge.svg)](https://deepwiki.com/yikakia/cachalot)

📘 English docs: [README.md](README.md)

## 项目定位

`cachalot` 是一个基于 Go 泛型的缓存库，核心目标是把 m 种缓存实现与 n 种缓存使用模式的组合复杂度，从 **O(m*n)** 降到 **O(m+n)**, 把常见缓存
模式抽象成可复用、可组合的能力。

## 当前状态

项目当前以获取早期反馈为目标，**尚未达到 production-ready 状态**，暂不承诺 API 冻结。
在正式版发布前，API 和默认行为仍可能调整。
欢迎针对以下方向提出建议：

- API 命名与语义是否清晰。
- 使用方式是否直观、是否符合真实业务链路。
- 默认策略实现（如 fetch / write-back / singleflight）是否合理。
- 扩展方式（自定义 store/factory/decorator）是否顺手。

## 与 eko/gocache 的对比

`cachalot` 与 `eko/gocache` 一样都关注“统一缓存访问及使用模式”，但定位略有不同：

- `eko/gocache` 更强调统一门面和现成适配，快速接入成本低。
- `cachalot` 更强调结构化分层，把能力明确拆成 `Store`、`Factory`、`Decorator` 三层。

这种分层让“存储实现”“类型桥接/构造逻辑”“使用策略（装饰器链）”能够独立演进和自由组合，从而降低复杂场景下的组合成本。

## 特性

- 单级缓存（Single Cache），支持可插拔替换的 `Store`。
- 多级缓存（Multi Cache），支持可配置 fetch / write-back 策略。
- 基于 decorator 的能力编排（codec、压缩、逻辑过期、singleflight、miss loader）。
- 统一观测能力（metrics + logger）。
- 同时提供 Builder 模式的高层 API（开箱即用）与 core 低层 API（精细编排）。

## 安装

```bash
go get github.com/yikakia/cachalot
```

## 快速开始（单缓存）

```go
cache, err := cachalot.NewBuilder[User]("user-cache", store).
	WithCacheMissLoader(loadUser).
	WithCacheMissDefaultWriteBackTTL(time.Minute).
	Build()
if err != nil {
	panic(err)
}

u, err := cache.Get(context.Background(), "user-1")
```

此时传入的 store 是对你常用缓存的包装，目前已经对这些库进行了封装，可以直接接入 cachalot 中进行使用

```shell
# wrap for github.com/coocood/freecache
go get github.com/yikakia/cachalot/stores/freecache
# wrap for github.com/redis/go-redis/v9
go get github.com/yikakia/cachalot/stores/redis
# wrap for github.com/dgraph-io/ristretto/v2
go get github.com/yikakia/cachalot/stores/ristretto
# wrap for github.com/valkey-io/valkey-go
go get github.com/yikakia/cachalot/stores/valkey
```

## 运行示例

完整可运行示例见 [examples](examples)：

- [examples/01_basic](examples/01_basic)
- [examples/02_codec](examples/02_codec)
- [examples/03_logical_expiry](examples/03_logical_expiry)
- [examples/04_observability](examples/04_observability)
- [examples/05_advanced_multi_cache](examples/05_advanced_multi_cache)
- [examples/06_remote_byte_path](examples/06_remote_byte_path)

## 选择合适的 API

- `Builder API`（推荐多数场景）：开箱即用，默认集成常用能力。
- `core` 包（高级定制）：需要精确控制工厂、装饰器链路和多级策略时使用。

### Builder（常规使用）

#### 单缓存 Builder：`NewBuilder`

常用能力：

- `WithCacheMissLoader`：未命中时回源。
- `WithCacheMissDefaultWriteBackTTL`：回源成功后的默认回写 TTL。
- `WithSingleflight`：并发请求合并。
- `WithCodec`：面向字节型存储的编解码。
- `WithCompression`：字节阶段压缩/解压。
- `WithLogicExpire*`：逻辑过期（stale-while-revalidate）。
- `WithNotFoundFallback*`: 当底层的缓存返回了 cache.ErrNotFound 时，按照用户设定写入用户期望的兜底占位值／回退值，防止缓存穿透 
- `WithLogger` / `WithMetrics`：接入观测能力。

默认行为
- 默认开启 singleflight

- 默认不开启逻辑过期功能（LogicExpire)，当开启逻辑过期时，相关的默认值：
    - 逻辑过期时间：十分钟
    - 物理过期时间：一小时

- 默认不开启缓存失效回源功能（CacheMiss），当开启时，相关的默认值：
    - 回源后写回缓存过期时间：一小时

- 默认不开启防缓存穿透功能，当开启时，相关的默认值：
    - 兜底占位值写回缓存过期时间：一小时
- 当调用 Set 时，如果 TTL = 0，则说明此key永不过期，此约束与 cache.Store 接口的约束相符
#### 多级缓存 Builder：`NewMultiBuilder`

常用能力：

- `WithLoader`：所有缓存都 miss 时的回源函数（默认用 singleflight 包装回源函数，可通过 `WithSingleflight(false)` 关闭），一般而言使用多级缓存的回源的话，可以不用在单级缓存的创建中单独设置回源函数（Builder.WithCacheMissLoader）
- `WithFetchPolicy`：自定义多级缓存的探测顺序与加载策略。
- `WithWriteBack` / `WithWriteBackFilter`：自定义回写行为和目标层过滤规则。
- `WithErrorHandling`：控制回写失败时的 strict / tolerant 策略。

默认行为
- 默认顺序遍历 cache 获取缓存值，此默认策略需要用户通过 WithLoader 配置回源函数兜底返回数据
- 默认仅筛选上一步中返回 cache.ErrNotFound 的 cache 用于写入缓存值
- 默认对需要写入缓存值的cache并行写回，同步等待，写回的过期时间为一小时
- 默认在写回缓存失败时仅记录日志、返回获取的缓存值，不对调用 Get 的调用方返回错误

### core（高级编排）

如需完全掌控链路，可直接使用：

- `core/cache`：单缓存抽象（`Cache`、`Store`、Option、Factory/Decorator）。
- `core/multicache`：多级缓存编排（`Config`、策略函数、错误处理）。
- `core/decorator`：可复用能力装饰器。

## 架构说明

单缓存核心架构分为三层：

- `Decorator`：定义“如何用缓存”（并发收敛、回源、防击穿、观测等）。
- `Factory`：将 `Store` 适配为 `Cache[T]`，并处理类型桥接。
- `Store`：封装具体存储客户端并提供统一读写语义。

Builder 默认装配顺序与装饰器执行模型见：

- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)

## 文档导航

- TODOs: [TODO.md](TODO.md)
- 架构与装饰器链路：[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
- 常见问题：[docs/FAQ.md](docs/FAQ.md)
- 贡献指南：[docs/CONTRIBUTING.md](docs/CONTRIBUTING.md)
- 选型决策矩阵：[docs/DECISION_MATRIX.md](docs/DECISION_MATRIX.md)

## 测试与 Mock

仓库使用 `mockgen` 生成接口 Mock 并用于单测：

- `internal/mocks/mock_cache.go` 对应 `cache.Cache[T]`
- `internal/mocks/mock_store.go` 对应 `cache.Store`

重新生成 Mock：

```bash
go generate ./internal/mocks
```

运行测试：

```bash
go test ./...
```

或运行完整脚本（包含子模块）：

```bash
./run_tests.sh
```

## License

© yikakia, 2026~time.Now()

基于 [MIT License](LICENSE) 开源。
