package cachalot

import (
	"fmt"
	"time"

	"github.com/yikakia/cachalot/core/cache"
	"github.com/yikakia/cachalot/core/codec"
	"github.com/yikakia/cachalot/core/decorator"
	"github.com/yikakia/cachalot/core/telemetry"
)

// 给 Get GetWithTTL 开启 singleflight 功能
func (b *Builder[T]) WithSingleflight(enable bool) *Builder[T] {
	b.features.singleFlight = enable
	return b
}

// 开启 Codec 功能
func (b *Builder[T]) WithCodec(codec codec.Codec) *Builder[T] {
	b.features.codec = codec
	return b
}

// WithLogicExpireEnabled 开启逻辑过期功能
//
// 当业务接受缓存有一定的不新鲜时间时，可以在返回逻辑过期缓存的同时，异步地更新缓存，获得数据更新速度、响应时间、回源次数之间的平衡。
//
// 默认的逻辑过期时间为十分钟，当需要回源时，应调用 WithLogicExpireLoader 进行设置，如果不设置或是设为nil，则表现与关闭逻辑过期功能相同
//
// 开启后 GetWithTTL 返回的ttl为物理过期时间，Set 中传入的 ttl 也是设置的物理过期时间，当逻辑过期时间>物理过期时间时也是如此。
//
// 使用场景：对数据一致性要求不高，需要缓存减少回源的情况
// TODO: 开启逻辑过期却不需要回源的场景：Metrics 观察线上的逻辑过期情况，后续应实现Metrics观测的方案
func (b *Builder[T]) WithLogicExpireEnabled(enabled bool) *Builder[T] {
	b.features.logicExpire.enabled = enabled
	return b
}

// WithLogicExpireDefaultLogicTTL 设置默认的逻辑过期时间 需要大于等于0
func (b *Builder[T]) WithLogicExpireDefaultLogicTTL(d time.Duration) *Builder[T] {
	b.features.logicExpire.enabled = true
	b.features.logicExpire.defaultLogicTTL = d
	if d < 0 {
		b.appendErr(fmt.Errorf("logicExpireDefaultLogicTTL must >= 0, but got %v", d))
	}
	return b
}

// WithLogicExpireDefaultWriteBackTTL 逻辑过期回源后，回写时的物理过期时间 需要大于等于0
func (b *Builder[T]) WithLogicExpireDefaultWriteBackTTL(d time.Duration) *Builder[T] {
	b.features.logicExpire.enabled = true
	b.features.logicExpire.defaultWriteBackTTL = d
	if d < 0 {
		b.appendErr(fmt.Errorf("logicExpireDefaultWriteBackTTL must >= 0, but got: %v", d))
	}
	return b
}

// WithLogicExpireBytesAdapter 如果 T = []byte，是否启用内置的 LogicTTLBytesAdapter 适配器
//
// 启用后会在逻辑过期功能的基础上，自动将 LogicTTLValue[[]byte] 编码为 []byte 存储，格式为 [8-byte little-endian UnixNano expireAt][raw payload]
// 使用场景: 源数据是 []byte 使用了压缩功能，同时还想使用逻辑过期的功能，可以启用这个适配器，避免引入 codec 包和额外的编码开销。
func (b *Builder[T]) WithLogicExpireBytesAdapter(enable bool) *Builder[T] {
	b.features.logicExpire.enableBytesAdapter = enable
	if enable {
		b.features.logicExpire.enabled = true
	}
	return b
}

// WithLogicExpireLoader 仅供逻辑过期时调用的回源函数，用于在物理缓存过期前回源 会通过 singleflight 进行包装
func (b *Builder[T]) WithLogicExpireLoader(fn decorator.LoaderFn[T]) *Builder[T] {
	b.features.logicExpire.enabled = true
	b.features.logicExpire.loadFn = fn
	return b
}

// WithCacheMissLoader 仅当 Get 和 GetWithTTL 返回的 err 可被断言为 cache.ErrNotFound 时调用的回源函数
//
// 默认用 singleflight 包装回源函数
//
// 默认回源成功后写回缓存设置为一小时过期 可调用 WithCacheMissDefaultWriteBackTTL 进行设置
func (b *Builder[T]) WithCacheMissLoader(fn decorator.LoaderFn[T]) *Builder[T] {
	b.features.missLoader.loadFn = fn
	return b
}

// 如果不调用 WithCacheMissLoader 传入回源函数的话 此设置无效 应大于等于0
func (b *Builder[T]) WithCacheMissDefaultWriteBackTTL(d time.Duration) *Builder[T] {
	b.features.missLoader.defaultWriteBackTTL = d
	return b
}

// WithNotFoundFallback 启用防缓存穿透功能 默认将传入的 fn 生成的兜底占位值缓存一小时
// 如果传入的 fn 为 nil 则等于关闭此功能
func (b *Builder[T]) WithNotFoundFallback(fn decorator.FallbackFn[T]) *Builder[T] {
	b.features.notFoundFallback.fallbackFn = fn
	return b
}

// WithNotFoundFallbackWriteBackTTL 默认的兜底占位值缓存时间为一小时，传入的ttl应大于等于0 对应的时间会透传给 Cache.Set
func (b *Builder[T]) WithNotFoundFallbackWriteBackTTL(ttl time.Duration) *Builder[T] {
	b.features.notFoundFallback.defaultWriteBackTTL = ttl
	return b
}

// WithFactory 显式声明使用自定义装配计划，与 staged features 互斥。
func (b *Builder[T]) WithFactory(factory cache.CacheFactory[T]) *Builder[T] {
	b.factoryCustomized = true
	b.factory = cache.WithFactory(factory)
	return b
}

func (b *Builder[T]) WithLogger(logger telemetry.Logger) *Builder[T] {
	b.logger = logger
	return b
}

func (b *Builder[T]) WithMetrics(metrics telemetry.Metrics) *Builder[T] {
	b.metrics = metrics
	return b
}

// WithObserveDecorator 自定义最外层进行观测的 observer 装饰层
func (b *Builder[T]) WithObserveDecorator(d cache.Decorator[T]) *Builder[T] {
	b.obDecorators = cache.WithDecorator(d)
	return b
}

// WithDecorators 如果用 WithOptions 也传入了装饰器，则 WithOptions 传入的更靠外层
func (b *Builder[T]) WithDecorators(decorators ...cache.Decorator[T]) *Builder[T] {
	for _, d := range decorators {
		b.decorators = append(b.decorators, cache.WithDecorator(d))
	}
	return b
}

// WithOptions 自定义的可选项，优先级最高
//
// 如果传入 cache.WithFactory 则会覆盖 Builder 的装配计划
// 如果传入 cache.WithObservable 则会覆盖 WithLogger 和 WithMetrics 的特性开启
// 如果传入 cache.WithDecorator 则会在 WithDecorators 的外层，观测层的内层
func (b *Builder[T]) WithOptions(opts ...cache.Option[T]) *Builder[T] {
	b.options = append(b.options, opts...)
	return b
}
