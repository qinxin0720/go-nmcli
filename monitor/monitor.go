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

// Package monitor implements the "nmcli monitor" command group. It turns
// NetworkManager D-Bus signals into typed events.
package monitor

import (
	"context"
	"fmt"
	"sync"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
)

// Event types are shared with the other command groups through core.
type (
	Event                   = core.Event
	StateChangedEvent       = core.StateChangedEvent
	DeviceAddedEvent        = core.DeviceAddedEvent
	DeviceRemovedEvent      = core.DeviceRemovedEvent
	DeviceStateChangedEvent = core.DeviceStateChangedEvent
	ConnectionAddedEvent    = core.ConnectionAddedEvent
	ConnectionRemovedEvent  = core.ConnectionRemovedEvent
	ConnectionUpdatedEvent  = core.ConnectionUpdatedEvent
	ActiveStateChangedEvent = core.ActiveStateChangedEvent
	AccessPointAddedEvent   = core.AccessPointAddedEvent
	AccessPointRemovedEvent = core.AccessPointRemovedEvent
	PropertiesChangedEvent  = core.PropertiesChangedEvent
)

// ErrChannelFull is returned when a subscriber cannot keep up with events.
var ErrChannelFull = core.ErrChannelFull

type subscription struct {
	mu     sync.Mutex
	closed bool
	done   chan struct{}
	stop   chan struct{}

	events chan Event
	errs   chan error
	filter func(Event) bool
}

func newSubscription(filter func(Event) bool) *subscription {
	return &subscription{
		done:   make(chan struct{}),
		stop:   make(chan struct{}),
		events: make(chan Event, core.SignalBuffer),
		errs:   make(chan error, core.SignalBuffer),
		filter: filter,
	}
}

func (s *subscription) publish(ev Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	select {
	case s.events <- ev:
	default:
		select {
		case s.errs <- ErrChannelFull:
		default:
		}
	}
}

func (s *subscription) publishErr(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	select {
	case s.errs <- err:
	default:
	}
}

func (s *subscription) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.closed = true
	close(s.done)
	close(s.stop)
	close(s.events)
	close(s.errs)
}

// Subscribe delivers all NetworkManager events to the returned channels. The
// channels close when ctx is cancelled or the connection is closed.
func Subscribe(ctx context.Context, c *core.Conn) (<-chan Event, <-chan error, error) {
	return SubscribeWithFilter(ctx, c, nil)
}

// SubscribeWithFilter is like Subscribe but only delivers events accepted by
// filter. A nil filter accepts everything.
func SubscribeWithFilter(ctx context.Context, c *core.Conn, filter func(Event) bool) (<-chan Event, <-chan error, error) {
	if c == nil || c.SignalConn() == nil {
		return nil, nil, core.ErrClosed
	}
	if ctx == nil {
		ctx = context.Background()
	}

	sigconn := c.SignalConn()
	signals := make(chan *dbus.Signal, core.SignalBuffer)
	sigconn.Signal(signals)

	sub := newSubscription(filter)
	var once sync.Once
	cleanup := func() {
		once.Do(func() {
			sigconn.RemoveSignal(signals)
			sub.close()
		})
	}

	done := c.Done()

	go func() {
		select {
		case <-ctx.Done():
			cleanup()
		case <-done:
			cleanup()
		case <-sub.done:
		}
	}()

	go func() {
		defer cleanup()
		for {
			select {
			case <-done:
				return
			case sig, ok := <-signals:
				if !ok {
					return
				}
				ev, err := eventFromSignal(sig)
				if err != nil {
					sub.publishErr(err)
					continue
				}
				if ev != nil {
					sub.publish(ev)
				}
			case <-sub.stop:
				return
			}
		}
	}()

	return sub.events, sub.errs, nil
}

// SubscribeDevice delivers events for one device, addressed by its IP
// interface name. The interface is resolved once when subscribing; if the
// device is removed and re-created with a different D-Bus path, resubscribe or
// use Subscribe/SubscribeWithFilter with your own filter.
//
// The subscription is device-scoped: it reports device state changes, device
// add/remove, access-point changes and property changes on the device object.
// Active-connection events are not included; use Client.WatchDevices for a
// device set with its active connections.
func SubscribeDevice(ctx context.Context, c *core.Conn, ifname string) (<-chan Event, <-chan error, error) {
	if ifname == "" {
		return nil, nil, fmt.Errorf("%w: empty interface name", core.ErrInvalidArgs)
	}
	path, err := devicePathByInterface(ctx, c, ifname)
	if err != nil {
		return nil, nil, err
	}
	return SubscribeWithFilter(ctx, c, deviceEventFilter(path))
}

// deviceEventFilter accepts events that belong to the device at path.
func deviceEventFilter(path dbus.ObjectPath) func(Event) bool {
	return func(ev Event) bool {
		switch e := ev.(type) {
		case DeviceAddedEvent:
			return e.Path == path
		case DeviceRemovedEvent:
			return e.Path == path
		case DeviceStateChangedEvent:
			return e.Path == path
		case AccessPointAddedEvent:
			return e.DevicePath == path
		case AccessPointRemovedEvent:
			return e.DevicePath == path
		case PropertiesChangedEvent:
			return e.Path == path
		default:
			return false
		}
	}
}

// devicePathByInterface resolves an interface name to its device object path.
func devicePathByInterface(ctx context.Context, c *core.Conn, ifname string) (dbus.ObjectPath, error) {
	var path dbus.ObjectPath
	err := c.SysObj().CallWithContext(ctx, core.ManagerInterface+".GetDeviceByIpIface", 0, ifname).Store(&path)
	return path, core.WrapDBusError("GetDeviceByIpIface "+ifname, dbus.ObjectPath(core.ManagerPath), err)
}

// SubscriptionSet limits events to a set of object paths, mirroring
// go-systemd's dbus.SubscriptionSet.
type SubscriptionSet struct {
	mu    sync.Mutex
	paths map[string]struct{}
	conn  *core.Conn
}

// NewSubscriptionSet returns an empty subscription set for c.
func NewSubscriptionSet(c *core.Conn) *SubscriptionSet {
	return &SubscriptionSet{paths: make(map[string]struct{}), conn: c}
}

// AddPath adds an object path to the filter.
func (s *SubscriptionSet) AddPath(path dbus.ObjectPath) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.paths[string(path)] = struct{}{}
}

// RemovePath removes an object path from the filter.
func (s *SubscriptionSet) RemovePath(path dbus.ObjectPath) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.paths, string(path))
}

// ContainsPath reports whether path is in the filter.
func (s *SubscriptionSet) ContainsPath(path dbus.ObjectPath) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.paths[string(path)]
	return ok
}

// Subscribe starts receiving events for the paths in the set.
func (s *SubscriptionSet) Subscribe(ctx context.Context) (<-chan Event, <-chan error, error) {
	return SubscribeWithFilter(ctx, s.conn, s.accept)
}

func (s *SubscriptionSet) accept(ev Event) bool {
	var path dbus.ObjectPath
	switch e := ev.(type) {
	case StateChangedEvent:
		return true // global state has no path
	case DeviceAddedEvent:
		path = e.Path
	case DeviceRemovedEvent:
		path = e.Path
	case DeviceStateChangedEvent:
		path = e.Path
	case ConnectionAddedEvent:
		path = e.Path
	case ConnectionRemovedEvent:
		path = e.Path
	case ConnectionUpdatedEvent:
		path = e.Path
	case ActiveStateChangedEvent:
		path = e.Path
	case AccessPointAddedEvent:
		path = e.DevicePath
	case AccessPointRemovedEvent:
		path = e.DevicePath
	case PropertiesChangedEvent:
		path = e.Path
	default:
		return false
	}
	return s.ContainsPath(path)
}

func eventFromSignal(sig *dbus.Signal) (Event, error) {
	if sig == nil {
		return nil, nil
	}

	switch sig.Name {
	case core.ManagerInterface + ".StateChanged":
		v, ok := bodyUint32(sig, 0)
		if !ok {
			return nil, badSignal(sig)
		}
		return StateChangedEvent{State: core.State(v)}, nil

	case core.ManagerInterface + ".DeviceAdded":
		p, ok := bodyPath(sig, 0)
		if !ok {
			return nil, badSignal(sig)
		}
		return DeviceAddedEvent{Path: p}, nil

	case core.ManagerInterface + ".DeviceRemoved":
		p, ok := bodyPath(sig, 0)
		if !ok {
			return nil, badSignal(sig)
		}
		return DeviceRemovedEvent{Path: p}, nil

	case core.DeviceInterface + ".StateChanged":
		newState, ok1 := bodyUint32(sig, 0)
		oldState, ok2 := bodyUint32(sig, 1)
		reason, ok3 := bodyUint32(sig, 2)
		if !ok1 || !ok2 || !ok3 {
			return nil, badSignal(sig)
		}
		return DeviceStateChangedEvent{
			Path:     sig.Path,
			NewState: core.DeviceState(newState),
			OldState: core.DeviceState(oldState),
			Reason:   reason,
		}, nil

	case core.SettingsInterface + ".NewConnection":
		p, ok := bodyPath(sig, 0)
		if !ok {
			return nil, badSignal(sig)
		}
		return ConnectionAddedEvent{Path: p}, nil

	case core.SettingsInterface + ".ConnectionRemoved":
		p, ok := bodyPath(sig, 0)
		if !ok {
			return nil, badSignal(sig)
		}
		return ConnectionRemovedEvent{Path: p}, nil

	case core.SettingsConnectionInterface + ".Updated":
		return ConnectionUpdatedEvent{Path: sig.Path}, nil

	case core.SettingsConnectionInterface + ".Removed":
		return ConnectionRemovedEvent{Path: sig.Path}, nil

	case core.ActiveInterface + ".StateChanged":
		state, ok1 := bodyUint32(sig, 0)
		reason, ok2 := bodyUint32(sig, 1)
		if !ok1 || !ok2 {
			return nil, badSignal(sig)
		}
		return ActiveStateChangedEvent{
			Path:   sig.Path,
			State:  core.ActiveConnectionState(state),
			Reason: reason,
		}, nil

	case core.WirelessInterface + ".AccessPointAdded":
		p, ok := bodyPath(sig, 0)
		if !ok {
			return nil, badSignal(sig)
		}
		return AccessPointAddedEvent{DevicePath: sig.Path, Path: p}, nil

	case core.WirelessInterface + ".AccessPointRemoved":
		p, ok := bodyPath(sig, 0)
		if !ok {
			return nil, badSignal(sig)
		}
		return AccessPointRemovedEvent{DevicePath: sig.Path, Path: p}, nil

	case core.PropertiesInterface + ".PropertiesChanged":
		iface, ok := bodyString(sig, 0)
		if !ok || len(sig.Body) < 2 {
			return nil, badSignal(sig)
		}
		changed, ok := asVariantMap(sig.Body[1])
		if !ok {
			return nil, badSignal(sig)
		}
		var invalidated []string
		if len(sig.Body) >= 3 {
			invalidated, _ = sig.Body[2].([]string)
		}
		return PropertiesChangedEvent{
			Path:        sig.Path,
			Interface:   iface,
			Changed:     changed,
			Invalidated: invalidated,
		}, nil

	default:
		return nil, nil
	}
}

func bodyUint32(sig *dbus.Signal, idx int) (uint32, bool) {
	if sig == nil || idx < 0 || idx >= len(sig.Body) {
		return 0, false
	}
	v, ok := sig.Body[idx].(uint32)
	return v, ok
}

func bodyString(sig *dbus.Signal, idx int) (string, bool) {
	if sig == nil || idx < 0 || idx >= len(sig.Body) {
		return "", false
	}
	v, ok := sig.Body[idx].(string)
	return v, ok
}

func bodyPath(sig *dbus.Signal, idx int) (dbus.ObjectPath, bool) {
	if sig == nil || idx < 0 || idx >= len(sig.Body) {
		return "", false
	}
	v, ok := sig.Body[idx].(dbus.ObjectPath)
	return v, ok
}

func asVariantMap(v any) (map[string]dbus.Variant, bool) {
	m, ok := v.(map[string]dbus.Variant)
	return m, ok
}

func badSignal(sig *dbus.Signal) error {
	return fmt.Errorf("nmcli: malformed D-Bus signal %s from %s", sig.Name, sig.Path)
}
