//
// Copyright (c) 2026-2027 Holger de Carne
// SPDX-License-Identifier: MIT
//
// This software may be modified and distributed under the terms
// of the MIT license. See the LICENSE file for details.

// Package memory provides memory based implementation for the
// different cache types.
package memory

import (
	"context"
	"fmt"
	"time"

	"github.com/maypok86/otter/v2"
	"github.com/tdrn-org/go-cache"
)

// Memory cache name
const Name cache.Name = "memory"

type memoryKeyValue[K comparable, V any] struct {
	cache  *otter.Cache[K, V]
	loader otter.LoaderFunc[K, V]
}

// NewKeyValue creates a new [cache.KeyValue] cache.
// Parameters size and ttl define the evict strategy for the cache.
// A positive ttl defines an access ttl (entry is discarded ttl after last access).
// A negative ttl defines a created ttl (entry is discarded ttl after creation).
// Putting both to 0 disables cache evicting.
// If non-nil, the given [cache.LoadFunc] is used to load the requested
// value on-demand.
func NewKeyValue[K comparable, V any](size int, ttl time.Duration, load cache.LoadFunc[K, V]) (cache.KeyValue[K, V], error) {
	var expiryCalculator otter.ExpiryCalculator[K, V]
	if ttl > 0 {
		expiryCalculator = otter.ExpiryAccessing[K, V](ttl)
	} else if ttl < 0 {
		expiryCalculator = otter.ExpiryCreating[K, V](-ttl)
	}
	options := &otter.Options[K, V]{
		MaximumSize:      size,
		ExpiryCalculator: expiryCalculator,
	}
	cache, err := otter.New(options)
	if err != nil {
		return nil, fmt.Errorf("failed to create memory cache (cause: %w)", err)
	}
	return &memoryKeyValue[K, V]{cache: cache, loader: loaderFunc(load)}, nil
}

// MustNewKeyValue is like [NewKeyValue] but panics in case of an error.
func MustNewKeyValue[K comparable, V any](size int, ttl time.Duration, load cache.LoadFunc[K, V]) cache.KeyValue[K, V] {
	kv, err := NewKeyValue(size, ttl, load)
	if err != nil {
		panic(err)
	}
	return kv
}

// [cache.KeyValue.Get] implementation
func (kv *memoryKeyValue[K, V]) Get(ctx context.Context, key K) (V, error) {
	if kv.loader != nil {
		return mapErrNotFound(kv.cache.Get(ctx, key, kv.loader))
	} else {
		return mapHit(kv.cache.GetIfPresent(key))
	}
}

func loaderFunc[K comparable, V any](load cache.LoadFunc[K, V]) otter.LoaderFunc[K, V] {
	if load == nil {
		return nil
	}
	return otter.LoaderFunc[K, V](func(ctx context.Context, key K) (V, error) {
		return mapErrNotFound(load(ctx, key))
	})
}

// [cache.KeyValue.Put] implementation
func (kv *memoryKeyValue[K, V]) Put(ctx context.Context, key K, value V) {
	kv.cache.Set(key, value)
}

// [cache.KeyValue.Delete] implementation
func (kv *memoryKeyValue[K, V]) Delete(ctx context.Context, key K) {
	kv.cache.Invalidate(key)
}

// [cache.KeyValue.Close] implementation
func (kv *memoryKeyValue[K, V]) Close() error {
	return nil
}
