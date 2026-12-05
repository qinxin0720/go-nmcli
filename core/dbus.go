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

package core

import (
	"context"
	"os"
	"strconv"
	"sync"

	"github.com/godbus/dbus/v5"
)

const (
	dbusDest             = "org.freedesktop.NetworkManager"
	dbusManagerPath      = "/org/freedesktop/NetworkManager"
	dbusSettingsPath     = "/org/freedesktop/NetworkManager/Settings"
	dbusAgentManagerPath = "/org/freedesktop/NetworkManager/AgentManager"

	dbusManagerInterface            = "org.freedesktop.NetworkManager"
	dbusSettingsInterface           = "org.freedesktop.NetworkManager.Settings"
	dbusSettingsConnectionInterface = "org.freedesktop.NetworkManager.Settings.Connection"
	dbusDeviceInterface             = "org.freedesktop.NetworkManager.Device"
	dbusWirelessInterface           = "org.freedesktop.NetworkManager.Device.Wireless"
	dbusAccessPointInterface        = "org.freedesktop.NetworkManager.AccessPoint"
	dbusActiveInterface             = "org.freedesktop.NetworkManager.Connection.Active"
	dbusAgentManagerInterface       = "org.freedesktop.NetworkManager.AgentManager"
	dbusPropertiesInterface         = "org.freedesktop.DBus.Properties"

	noObject     = dbus.ObjectPath("/")
	signalBuffer = 100
)

// Exported aliases for command subpackages.
const (
	Dest                        = dbusDest
	ManagerPath                 = dbusManagerPath
	SettingsPath                = dbusSettingsPath
	AgentManagerPath            = dbusAgentManagerPath
	ManagerInterface            = dbusManagerInterface
	SettingsInterface           = dbusSettingsInterface
	SettingsConnectionInterface = dbusSettingsConnectionInterface
	DeviceInterface             = dbusDeviceInterface
	WirelessInterface           = dbusWirelessInterface
	AccessPointInterface        = dbusAccessPointInterface
	ActiveInterface             = dbusActiveInterface
	AgentManagerInterface       = dbusAgentManagerInterface
	PropertiesInterface         = dbusPropertiesInterface
	NoObject                    = noObject
	SignalBuffer                = signalBuffer
)

// Conn is a connection to NetworkManager's D-Bus endpoint.
//
// Like go-systemd's dbus.Conn, it keeps two private connections: one for
// method calls and one exclusively for signals.  This prevents a slow signal
// consumer from blocking method calls.
type Conn struct {
	// sysconn/sysobj are only used to call D-Bus methods.
	sysconn *dbus.Conn
	sysobj  dbus.BusObject

	// sigconn is only used to receive D-Bus signals.
	sigconn *dbus.Conn

	// settingsObj is the /org/freedesktop/NetworkManager/Settings object.
	settingsObj dbus.BusObject

	// objectResolver builds a BusObject for paths other than the manager and
	// Settings objects when sysconn is nil (i.e. Conns built for tests via
	// NewWithResolver). It is nil for production Conns.
	objectResolver func(dbus.ObjectPath) dbus.BusObject

	mu     sync.Mutex
	closed bool
	done   chan struct{}
}

// NewWithObjects builds a Conn from caller-supplied D-Bus objects. It is
// primarily useful for tests and custom transports. The returned Conn has no
// signal connection, but Close is still safe to call.
func NewWithObjects(sysObj, settingsObj dbus.BusObject) *Conn {
	return &Conn{sysobj: sysObj, settingsObj: settingsObj, done: make(chan struct{})}
}

// NewWithResolver is like NewWithObjects but also supplies a resolver for
// arbitrary object paths. It is the seam used by the in-memory fake in
// internal/nmfake: every ObjectAt call for a path other than the manager or
// Settings object delegates to resolver. Production code never uses it.
func NewWithResolver(sysObj, settingsObj dbus.BusObject, resolver func(dbus.ObjectPath) dbus.BusObject) *Conn {
	return &Conn{sysobj: sysObj, settingsObj: settingsObj, objectResolver: resolver, done: make(chan struct{})}
}

// New establishes a private connection to the system bus and authenticates.
// Callers should call Close when done with the connection.
func New() (*Conn, error) {
	return NewWithContext(context.Background())
}

// NewWithContext is like New but uses ctx while connecting and authenticating.
func NewWithContext(ctx context.Context) (*Conn, error) {
	return NewConnection(func() (*dbus.Conn, error) {
		return dbusAuthHelloConnection(ctx, dbus.SystemBusPrivate)
	})
}

// NewUserConnection establishes a connection to the session bus.  This is
// mainly useful when talking to a user session's NetworkManager instance.
func NewUserConnection(ctx context.Context) (*Conn, error) {
	return NewConnection(func() (*dbus.Conn, error) {
		return dbusAuthHelloConnection(ctx, dbus.SessionBusPrivate)
	})
}

// NewConnection establishes a connection to a bus using a caller-supplied
// function.  The function may be called multiple times and must return fully
// initialised connections (Auth and Hello already done).
func NewConnection(dialBus func() (*dbus.Conn, error)) (*Conn, error) {
	sysconn, err := dialBus()
	if err != nil {
		return nil, err
	}

	sigconn, err := dialBus()
	if err != nil {
		sysconn.Close()
		return nil, err
	}

	c := &Conn{
		sysconn:     sysconn,
		sysobj:      managerObject(sysconn),
		sigconn:     sigconn,
		settingsObj: settingsObject(sysconn),
		done:        make(chan struct{}),
	}

	for _, rule := range signalMatchRules {
		if err := sigconn.BusObject().Call(dbusObjectManagerInterfaceAddMatch, 0, rule).Store(); err != nil {
			sysconn.Close()
			sigconn.Close()
			return nil, err
		}
	}

	return c, nil
}

// signalMatchRules scopes every signal subscription to NetworkManager. Without
// the sender and path_namespace restrictions, PropertiesChanged signals from
// unrelated services on the system bus would leak into Client event streams.
var signalMatchRules = []string{
	signalMatchRule(dbusManagerInterface),
	signalMatchRule(dbusDeviceInterface),
	signalMatchRule(dbusWirelessInterface),
	signalMatchRule(dbusSettingsInterface),
	signalMatchRule(dbusSettingsConnectionInterface),
	signalMatchRule(dbusActiveInterface),
	signalMatchRule(dbusPropertiesInterface),
}

func signalMatchRule(iface string) string {
	return "type='signal',sender='" + dbusDest + "',path_namespace='" + dbusManagerPath +
		"',interface='" + iface + "'"
}

// dbusObjectManagerInterfaceAddMatch is the well-known AddMatch method on the
// bus daemon object.  Kept as a constant to avoid scattering the string.
const dbusObjectManagerInterfaceAddMatch = "org.freedesktop.DBus.AddMatch"

// Close closes both underlying D-Bus connections and all subscriptions.
// It is safe to call Close more than once.
func (c *Conn) Close() {
	if c == nil {
		return
	}

	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	if c.done != nil {
		close(c.done)
	}
	c.mu.Unlock()

	if c.sigconn != nil {
		c.sigconn.Close()
	}
	if c.sysconn != nil {
		c.sysconn.Close()
	}
}

// Done is closed when the connection is closed. It lets subscriptions shut
// down without polling the underlying D-Bus connections.
func (c *Conn) Done() <-chan struct{} {
	if c == nil || c.done == nil {
		return nil
	}
	return c.done
}

// Connected reports whether both underlying connections are alive.
func (c *Conn) Connected() bool {
	if c == nil {
		return false
	}
	if c.sysconn == nil || c.sigconn == nil {
		return false
	}
	return c.sysconn.Connected() && c.sigconn.Connected()
}

// SysObj returns the manager object used for method calls.
func (c *Conn) SysObj() dbus.BusObject { return c.sysobj }

// SettingsObj returns the Settings object used for method calls.
func (c *Conn) SettingsObj() dbus.BusObject { return c.settingsObj }

// ObjectAt returns a BusObject for path on the NetworkManager service.
func (c *Conn) ObjectAt(path dbus.ObjectPath) dbus.BusObject {
	// NewWithObjects callers supply the manager and Settings objects without
	// a live bus connection. Reuse them when the requested path matches.
	switch path {
	case dbus.ObjectPath(dbusManagerPath):
		if c.sysobj != nil {
			return c.sysobj
		}
	case dbus.ObjectPath(dbusSettingsPath):
		if c.settingsObj != nil {
			return c.settingsObj
		}
	}
	if c.sysconn == nil {
		if c.objectResolver != nil {
			return c.objectResolver(path)
		}
		return nil
	}
	return c.sysconn.Object(dbusDest, path)
}

// SignalConn returns the private connection used for signal subscriptions.
func (c *Conn) SignalConn() *dbus.Conn { return c.sigconn }

// SignalSubscribe registers ch to receive D-Bus signals on the signal
// connection. It is a no-op when the Conn has no signal transport (Conns built
// via NewWithObjects/NewWithResolver), so callers that also poll — such as
// WaitForActivation and ActiveConnection.WaitForState — keep working under
// fakes. Production Conns always have a signal connection.
func (c *Conn) SignalSubscribe(ch chan *dbus.Signal) {
	if c == nil || c.sigconn == nil {
		return
	}
	c.sigconn.Signal(ch)
}

// SignalUnsubscribe is the removal counterpart to SignalSubscribe and is
// likewise nil-safe.
func (c *Conn) SignalUnsubscribe(ch chan *dbus.Signal) {
	if c == nil || c.sigconn == nil {
		return
	}
	c.sigconn.RemoveSignal(ch)
}

// Export publishes v on the bus at path under iface. Passing nil removes the
// export. It is used by the agent package to expose D-Bus interfaces such as
// org.freedesktop.NetworkManager.SecretAgent; it fails with ErrClosed when the
// Conn has no bus connection (for example a Conn built for tests).
func (c *Conn) Export(v any, path dbus.ObjectPath, iface string) error {
	if c == nil || c.sysconn == nil {
		return ErrClosed
	}
	return c.sysconn.Export(v, path, iface)
}

func managerObject(conn *dbus.Conn) dbus.BusObject {
	return conn.Object(dbusDest, dbus.ObjectPath(dbusManagerPath))
}

func settingsObject(conn *dbus.Conn) dbus.BusObject {
	return conn.Object(dbusDest, dbus.ObjectPath(dbusSettingsPath))
}

func dbusAuthConnection(ctx context.Context, createBus func(opts ...dbus.ConnOption) (*dbus.Conn, error)) (*dbus.Conn, error) {
	conn, err := createBus(dbus.WithContext(ctx))
	if err != nil {
		return nil, err
	}

	// Only use EXTERNAL and hardcode the uid to avoid a username lookup.
	methods := []dbus.Auth{dbus.AuthExternal(strconv.Itoa(os.Getuid()))}
	if err := conn.Auth(methods); err != nil {
		conn.Close()
		return nil, err
	}

	return conn, nil
}

func dbusAuthHelloConnection(ctx context.Context, createBus func(opts ...dbus.ConnOption) (*dbus.Conn, error)) (*dbus.Conn, error) {
	conn, err := dbusAuthConnection(ctx, createBus)
	if err != nil {
		return nil, err
	}
	if err := conn.Hello(); err != nil {
		conn.Close()
		return nil, err
	}
	return conn, nil
}
