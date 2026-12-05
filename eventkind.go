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

	"github.com/qinxin0720/go-nmcli/monitor"
)

// EventKind is a bit mask used to filter subscription events.
type EventKind uint32

const (
	EventKindState EventKind = 1 << iota
	EventKindDevice
	EventKindConnection
	EventKindActiveConnection
	EventKindAccessPoint
	EventKindProperties

	// EventKindAll selects every event type.
	EventKindAll = EventKindState | EventKindDevice | EventKindConnection |
		EventKindActiveConnection | EventKindAccessPoint | EventKindProperties
)

// Has reports whether all bits in mask are set.
func (k EventKind) Has(mask EventKind) bool { return k&mask == mask }

// Matches reports whether ev belongs to this event kind.
func (k EventKind) Matches(ev Event) bool {
	switch ev.(type) {
	case StateChangedEvent:
		return k.Has(EventKindState)
	case DeviceAddedEvent, DeviceRemovedEvent, DeviceStateChangedEvent:
		return k.Has(EventKindDevice)
	case ConnectionAddedEvent, ConnectionRemovedEvent, ConnectionUpdatedEvent:
		return k.Has(EventKindConnection)
	case ActiveStateChangedEvent:
		return k.Has(EventKindActiveConnection)
	case AccessPointAddedEvent, AccessPointRemovedEvent:
		return k.Has(EventKindAccessPoint)
	case PropertiesChangedEvent:
		return k.Has(EventKindProperties)
	default:
		return false
	}
}

// SubscribeKinds delivers only events selected by kinds. A zero kinds value
// selects all events.
func (c *Client) SubscribeKinds(ctx context.Context, kinds EventKind) (<-chan Event, <-chan error, error) {
	if kinds == 0 {
		return c.Subscribe(ctx)
	}
	return monitor.SubscribeWithFilter(ctx, c.conn, func(ev Event) bool {
		return kinds.Matches(ev)
	})
}
