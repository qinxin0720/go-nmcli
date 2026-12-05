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

package connection

import (
	"context"
	"fmt"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
)

// ActiveConnection represents an activation attempt or live connection
// (org.freedesktop.NetworkManager.Connection.Active).
type ActiveConnection struct {
	c    *Conn
	Path dbus.ObjectPath
}

// ActiveConnection returns a handle for an existing active connection path.
func NewActiveConnection(c *core.Conn, path dbus.ObjectPath) *ActiveConnection {
	return &ActiveConnection{c: c, Path: path}
}

// ActiveConnections lists all active connections.
func ActiveConnections(ctx context.Context, c *core.Conn) ([]*ActiveConnection, error) {
	p, err := core.GetProperty(ctx, c, dbus.ObjectPath(core.ManagerPath), core.ManagerInterface, "ActiveConnections")
	if err != nil {
		return nil, err
	}
	paths, err := variantAs[[]dbus.ObjectPath](p)
	if err != nil {
		return nil, err
	}
	out := make([]*ActiveConnection, 0, len(paths))
	for _, path := range paths {
		out = append(out, NewActiveConnection(c, path))
	}
	return out, nil
}

// PrimaryConnection returns the primary active connection, if any.
func PrimaryConnection(ctx context.Context, c *core.Conn) (*ActiveConnection, error) {
	p, err := core.GetProperty(ctx, c, dbus.ObjectPath(core.ManagerPath), core.ManagerInterface, "PrimaryConnection")
	if err != nil {
		return nil, err
	}
	path, err := variantAs[dbus.ObjectPath](p)
	if err != nil {
		return nil, err
	}
	if path == "" || path == noObject {
		return nil, ErrNotFound
	}
	return NewActiveConnection(c, path), nil
}

// Properties returns all properties of the active connection.
func (a *ActiveConnection) Properties(ctx context.Context) (map[string]any, error) {
	return getProperties(ctx, a.c, a.Path, dbusActiveInterface)
}

// State returns the active connection state.
func (a *ActiveConnection) State(ctx context.Context) (ActiveConnectionState, error) {
	p, err := getProperty(ctx, a.c, a.Path, dbusActiveInterface, "State")
	if err != nil {
		return ActiveStateUnknown, err
	}
	v, err := variantAs[uint32](p)
	return ActiveConnectionState(v), err
}

// Profile returns the settings profile path backing this active connection.
func (a *ActiveConnection) Profile(ctx context.Context) (dbus.ObjectPath, error) {
	p, err := getProperty(ctx, a.c, a.Path, dbusActiveInterface, "Connection")
	if err != nil {
		return "", err
	}
	return variantAs[dbus.ObjectPath](p)
}

// ID returns the profile ID of the active connection.
func (a *ActiveConnection) ID(ctx context.Context) (string, error) {
	p, err := getProperty(ctx, a.c, a.Path, dbusActiveInterface, "Id")
	if err != nil {
		return "", err
	}
	return variantAs[string](p)
}

// UUID returns the profile UUID of the active connection.
func (a *ActiveConnection) UUID(ctx context.Context) (string, error) {
	p, err := getProperty(ctx, a.c, a.Path, dbusActiveInterface, "Uuid")
	if err != nil {
		return "", err
	}
	return variantAs[string](p)
}

// Devices returns the device paths participating in this connection.
func (a *ActiveConnection) Devices(ctx context.Context) ([]dbus.ObjectPath, error) {
	p, err := getProperty(ctx, a.c, a.Path, dbusActiveInterface, "Devices")
	if err != nil {
		return nil, err
	}
	return variantAs[[]dbus.ObjectPath](p)
}

// IP4Config returns the path of the IPv4 configuration object.
func (a *ActiveConnection) IP4Config(ctx context.Context) (dbus.ObjectPath, error) {
	p, err := getProperty(ctx, a.c, a.Path, dbusActiveInterface, "Ip4Config")
	if err != nil {
		return "", err
	}
	return variantAs[dbus.ObjectPath](p)
}

// IP6Config returns the path of the IPv6 configuration object.
func (a *ActiveConnection) IP6Config(ctx context.Context) (dbus.ObjectPath, error) {
	p, err := getProperty(ctx, a.c, a.Path, dbusActiveInterface, "Ip6Config")
	if err != nil {
		return "", err
	}
	return variantAs[dbus.ObjectPath](p)
}

// Deactivate tears down the connection.
func (a *ActiveConnection) Deactivate(ctx context.Context) error {
	return DeactivateConnection(ctx, a.c, a.Path)
}

// WaitForState waits until the active connection reaches one of states.  It
// listens on the dedicated signal connection, so it does not interfere with
// subscriptions created via Conn.Subscribe.
func (a *ActiveConnection) WaitForState(ctx context.Context, timeout time.Duration, states ...ActiveConnectionState) error {
	if len(states) == 0 {
		return fmt.Errorf("nmcli: WaitForState: no states requested")
	}

	// The connection may have reached the target state before we registered
	// the signal channel. Check first.
	if cur, err := a.State(ctx); err == nil {
		for _, want := range states {
			if cur == want {
				return nil
			}
		}
		if cur == ActiveStateDeactivated {
			return fmt.Errorf("nmcli: active connection %s is deactivated", a.Path)
		}
	}

	ch := make(chan *dbus.Signal, signalBuffer)
	a.c.SignalSubscribe(ch)
	defer a.c.SignalUnsubscribe(ch)

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	for {
		select {
		case sig := <-ch:
			if sig == nil || sig.Name != dbusActiveInterface+".StateChanged" || sig.Path != a.Path {
				continue
			}
			state, ok := bodyUint32(sig, 0)
			if !ok {
				continue
			}
			got := ActiveConnectionState(state)
			for _, want := range states {
				if got == want {
					return nil
				}
			}
			if got == ActiveStateDeactivated {
				return fmt.Errorf("nmcli: active connection %s deactivated", a.Path)
			}
		case <-ctx.Done():
			return fmt.Errorf("nmcli: waiting for active connection %s: %w", a.Path, ctx.Err())
		}
	}
}

// waitForActivation waits until an active connection backed by profile
// reaches Activated (or fails with Deactivated). NetworkManager may replace
// the transient ActiveConnection object returned by AddAndActivateConnection
// during activation, so matching by profile path is more reliable than
// matching by the initial active path.
func WaitForActivation(ctx context.Context, c *core.Conn, profile dbus.ObjectPath, timeout time.Duration) (*ActiveConnection, error) {
	if timeout <= 0 {
		// Match nmcli's default --wait timeout for "connection up".
		timeout = deadlineTimeout(ctx, 90*time.Second)
	}

	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ch := make(chan *dbus.Signal, signalBuffer)
	c.SignalSubscribe(ch)
	defer c.SignalUnsubscribe(ch)

	match := func(path dbus.ObjectPath, state ActiveConnectionState) (bool, *ActiveConnection, error) {
		if state != ActiveStateActivated && state != ActiveStateDeactivated {
			return false, nil, nil
		}
		active := NewActiveConnection(c, path)
		p, err := active.Profile(waitCtx)
		if err != nil || p != profile {
			return false, nil, nil
		}
		if state == ActiveStateDeactivated {
			return true, nil, fmt.Errorf("nmcli: activation of profile %s deactivated", profile)
		}
		return true, active, nil
	}

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case sig := <-ch:
			if sig == nil || sig.Name != dbusActiveInterface+".StateChanged" {
				continue
			}
			state, ok := bodyUint32(sig, 0)
			if !ok {
				continue
			}
			done, active, err := match(sig.Path, ActiveConnectionState(state))
			if !done {
				continue
			}
			return active, err

		case <-ticker.C:
			actives, err := ActiveConnections(waitCtx, c)
			if err != nil {
				continue
			}
			for _, active := range actives {
				state, err := active.State(waitCtx)
				if err != nil {
					continue
				}
				done, matched, err := match(active.Path, state)
				if !done {
					continue
				}
				return matched, err
			}

		case <-waitCtx.Done():
			return nil, fmt.Errorf("nmcli: waiting for activation of %s: %w", profile, waitCtx.Err())
		}
	}
}

// deadlineTimeout returns the smaller of fallback and the time remaining
// until ctx's deadline.  The result is never negative.
func deadlineTimeout(ctx context.Context, fallback time.Duration) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return 0
		}
		if remaining < fallback {
			return remaining
		}
	}
	return fallback
}
