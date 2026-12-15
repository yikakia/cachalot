package decorator

import (
	"context"
	"errors"

	"github.com/yikakia/cachalot/core/cache"
	"golang.org/x/sync/singleflight"
)

type LoaderFn[T any] func(ctx context.Context, key string, opts ...cache.CallOption) (T, error)

// SingleflightWrapper LoaderFn 的 singleflight 装饰器 fn 必传。当传入的 fn 为空时，每次调用会返回错误
func SingleflightWrapper[T any](fn LoaderFn[T]) LoaderFn[T] {
	if fn == nil {
		return func(_ context.Context, _ string, _ ...cache.CallOption) (T, error) {
			var zero T
			return zero, errors.New("[cachalot] decorator.SingleflightWrapper need a non-nil loader func")
		}
	}

	g := &singleflight.Group{}
	return func(ctx context.Context, key string, opts ...cache.CallOption) (T, error) {
		var zero T
		ch := g.DoChan(key, func() (interface{}, error) {
			return fn(ctx, key, opts...)
		})
		select {
		case <-ctx.Done():
			return zero, ctx.Err()
		case res := <-ch:
			if res.Err != nil {
				return zero, res.Err
			}
			return res.Val.(T), nil
		}
	}
}
