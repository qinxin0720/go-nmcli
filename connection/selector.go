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
	"strings"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
)

// --- nmcli connection selectors ------------------------------------------------

// ConnectionSelectorKind identifies how a connection is addressed, matching
// nmcli's id|uuid|path|apath prefixes.
type ConnectionSelectorKind uint8

const (
	SelectorID ConnectionSelectorKind = iota + 1
	SelectorUUID
	SelectorPath
	SelectorActivePath
)

func (k ConnectionSelectorKind) String() string {
	switch k {
	case SelectorID:
		return "id"
	case SelectorUUID:
		return "uuid"
	case SelectorPath:
		return "path"
	case SelectorActivePath:
		return "apath"
	default:
		return fmt.Sprintf("ConnectionSelectorKind(%d)", uint8(k))
	}
}

// ConnectionSelector selects one connection profile.
type ConnectionSelector struct {
	Kind  ConnectionSelectorKind
	Value string
}

func (s ConnectionSelector) String() string { return s.Kind.String() + ":" + s.Value }

// ByID selects a profile by connection.id.
func ByID(id string) ConnectionSelector { return ConnectionSelector{Kind: SelectorID, Value: id} }

// ByUUID selects a profile by connection.uuid.
func ByUUID(uuid string) ConnectionSelector {
	return ConnectionSelector{Kind: SelectorUUID, Value: uuid}
}

// ByPath selects a profile by its D-Bus object path.
func ByPath(path dbus.ObjectPath) ConnectionSelector {
	return ConnectionSelector{Kind: SelectorPath, Value: string(path)}
}

// ByActivePath selects the profile backing an active connection path.
func ByActivePath(path dbus.ObjectPath) ConnectionSelector {
	return ConnectionSelector{Kind: SelectorActivePath, Value: string(path)}
}

// ParseConnectionSelector parses strings such as "id:Home" or "uuid:...".
// A bare string is treated as an ID.
func ParseConnectionSelector(value string) (ConnectionSelector, error) {
	before, after, ok := strings.Cut(value, ":")
	if !ok {
		return ByID(value), nil
	}
	switch before {
	case "id":
		return ByID(after), nil
	case "uuid":
		return ByUUID(after), nil
	case "path":
		return ByPath(dbus.ObjectPath(after)), nil
	case "apath", "active":
		return ByActivePath(dbus.ObjectPath(after)), nil
	default:
		return ConnectionSelector{}, fmt.Errorf("%w: unknown connection selector %q", ErrInvalidArgs, before)
	}
}

// ResolveConnection resolves a selector to a profile.
func ResolveConnection(ctx context.Context, c *core.Conn, selector ConnectionSelector) (*Connection, error) {
	switch selector.Kind {
	case SelectorID:
		if selector.Value == "" {
			return nil, fmt.Errorf("%w: empty connection id", ErrInvalidArgs)
		}
		profiles, err := Connections(ctx, c)
		if err != nil {
			return nil, err
		}
		for _, profile := range profiles {
			id, err := profile.ID(ctx)
			if err != nil {
				return nil, err
			}
			if id == selector.Value {
				return profile, nil
			}
		}
	case SelectorUUID:
		if selector.Value == "" {
			return nil, fmt.Errorf("%w: empty connection uuid", ErrInvalidArgs)
		}
		return ConnectionByUUID(ctx, c, selector.Value)
	case SelectorPath:
		path := dbus.ObjectPath(selector.Value)
		if path == "" || path == noObject {
			return nil, fmt.Errorf("%w: empty connection path", ErrInvalidArgs)
		}
		profile := NewConnection(c, path)
		if _, err := profile.Settings(ctx); err != nil {
			return nil, err
		}
		return profile, nil
	case SelectorActivePath:
		path := dbus.ObjectPath(selector.Value)
		if path == "" || path == noObject {
			return nil, fmt.Errorf("%w: empty active connection path", ErrInvalidArgs)
		}
		activeProfile, err := NewActiveConnection(c, path).Profile(ctx)
		if err != nil {
			return nil, err
		}
		if activeProfile == "" || activeProfile == noObject {
			return nil, fmt.Errorf("%w: active connection %s has no profile", ErrNotFound, path)
		}
		return NewConnection(c, activeProfile), nil
	default:
		return nil, fmt.Errorf("%w: unknown selector %s", ErrInvalidArgs, selector)
	}
	return nil, fmt.Errorf("%w: no connection matching %s", ErrNotFound, selector)
}

// ConnectionsBy resolves selectors to distinct profiles.  With no selectors it
// returns all saved profiles.
func ConnectionsBy(ctx context.Context, c *core.Conn, selectors ...ConnectionSelector) ([]*Connection, error) {
	if len(selectors) == 0 {
		return Connections(ctx, c)
	}
	out := make([]*Connection, 0, len(selectors))
	seen := map[dbus.ObjectPath]bool{}
	for _, selector := range selectors {
		profile, err := ResolveConnection(ctx, c, selector)
		if err != nil {
			return nil, err
		}
		if !seen[profile.Path] {
			seen[profile.Path] = true
			out = append(out, profile)
		}
	}
	return out, nil
}

// ActiveConnectionsFor returns active connections backed by profile.
func ActiveConnectionsFor(ctx context.Context, c *core.Conn, profile dbus.ObjectPath) ([]*ActiveConnection, error) {
	actives, err := ActiveConnections(ctx, c)
	if err != nil {
		return nil, err
	}
	out := make([]*ActiveConnection, 0)
	for _, active := range actives {
		p, err := active.Profile(ctx)
		if err != nil {
			return nil, err
		}
		if p == profile {
			out = append(out, active)
		}
	}
	return out, nil
}

// ActiveConnectionsBy returns active connections matching the selectors.  An
// apath selector returns only that exact active connection; other selectors
// resolve to profiles and return every active connection backed by them.
func ActiveConnectionsBy(ctx context.Context, c *core.Conn, selectors ...ConnectionSelector) ([]*ActiveConnection, error) {
	out := make([]*ActiveConnection, 0, len(selectors))
	seen := map[dbus.ObjectPath]bool{}
	add := func(active *ActiveConnection) {
		if active == nil || active.Path == "" || active.Path == noObject || seen[active.Path] {
			return
		}
		seen[active.Path] = true
		out = append(out, active)
	}

	profileSelectors := make([]ConnectionSelector, 0, len(selectors))
	for _, selector := range selectors {
		if selector.Kind == SelectorActivePath {
			add(NewActiveConnection(c, dbus.ObjectPath(selector.Value)))
			continue
		}
		profileSelectors = append(profileSelectors, selector)
	}

	if len(profileSelectors) > 0 {
		profiles, err := ConnectionsBy(ctx, c, profileSelectors...)
		if err != nil {
			return nil, err
		}
		for _, profile := range profiles {
			actives, err := ActiveConnectionsFor(ctx, c, profile.Path)
			if err != nil {
				return nil, err
			}
			for _, active := range actives {
				add(active)
			}
		}
	}
	return out, nil
}
