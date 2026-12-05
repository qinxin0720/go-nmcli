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

// This file re-exports the connection package's selectors, sort keys, flags,
// selector constructors and helpers. Handle constructors
// (connection.NewConnection, connection.NewActiveConnection, ...) are
// intentionally not re-exported: obtain validated handles from Client query
// methods instead of building them from raw object paths.

import (
	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/connection"
)

// Connection selectors.
const (
	SelectorID         = connection.SelectorID
	SelectorUUID       = connection.SelectorUUID
	SelectorPath       = connection.SelectorPath
	SelectorActivePath = connection.SelectorActivePath
)

// Connection listing sort keys.
const (
	SortByID        = connection.SortByID
	SortByUUID      = connection.SortByUUID
	SortByType      = connection.SortByType
	SortByPath      = connection.SortByPath
	SortByInterface = connection.SortByInterface
	SortByActive    = connection.SortByActive
)

// Update2 flags.
const (
	Update2ToDisk           = connection.Update2ToDisk
	Update2InMemory         = connection.Update2InMemory
	Update2InMemoryDetached = connection.Update2InMemoryDetached
	Update2InMemoryOnly     = connection.Update2InMemoryOnly
	Update2Volatile         = connection.Update2Volatile
	Update2BlockAutoconnect = connection.Update2BlockAutoconnect
	Update2NoReapply        = connection.Update2NoReapply
)

// AddConnection2 flags.
const (
	AddConnectionToDisk        = connection.AddConnectionToDisk
	AddConnectionInMemory      = connection.AddConnectionInMemory
	AddConnectionBlockAutoConn = connection.AddConnectionBlockAutoConn
)

// Connection profile flags.
const (
	ConnectionFlagUnsaved     = connection.ConnectionFlagUnsaved
	ConnectionFlagNMGenerated = connection.ConnectionFlagNMGenerated
	ConnectionFlagVolatile    = connection.ConnectionFlagVolatile
	ConnectionFlagExternal    = connection.ConnectionFlagExternal
)

// DefaultSettingsPlugin is used by Migrate when no plugin is specified.
const DefaultSettingsPlugin = connection.DefaultSettingsPlugin

// Selector constructors.
func ByID(id string) ConnectionSelector { return connection.ByID(id) }

func ByUUID(uuid string) ConnectionSelector { return connection.ByUUID(uuid) }

func ByPath(path dbus.ObjectPath) ConnectionSelector { return connection.ByPath(path) }

func ByActivePath(path dbus.ObjectPath) ConnectionSelector {
	return connection.ByActivePath(path)
}

// ParseConnectionSelector parses "id:Home", "uuid:...", "path:...", or
// "apath:...". A bare string is treated as an ID.
func ParseConnectionSelector(value string) (ConnectionSelector, error) {
	return connection.ParseConnectionSelector(value)
}

// DefaultConnectionOrder returns nmcli's default active:name:path order.
func DefaultConnectionOrder() []ConnectionOrder {
	return connection.DefaultConnectionOrder()
}
