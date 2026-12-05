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
	"fmt"
	"slices"
	"sync"
	"time"
)

// CacheOptions configures the optional read cache returned by Client.Cached.
type CacheOptions struct {
	// TTL is how long a cached entry remains valid. Zero or a negative value
	// keeps entries valid until Invalidate is called.
	TTL time.Duration
}

// CachedClient is an opt-in read-through cache for a Client. It does not
// change the live behavior of Client, Device, Connection or other object
// methods. Writes performed through Client are not observed automatically;
// call Invalidate after a write when immediate consistency is required, or run
// the write through CachedClient.Do, which invalidates the cache afterwards.
//
// Cached values are copies where practical (status structs and slices); the
// returned device/connection handles still point at the live D-Bus objects.
type CachedClient struct {
	client *Client
	ttl    time.Duration

	mu              sync.Mutex
	status          cacheEntry[*StatusSnapshot]
	devices         cacheEntry[[]*Device]
	allDevices      cacheEntry[[]*Device]
	deviceStatus    cacheEntry[[]DeviceStatus]
	wirelessDevices cacheEntry[[]*WirelessDevice]
	connections     cacheEntry[[]*Connection]
	active          cacheEntry[[]*ActiveConnection]
	primary         cacheEntry[*ActiveConnection]
	snapshot        cacheEntry[*Snapshot]
}

type cacheEntry[T any] struct {
	value   T
	loaded  bool
	expires time.Time
}

// Cached returns a read-through cache backed by c. Each CachedClient has its
// own entries; use one shared CachedClient for a shared view.
func (c *Client) Cached(opts CacheOptions) *CachedClient {
	return NewCachedClient(c, opts)
}

// NewCachedClient returns a read-through cache for client. A nil client is
// accepted but cached methods return ErrInvalidArgs.
func NewCachedClient(client *Client, opts CacheOptions) *CachedClient {
	if opts.TTL < 0 {
		opts.TTL = 0
	}
	return &CachedClient{client: client, ttl: opts.TTL}
}

// Client returns the underlying live Client. It is safe to call on a nil
// CachedClient.
func (cc *CachedClient) Client() *Client {
	if cc == nil {
		return nil
	}
	return cc.client
}

// Invalidate clears every cached read.
func (cc *CachedClient) Invalidate() {
	if cc == nil {
		return
	}
	cc.mu.Lock()
	cc.status = cacheEntry[*StatusSnapshot]{}
	cc.devices = cacheEntry[[]*Device]{}
	cc.allDevices = cacheEntry[[]*Device]{}
	cc.deviceStatus = cacheEntry[[]DeviceStatus]{}
	cc.wirelessDevices = cacheEntry[[]*WirelessDevice]{}
	cc.connections = cacheEntry[[]*Connection]{}
	cc.active = cacheEntry[[]*ActiveConnection]{}
	cc.primary = cacheEntry[*ActiveConnection]{}
	cc.snapshot = cacheEntry[*Snapshot]{}
	cc.mu.Unlock()
}

// InvalidateStatus clears cached global status and snapshot data.
func (cc *CachedClient) InvalidateStatus() {
	if cc == nil {
		return
	}
	cc.mu.Lock()
	cc.status = cacheEntry[*StatusSnapshot]{}
	cc.snapshot = cacheEntry[*Snapshot]{}
	cc.mu.Unlock()
}

// InvalidateDevices clears cached device data and snapshots.
func (cc *CachedClient) InvalidateDevices() {
	if cc == nil {
		return
	}
	cc.mu.Lock()
	cc.devices = cacheEntry[[]*Device]{}
	cc.allDevices = cacheEntry[[]*Device]{}
	cc.deviceStatus = cacheEntry[[]DeviceStatus]{}
	cc.wirelessDevices = cacheEntry[[]*WirelessDevice]{}
	cc.snapshot = cacheEntry[*Snapshot]{}
	cc.mu.Unlock()
}

// InvalidateConnections clears cached profiles, active connections and
// snapshots.
func (cc *CachedClient) InvalidateConnections() {
	if cc == nil {
		return
	}
	cc.mu.Lock()
	cc.connections = cacheEntry[[]*Connection]{}
	cc.active = cacheEntry[[]*ActiveConnection]{}
	cc.primary = cacheEntry[*ActiveConnection]{}
	cc.snapshot = cacheEntry[*Snapshot]{}
	cc.mu.Unlock()
}

// Do runs fn against the live Client and then clears every cached read, even
// when fn returns an error. It is the write counterpart of the cached getters:
//
//	cached := client.Cached(nmcli.CacheOptions{})
//	devices, _ := cached.Devices(ctx) // cached
//	err := cached.Do(func(live *nmcli.Client) error {
//		_, err := live.AddEthernet(ctx, nmcli.EthernetConfig{ID: "eth0"})
//		return err
//	})
//	devices, _ = cached.Devices(ctx) // re-read from NetworkManager
//
// Use one of the Invalidate* methods instead when only part of the cache is
// affected.
func (cc *CachedClient) Do(fn func(*Client) error) error {
	client, err := cc.reader()
	if err != nil {
		return err
	}
	if fn == nil {
		return fmt.Errorf("%w: nil function", ErrInvalidArgs)
	}
	defer cc.Invalidate()
	return fn(client)
}

// Status returns cached global status.
func (cc *CachedClient) Status(ctx context.Context) (*StatusSnapshot, error) {
	client, err := cc.reader()
	if err != nil {
		return nil, err
	}
	return cachedValue(ctx, &cc.mu, &cc.status, cc.ttl, cloneStatus, client.Status)
}

// Devices returns cached realised devices.
func (cc *CachedClient) Devices(ctx context.Context) ([]*Device, error) {
	client, err := cc.reader()
	if err != nil {
		return nil, err
	}
	return cachedValue(ctx, &cc.mu, &cc.devices, cc.ttl,
		func(v []*Device) []*Device { return slices.Clone(v) }, client.Devices)
}

// AllDevices returns cached devices including placeholders.
func (cc *CachedClient) AllDevices(ctx context.Context) ([]*Device, error) {
	client, err := cc.reader()
	if err != nil {
		return nil, err
	}
	return cachedValue(ctx, &cc.mu, &cc.allDevices, cc.ttl,
		func(v []*Device) []*Device { return slices.Clone(v) }, client.AllDevices)
}

// DeviceStatus returns cached nmcli-style device status rows.
func (cc *CachedClient) DeviceStatus(ctx context.Context) ([]DeviceStatus, error) {
	client, err := cc.reader()
	if err != nil {
		return nil, err
	}
	return cachedValue(ctx, &cc.mu, &cc.deviceStatus, cc.ttl,
		func(v []DeviceStatus) []DeviceStatus { return slices.Clone(v) }, client.DeviceStatus)
}

// WirelessDevices returns cached Wi-Fi devices.
func (cc *CachedClient) WirelessDevices(ctx context.Context) ([]*WirelessDevice, error) {
	client, err := cc.reader()
	if err != nil {
		return nil, err
	}
	return cachedValue(ctx, &cc.mu, &cc.wirelessDevices, cc.ttl,
		func(v []*WirelessDevice) []*WirelessDevice { return slices.Clone(v) }, client.WirelessDevices)
}

// Connections returns cached saved connection profiles.
func (cc *CachedClient) Connections(ctx context.Context) ([]*Connection, error) {
	client, err := cc.reader()
	if err != nil {
		return nil, err
	}
	return cachedValue(ctx, &cc.mu, &cc.connections, cc.ttl,
		func(v []*Connection) []*Connection { return slices.Clone(v) }, client.Connections)
}

// ActiveConnections returns cached active connections.
func (cc *CachedClient) ActiveConnections(ctx context.Context) ([]*ActiveConnection, error) {
	client, err := cc.reader()
	if err != nil {
		return nil, err
	}
	return cachedValue(ctx, &cc.mu, &cc.active, cc.ttl,
		func(v []*ActiveConnection) []*ActiveConnection { return slices.Clone(v) }, client.ActiveConnections)
}

// PrimaryConnection returns the cached primary active connection. Absence is
// not cached, because it is represented as ErrNotFound rather than a value.
func (cc *CachedClient) PrimaryConnection(ctx context.Context) (*ActiveConnection, error) {
	client, err := cc.reader()
	if err != nil {
		return nil, err
	}
	return cachedValue(ctx, &cc.mu, &cc.primary, cc.ttl, cloneActiveConnection, client.PrimaryConnection)
}

// Snapshot returns a cached status/device/profile snapshot.
func (cc *CachedClient) Snapshot(ctx context.Context) (*Snapshot, error) {
	client, err := cc.reader()
	if err != nil {
		return nil, err
	}
	return cachedValue(ctx, &cc.mu, &cc.snapshot, cc.ttl, cloneSnapshot, client.Snapshot)
}

func (cc *CachedClient) reader() (*Client, error) {
	if cc == nil || cc.client == nil {
		return nil, fmt.Errorf("%w: nil cached client", ErrInvalidArgs)
	}
	return cc.client, nil
}

func cachedValue[T any](ctx context.Context, mu *sync.Mutex, entry *cacheEntry[T], ttl time.Duration, clone func(T) T, load func(context.Context) (T, error)) (T, error) {
	now := time.Now()
	mu.Lock()
	if entry.loaded && (ttl <= 0 || now.Before(entry.expires)) {
		value := entry.value
		mu.Unlock()
		return clone(value), nil
	}
	mu.Unlock()

	value, err := load(ctx)
	if err != nil {
		var zero T
		return zero, err
	}

	mu.Lock()
	entry.value = value
	entry.loaded = true
	if ttl > 0 {
		entry.expires = time.Now().Add(ttl)
	} else {
		entry.expires = time.Time{}
	}
	mu.Unlock()
	return clone(value), nil
}

func cloneStatus(v *StatusSnapshot) *StatusSnapshot {
	if v == nil {
		return nil
	}
	out := *v
	return &out
}

func cloneActiveConnection(v *ActiveConnection) *ActiveConnection {
	if v == nil {
		return nil
	}
	out := *v
	return &out
}

func cloneSnapshot(v *Snapshot) *Snapshot {
	if v == nil {
		return nil
	}
	out := *v
	if v.Status != nil {
		status := *v.Status
		out.Status = &status
	}
	out.Devices = slices.Clone(v.Devices)
	out.Connections = slices.Clone(v.Connections)
	out.ActiveConnections = slices.Clone(v.ActiveConnections)
	out.Primary = cloneActiveConnection(v.Primary)
	return &out
}
