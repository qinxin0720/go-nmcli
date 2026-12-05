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
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/general"
)

// CheckpointOptions configures CheckpointCreate.
type CheckpointOptions struct {
	// RollbackTimeout automatically rolls the checkpoint back after this
	// duration. Zero means no automatic rollback.
	RollbackTimeout time.Duration
	// Flags are NMCheckpointCreateFlags.
	Flags uint32
}

// Checkpoint is a NetworkManager checkpoint that can roll network
// configuration back after a change.
type Checkpoint struct {
	client *Client
	Path   dbus.ObjectPath
}

// CreateCheckpoint creates a checkpoint for the given devices. An empty
// devices slice checkpoints all devices.
func (c *Client) CreateCheckpoint(ctx context.Context, devices []*Device, opts CheckpointOptions) (*Checkpoint, error) {
	paths := make([]dbus.ObjectPath, 0, len(devices))
	for _, dev := range devices {
		if dev != nil {
			paths = append(paths, dev.Path)
		}
	}
	var seconds uint32
	if opts.RollbackTimeout > 0 {
		seconds = uint32(opts.RollbackTimeout / time.Second)
		if seconds == 0 {
			seconds = 1
		}
	}
	path, err := general.CheckpointCreate(ctx, c.conn, paths, seconds, opts.Flags)
	if err != nil {
		return nil, err
	}
	return &Checkpoint{client: c, Path: path}, nil
}

// Rollback rolls the checkpoint back and returns the per-device results.
func (c *Checkpoint) Rollback(ctx context.Context) (map[string]uint32, error) {
	return general.CheckpointRollback(ctx, c.client.conn, c.Path)
}

// Destroy removes the checkpoint without rolling it back.
func (c *Checkpoint) Destroy(ctx context.Context) error {
	return general.CheckpointDestroy(ctx, c.client.conn, c.Path)
}
