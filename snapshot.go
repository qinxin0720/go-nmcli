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
)

// Snapshot is a consistent-enough read of the manager and its object graph.
// It is a sequence of live D-Bus reads, not a cached view; the network may
// change while it is being built.
type Snapshot struct {
	Status            *StatusSnapshot
	Devices           []*Device
	Connections       []*Connection
	ActiveConnections []*ActiveConnection
	Primary           *ActiveConnection
}

// Snapshot reads global status, devices, profiles and active connections
// concurrently. Primary is nil when there is no primary connection.
func (c *Client) Snapshot(ctx context.Context) (*Snapshot, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
		status   *StatusSnapshot
		devices  []*Device
		conns    []*Connection
		active   []*ActiveConnection
		primary  *ActiveConnection
	)

	fail := func(err error) {
		if err == nil {
			return
		}
		mu.Lock()
		if firstErr == nil {
			firstErr = err
			cancel()
		}
		mu.Unlock()
	}

	wg.Add(5)
	go func() {
		defer wg.Done()
		v, err := c.Status(ctx)
		if err != nil {
			fail(err)
			return
		}
		status = v
	}()
	go func() {
		defer wg.Done()
		v, err := c.Devices(ctx)
		if err != nil {
			fail(err)
			return
		}
		devices = v
	}()
	go func() {
		defer wg.Done()
		v, err := c.Connections(ctx)
		if err != nil {
			fail(err)
			return
		}
		conns = v
	}()
	go func() {
		defer wg.Done()
		v, err := c.ActiveConnections(ctx)
		if err != nil {
			fail(err)
			return
		}
		active = v
	}()
	go func() {
		defer wg.Done()
		v, err := c.PrimaryConnection(ctx)
		if err != nil {
			if !errors.Is(err, ErrNotFound) {
				fail(err)
			}
			return
		}
		primary = v
	}()

	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	return &Snapshot{
		Status:            status,
		Devices:           devices,
		Connections:       conns,
		ActiveConnections: active,
		Primary:           primary,
	}, nil
}
