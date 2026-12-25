package decorator

import (
	"context"
	"errors"
	"time"

	"github.com/yikakia/cachalot/core/cache"
	"github.com/yikakia/cachalot/core/telemetry"
)

var _ cache.Cache[any] = (*NotFoundFallbackDecorator[any])(nil)

// FallbackFn 防止缓存穿透的函数签名
// 当缓存未命中 errors.Is(err, cache.ErrNotFound) 时调用，返回一个兜底默认值，该值会被写入缓存
type FallbackFn[T any] func(key string) T

type NotFoundFallbackConfig[T any] struct {
	Cache cache.Cache[T]
	// 如果传入的 FallbackFn 为空不会报错，表现为透传请求
	FallbackFn FallbackFn[T]
	// 写入兜底占位值／回退值时的 ttl，会透传给 cache.Set
	//
	// 当调用GetWithTTL时如果传入的 Cache 返回了 cache.ErrNotFound 那么此时返回的就是这里写入的 TTL
	WriteBackTTL time.Duration
	Observer     *telemetry.Observable
}

func NewNotFoundFallbackDecorator[T any](config NotFoundFallbackConfig[T]) *NotFoundFallbackDecorator[T] {
	return &NotFoundFallbackDecorator[T]{
		cache:        config.Cache,
		fallbackFn:   config.FallbackFn,
		writeBackTTL: config.WriteBackTTL,
		ob:           config.Observer,
	}
}

// NotFoundFallbackDecorator 用于在当下层的 cache 返回了 cache.ErrNotFound 的时候存入给定的缓存值，用于避免大量
// 不存在的key穿透缓存 反复回源
type NotFoundFallbackDecorator[T any] struct {
	cache        cache.Cache[T]
	fallbackFn   FallbackFn[T]
	writeBackTTL time.Duration
	ob           *telemetry.Observable
}

func (d *NotFoundFallbackDecorator[T]) Get(ctx context.Context, key string, opts ...cache.CallOption) (T, error) {
	val, err := d.cache.Get(ctx, key, opts...)
	if err == nil {
		return val, nil
	}

	if errors.Is(err, cache.ErrNotFound) && d.fallbackFn != nil {
		return d.protectFromPenetration(ctx, key, opts...)
	}

	return val, err
}

func (d *NotFoundFallbackDecorator[T]) protectFromPenetration(ctx context.Context, key string, opts ...cache.CallOption) (T, error) {
	// 调用防护函数获取防护值
	val := d.fallbackFn(key)

	// 写回缓存
	err := d.Set(ctx, key, val, d.writeBackTTL, opts...)
	if err != nil {
		if d.ob != nil && d.ob.Logger != nil {
			d.ob.Logger.ErrorContext(ctx, "[NotFoundFallbackDecorator] write back failed.", "key", key, "err", err)
		}
	}

	return val, nil
}

// GetWithTTL 如果触发了 FallbackFn 此时返回的 ttl 是初始化时设置的写入兜底占位值／回退值过期时间的ttl
func (d *NotFoundFallbackDecorator[T]) GetWithTTL(ctx context.Context, key string, opts ...cache.CallOption) (T, time.Duration, error) {
	val, ttl, err := d.cache.GetWithTTL(ctx, key, opts...)
	if err == nil {
		return val, ttl, nil
	}

	if errors.Is(err, cache.ErrNotFound) && d.fallbackFn != nil {
		val, _ := d.protectFromPenetration(ctx, key, opts...)

		return val, d.writeBackTTL, nil
	}

	return val, ttl, err
}

func (d *NotFoundFallbackDecorator[T]) Set(ctx context.Context, key string, val T, ttl time.Duration, opts ...cache.CallOption) error {
	return d.cache.Set(ctx, key, val, ttl, opts...)
}

func (d *NotFoundFallbackDecorator[T]) Delete(ctx context.Context, key string, opts ...cache.CallOption) error {
	return d.cache.Delete(ctx, key, opts...)
}

func (d *NotFoundFallbackDecorator[T]) Clear(ctx context.Context) error {
	return d.cache.Clear(ctx)
}
