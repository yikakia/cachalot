package cachalot

import (
	"errors"
	"time"

	"github.com/yikakia/cachalot/core/cache"
	"github.com/yikakia/cachalot/core/decorator"
	"github.com/yikakia/cachalot/core/multicache"
	"github.com/yikakia/cachalot/core/telemetry"
)

// MultiBuilder 用于构建 MultiCache
type MultiBuilder[T any] struct {
	err                  error
	name                 string
	caches               []cache.Cache[T]
	needLoaderFnNilCheck bool // 是否需要loaderFn检查，默认为true 需要调用 WithRequiredLoader 进行设置
	// fetchPolicy 是否修改过，默认为 false 在用户调用 WithRequiredLoader 后，默认的策略会导致每次需要回源的时候都失败
	// 因此需要在构建阶段就抛出错误
	fetchPolicyModified bool

	singleFlight bool
	metrics      telemetry.Metrics
	logger       telemetry.Logger
	cfg          multicache.Config[T]
}

// NewMultiBuilder 创建一个新的 MultiBuilder
// caches 是多级缓存的列表，优先级从前到后
// 默认配置时 需要使用 MultiBuilder.WithLoader 提供回源函数
//
// 默认配置为
//
// FetchPolicy = multicache.FetchPolicySequential 顺序遍历 cache 获取，source 兜底 需要调用 MultiBuilder.WithLoader 提供回源函数
// WriteBackCacheFilter = multicache.MissedCacheFilter 仅回源返回 cache.ErrNotFound 的 cache
// WriteBackFn = multicache.WriteBackParallel[T](time.Minute) 并行写回，同步等待，写回的ttl为一分钟
// ErrorHandleMode = multicache.ErrorHandleTolerant 宽容模式 当 WriteBackFn 返回 err 时，仅记录日志
func NewMultiBuilder[T any](name string, caches ...cache.Cache[T]) *MultiBuilder[T] {
	mb := &MultiBuilder[T]{
		name:                 name,
		caches:               caches,
		singleFlight:         true,
		needLoaderFnNilCheck: true,
		metrics:              telemetry.NoopMetrics(),
		logger:               telemetry.SlogLogger(),

		cfg: multicache.Config[T]{
			FetchPolicy:          multicache.FetchPolicySequential[T],
			WriteBackCacheFilter: multicache.MissedCacheFilter[T],
			WriteBackFn:          multicache.WriteBackParallel[T](time.Minute),
			ErrorHandleMode:      multicache.ErrorHandleTolerant,
		},
	}

	if name == "" {
		mb.err = errors.New("cache name cannot be empty")
	}
	return mb
}

// WithLoader 设置回源函数
// 默认配置 FetchPolicy = multicache.FetchPolicySequential 时必传 不然会在调用时报错
func (b *MultiBuilder[T]) WithLoader(fn decorator.LoaderFn[T]) *MultiBuilder[T] {
	b.cfg.LoaderFn = fn
	return b
}

// WithFetchPolicy 设置查询策略
func (b *MultiBuilder[T]) WithFetchPolicy(policy multicache.FetchPolicy[T]) *MultiBuilder[T] {
	b.cfg.FetchPolicy = policy
	b.fetchPolicyModified = true
	return b
}

// WithWriteBack 设置回写策略
func (b *MultiBuilder[T]) WithWriteBack(fn multicache.WriteBackFn[T]) *MultiBuilder[T] {
	b.cfg.WriteBackFn = fn
	return b
}

// WithWriteBackFilter 设置回写过滤策略
func (b *MultiBuilder[T]) WithWriteBackFilter(filter multicache.WriteBackCacheFilter[T]) *MultiBuilder[T] {
	b.cfg.WriteBackCacheFilter = filter
	return b
}

// WithErrorHandling 设置错误处理模式
func (b *MultiBuilder[T]) WithErrorHandling(mode multicache.ErrorHandleMode) *MultiBuilder[T] {
	b.cfg.ErrorHandleMode = mode
	return b
}

// WithSingleflight LoaderFn 的 singleflight 封装 默认开启
func (b *MultiBuilder[T]) WithSingleflight(enabled bool) *MultiBuilder[T] {
	b.singleFlight = enabled
	return b
}

func (b *MultiBuilder[T]) WithLogger(logger telemetry.Logger) *MultiBuilder[T] {
	b.logger = logger
	return b
}

func (b *MultiBuilder[T]) WithMetrics(metrics telemetry.Metrics) *MultiBuilder[T] {
	b.metrics = metrics
	return b
}

// WithRequiredLoader 设置是否必须提供 LoaderFn。
// 当策略不依赖 LoaderFn 时可设置为 false
//
// 若 FetchPolicy 实际上依赖 LoaderFn 而此处设置为 false 时，可能会在调用时产生错误
//
// 注意：此项设置为 false 时，回源函数的 singleflight 包装会依赖是否实际传入 LoaderFn 而决定是否进行包装
func (b *MultiBuilder[T]) WithRequiredLoader(enabled bool) *MultiBuilder[T] {
	b.needLoaderFnNilCheck = enabled
	return b
}

// Build 构建 MultiCache
func (b *MultiBuilder[T]) Build() (multicache.MultiCache[T], error) {
	if b.err != nil {
		return nil, b.err
	}

	if b.needLoaderFnNilCheck && b.cfg.LoaderFn == nil {
		return nil, errors.New("[MultiBuilder.Build] loader function is required")
	}

	// 默认的策略需要 LoaderFn 如果没有配置 LoaderFn 的话会报错
	if !b.fetchPolicyModified && b.cfg.LoaderFn == nil {
		return nil, errors.New("[MultiBuilder.Build] when use default policy, loader function is required")
	}

	finalCfg := b.cfg
	// 防御 当LoaderFn存在时才进行包装
	if b.singleFlight && b.cfg.LoaderFn != nil {
		finalCfg.LoaderFn = decorator.SingleflightWrapper(finalCfg.LoaderFn)
	}

	finalCfg.Observable = &telemetry.Observable{
		Metrics: b.metrics,
		Logger:  b.logger,
	}

	return multicache.New(b.name, finalCfg, b.caches...)
}
