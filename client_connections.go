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
	"time"

	"github.com/qinxin0720/go-nmcli/connection"
)

// --- connections ---------------------------------------------------------------

// Connections returns all saved connection profiles as lightweight handles.
// Each handle method (ID, UUID, Settings, Update, ...) performs a live D-Bus
// call. To list profiles as a table with settings and active connections
// already loaded, use Client.ConnectionViews; to resolve one profile by ID or
// UUID, use Client.ConnectionByID or Client.ConnectionByUUID.
func (c *Client) Connections(ctx context.Context) ([]*Connection, error) {
	return connection.Connections(ctx, c.conn)
}

// ConnectionByID returns the profile whose connection.id is id.
func (c *Client) ConnectionByID(ctx context.Context, id string) (*Connection, error) {
	return connection.ResolveConnection(ctx, c.conn, connection.ByID(id))
}

// ConnectionByUUID returns the profile with the given UUID.
func (c *Client) ConnectionByUUID(ctx context.Context, uuid string) (*Connection, error) {
	return connection.ConnectionByUUID(ctx, c.conn, uuid)
}

// ConnectionViews lists connection profiles the way "nmcli connection show"
// does: one row per profile, carrying the profile handle, its full settings
// and the active connections backed by it. Rows are loaded eagerly, so unlike
// Client.Connections the result needs no follow-up calls.
//
// activeOnly filters to profiles with at least one active connection.
// selectors restrict the listing to the given IDs, UUIDs, paths or active
// paths. An empty order uses nmcli's default active:name:path order; each
// field of a non-empty order maps to an "nmcli connection show --order" key,
// with Reverse corresponding to nmcli's "-" prefix.
//
// Use Client.Connections when lazy handles are enough, and
// Client.ConnectionByID / Client.ConnectionByUUID to resolve a single profile.
func (c *Client) ConnectionViews(ctx context.Context, activeOnly bool, order []ConnectionOrder, selectors ...ConnectionSelector) ([]ConnectionView, error) {
	return connection.ListOrder(ctx, c.conn, activeOnly, order, selectors...)
}

// AddConnection stores a new profile on disk.
func (c *Client) AddConnection(ctx context.Context, settings Settings) (*Connection, error) {
	return connection.Add(ctx, c.conn, settings)
}

// Modify applies setting changes to profile, like "nmcli connection modify".
// Use Client.EnsureConfig or Client.ApplyConfig for typed, idempotent updates.
func (c *Client) Modify(ctx context.Context, profile *Connection, changes ...SettingChange) error {
	if profile == nil {
		return fmt.Errorf("%w: nil connection", ErrInvalidArgs)
	}
	return profile.Modify(ctx, changes...)
}

// Edit atomically updates profile with Update2, the non-interactive equivalent
// of "nmcli connection edit". flags control whether the update is persisted;
// expectedVersion comes from Connection.VersionID and rejects concurrent
// modifications (zero skips the check).
func (c *Client) Edit(ctx context.Context, profile *Connection, flags Update2Flags, expectedVersion uint64, changes ...SettingChange) error {
	if profile == nil {
		return fmt.Errorf("%w: nil connection", ErrInvalidArgs)
	}
	return profile.Edit(ctx, flags, expectedVersion, changes...)
}

// DeleteConnections deletes every profile matching the selectors.
func (c *Client) DeleteConnections(ctx context.Context, selectors ...ConnectionSelector) error {
	return connection.Delete(ctx, c.conn, selectors...)
}

// ReloadConnections reloads all connection profiles from disk.
func (c *Client) ReloadConnections(ctx context.Context) (bool, error) {
	return connection.Reload(ctx, c.conn)
}

// LoadKeyfiles asks NetworkManager to import keyfile profiles from the given
// files, matching "nmcli connection import type keyfile". It returns the paths
// that could not be loaded; an empty result means every file was imported.
// The files must be readable by the NetworkManager process.
func (c *Client) LoadKeyfiles(ctx context.Context, filenames ...string) ([]string, error) {
	if len(filenames) == 0 {
		return nil, fmt.Errorf("%w: no keyfile paths", ErrInvalidArgs)
	}
	_, failures, err := connection.Load(ctx, c.conn, filenames...)
	if err != nil {
		return nil, err
	}
	return failures, nil
}

// Activate activates profile, optionally on a specific interface or device.
func (c *Client) Activate(ctx context.Context, profile *Connection, opts ActivationOptions) (*ActiveConnection, error) {
	if profile == nil {
		return nil, fmt.Errorf("%w: nil connection", ErrInvalidArgs)
	}
	return connection.ActivateBySelector(ctx, c.conn, ByPath(profile.Path), opts)
}

// Deactivate deactivates every active connection backed by profile.
func (c *Client) Deactivate(ctx context.Context, profile *Connection, timeout time.Duration) error {
	if profile == nil {
		return fmt.Errorf("%w: nil connection", ErrInvalidArgs)
	}
	return profile.Deactivate(ctx, timeout)
}

// ConnectProfile activates the saved profile whose connection.id is id,
// waiting until it reaches the activated state. An empty ifname lets
// NetworkManager choose the device; a non-empty ifname restricts activation to
// that interface, and an unknown interface fails with ErrNotFound before
// anything is activated.
//
// It is the convenience form of Client.Activate combined with
// Client.ConnectionByID. Use Client.Activate with a profile handle or
// ActivationOptions for an access point, secrets file or custom timeout.
func (c *Client) ConnectProfile(ctx context.Context, id, ifname string) (*ActiveConnection, error) {
	if id == "" {
		return nil, fmt.Errorf("%w: empty connection id", ErrInvalidArgs)
	}
	profile, err := c.ConnectionByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return c.Activate(ctx, profile, ActivationOptions{Interface: ifname})
}

// --- active connections --------------------------------------------------------

// ActiveConnections returns all active connections.
func (c *Client) ActiveConnections(ctx context.Context) ([]*ActiveConnection, error) {
	return connection.ActiveConnections(ctx, c.conn)
}

// PrimaryConnection returns the primary active connection, if any.
func (c *Client) PrimaryConnection(ctx context.Context) (*ActiveConnection, error) {
	return connection.PrimaryConnection(ctx, c.conn)
}
