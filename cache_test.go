// Copyright 2026 The go-nmcli Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package nmcli

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/qinxin0720/go-nmcli/core"
	"github.com/qinxin0720/go-nmcli/internal/nmfake"
)

func TestCachedValueTTL(t *testing.T) {
	var (
		mu    sync.Mutex
		entry cacheEntry[int]
		calls int
	)
	load := func(context.Context) (int, error) {
		calls++
		return calls, nil
	}
	clone := func(v int) int { return v }
	ctx := context.Background()

	if got, err := cachedValue(ctx, &mu, &entry, 20*time.Millisecond, clone, load); err != nil || got != 1 {
		t.Fatalf("first read = %d, %v; want 1, nil", got, err)
	}
	if got, err := cachedValue(ctx, &mu, &entry, 20*time.Millisecond, clone, load); err != nil || got != 1 {
		t.Fatalf("second read = %d, %v; want cached 1, nil", got, err)
	}
	time.Sleep(40 * time.Millisecond)
	if got, err := cachedValue(ctx, &mu, &entry, 20*time.Millisecond, clone, load); err != nil || got != 2 {
		t.Fatalf("read after TTL = %d, %v; want 2, nil", got, err)
	}
}

func TestCachedValueWithoutTTL(t *testing.T) {
	var (
		mu    sync.Mutex
		entry cacheEntry[int]
		calls int
	)
	load := func(context.Context) (int, error) {
		calls++
		return calls, nil
	}
	for i := 0; i < 3; i++ {
		if got, err := cachedValue(context.Background(), &mu, &entry, 0, func(v int) int { return v }, load); err != nil || got != 1 {
			t.Fatalf("read %d = %d, %v; want cached 1, nil", i, got, err)
		}
	}
	if calls != 1 {
		t.Fatalf("loader called %d times, want 1", calls)
	}
}

func TestCachedValueDoesNotCacheErrors(t *testing.T) {
	var (
		mu    sync.Mutex
		entry cacheEntry[int]
		calls int
	)
	sentinel := errors.New("temporary failure")
	load := func(context.Context) (int, error) {
		calls++
		if calls == 1 {
			return 0, sentinel
		}
		return calls, nil
	}
	ctx := context.Background()

	if _, err := cachedValue(ctx, &mu, &entry, time.Minute, func(v int) int { return v }, load); !errors.Is(err, sentinel) {
		t.Fatalf("first error = %v, want %v", err, sentinel)
	}
	if got, err := cachedValue(ctx, &mu, &entry, time.Minute, func(v int) int { return v }, load); err != nil || got != 2 {
		t.Fatalf("read after error = %d, %v; want 2, nil", got, err)
	}
	if got, err := cachedValue(ctx, &mu, &entry, time.Minute, func(v int) int { return v }, load); err != nil || got != 2 {
		t.Fatalf("cached read = %d, %v; want 2, nil", got, err)
	}
	if calls != 2 {
		t.Fatalf("loader called %d times, want 2", calls)
	}
}

func TestCachedValueClones(t *testing.T) {
	var (
		mu    sync.Mutex
		entry cacheEntry[[]int]
	)
	load := func(context.Context) ([]int, error) {
		return []int{1, 2}, nil
	}
	clone := func(v []int) []int {
		return append([]int(nil), v...)
	}
	ctx := context.Background()

	first, err := cachedValue(ctx, &mu, &entry, time.Minute, clone, load)
	if err != nil {
		t.Fatal(err)
	}
	first[0] = 99

	second, err := cachedValue(ctx, &mu, &entry, time.Minute, clone, load)
	if err != nil {
		t.Fatal(err)
	}
	if second[0] != 1 {
		t.Fatalf("cached value was mutated through returned slice: %v", second)
	}
}

func TestCachedClientInvalidate(t *testing.T) {
	cc := &CachedClient{ttl: time.Minute}
	cc.status = cacheEntry[*StatusSnapshot]{loaded: true, value: &StatusSnapshot{}}
	cc.devices = cacheEntry[[]*Device]{loaded: true}
	cc.allDevices = cacheEntry[[]*Device]{loaded: true}
	cc.deviceStatus = cacheEntry[[]DeviceStatus]{loaded: true}
	cc.wirelessDevices = cacheEntry[[]*WirelessDevice]{loaded: true}
	cc.connections = cacheEntry[[]*Connection]{loaded: true}
	cc.active = cacheEntry[[]*ActiveConnection]{loaded: true}
	cc.primary = cacheEntry[*ActiveConnection]{loaded: true}
	cc.snapshot = cacheEntry[*Snapshot]{loaded: true}

	cc.Invalidate()

	if cc.status.loaded || cc.devices.loaded || cc.allDevices.loaded ||
		cc.deviceStatus.loaded || cc.wirelessDevices.loaded ||
		cc.connections.loaded || cc.active.loaded || cc.primary.loaded ||
		cc.snapshot.loaded {
		t.Fatal("Invalidate did not clear every cache entry")
	}
}

func TestCachedClientNilClient(t *testing.T) {
	cc := NewCachedClient(nil, CacheOptions{TTL: -time.Second})
	if cc.ttl != 0 {
		t.Fatalf("negative TTL = %v, want 0", cc.ttl)
	}
	if _, err := cc.Status(context.Background()); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("Status error = %v, want ErrInvalidArgs", err)
	}
	if cc.Client() != nil {
		t.Fatal("Client() should be nil")
	}
	var nilClient *CachedClient
	nilClient.Invalidate()
	nilClient.InvalidateStatus()
	nilClient.InvalidateDevices()
	nilClient.InvalidateConnections()
	if nilClient.Client() != nil {
		t.Fatal("nil CachedClient.Client() should be nil")
	}
}

func TestCachedClientDoInvalidates(t *testing.T) {
	ctx := context.Background()
	bus := nmfake.NewBus()
	client := NewClientWithConn(bus.Conn())
	defer client.Close()
	cached := client.Cached(CacheOptions{})

	devices, err := cached.Devices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 0 {
		t.Fatalf("initial Devices = %v, want none", devices)
	}

	// A write through Do must be visible to the next cached read.
	err = cached.Do(func(live *Client) error {
		bus.AddDevice("br0", uint32(core.DeviceTypeBridge))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	devices, err = cached.Devices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 {
		t.Fatalf("Devices after Do = %v, want one", devices)
	}
}

func TestCachedClientDoInvalidatesOnError(t *testing.T) {
	ctx := context.Background()
	bus := nmfake.NewBus()
	client := NewClientWithConn(bus.Conn())
	defer client.Close()
	cached := client.Cached(CacheOptions{})

	if _, err := cached.Devices(ctx); err != nil {
		t.Fatal(err)
	}

	sentinel := errors.New("write failed")
	err := cached.Do(func(live *Client) error {
		bus.AddDevice("br1", uint32(core.DeviceTypeBridge))
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("Do error = %v, want %v", err, sentinel)
	}

	// The cache is cleared even though fn failed.
	devices, err := cached.Devices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 {
		t.Fatalf("Devices after failed Do = %v, want one", devices)
	}
}

func TestCachedClientDoValidation(t *testing.T) {
	var nilCached *CachedClient
	if err := nilCached.Do(func(*Client) error { return nil }); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("nil CachedClient: err = %v, want ErrInvalidArgs", err)
	}

	client := NewClientWithConn(nmfake.NewBus().Conn())
	defer client.Close()
	if err := client.Cached(CacheOptions{}).Do(nil); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("nil function: err = %v, want ErrInvalidArgs", err)
	}
}
