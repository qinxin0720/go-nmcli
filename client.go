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

	"github.com/qinxin0720/go-nmcli/core"
)

// Client is the object-oriented entry point to NetworkManager. It owns the
// underlying D-Bus connection and exposes the object graph (devices,
// connections, active connections) without requiring callers to carry a
// *core.Conn through every call.
//
//	The objects returned by a Client hold a reference to the same D-Bus
//	connection and may be used freely. Close must be called only after all
//	in-flight calls have finished; using a Client after Close is an error.
type Client struct {
	conn *core.Conn
}

// NewClient connects to NetworkManager on the system bus and authenticates.
// The returned Client must be closed when done.
func NewClient(ctx context.Context) (*Client, error) {
	conn, err := core.NewWithContext(ctx)
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn}, nil
}

// NewClientWithConn adopts an existing *core.Conn. It is useful for tests and
// for callers that already manage a low-level connection. The Client takes
// ownership and Close will close the connection.
func NewClientWithConn(conn *core.Conn) *Client {
	return &Client{conn: conn}
}

// NewSessionClient connects to the session bus instead of the system bus. It
// is mainly useful for tests and for user-session NetworkManager instances.
// Like NewClient, it does not wait for NetworkManager itself to appear; use
// Client.WaitReady for that.
func NewSessionClient(ctx context.Context) (*Client, error) {
	conn, err := core.NewUserConnection(ctx)
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn}, nil
}

// Close releases the underlying D-Bus connection. It is safe to call more
// than once and on a nil Client. Objects obtained from the Client must not be
// used after Close.
func (c *Client) Close() {
	if c == nil {
		return
	}
	if c.conn != nil {
		c.conn.Close()
	}
}

// Connected reports whether the underlying D-Bus connections are alive. It
// does not prove that the NetworkManager daemon is currently running; use
// WaitReady or Status for that.
func (c *Client) Connected() bool {
	return c != nil && c.conn != nil && c.conn.Connected()
}

// Done is closed when the underlying connection is closed. It lets
// application goroutines stop waiting without polling.
func (c *Client) Done() <-chan struct{} {
	if c == nil || c.conn == nil {
		return nil
	}
	return c.conn.Done()
}

// Conn exposes the underlying *core.Conn. Most callers do not need this; it is
// an escape hatch for the low-level command packages (general, networking,
// radio, connection, device).
func (c *Client) Conn() *core.Conn { return c.conn }
