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
	"sort"

	"github.com/qinxin0720/go-nmcli/core"
)

// --- connection list views -----------------------------------------------------

// ConnectionSortField selects one key used by "nmcli connection show --order".
type ConnectionSortField uint8

const (
	SortByID ConnectionSortField = iota + 1
	SortByUUID
	SortByType
	SortByPath
	SortByInterface
	SortByActive
)

// ConnectionOrder is one category of "nmcli connection show --order".
// Reverse corresponds to nmcli's "-" prefix.
type ConnectionOrder struct {
	Field   ConnectionSortField
	Reverse bool
}

// DefaultConnectionOrder returns nmcli's default active:name:path order.
func DefaultConnectionOrder() []ConnectionOrder {
	return []ConnectionOrder{
		{Field: SortByActive},
		{Field: SortByID},
		{Field: SortByPath},
	}
}

// ConnectionView is one row of "nmcli connection show": the profile handle,
// its settings and the active connections backed by it. List and ListOrder
// load every field eagerly.
type ConnectionView struct {
	Connection *Connection
	Settings   Settings
	Active     []*ActiveConnection
}

// connectionViews returns profile details with nmcli-style ordering.  When
// activeOnly is true, only profiles with at least one active connection are
// returned.  An empty order uses DefaultConnectionOrder.
func connectionViews(ctx context.Context, c *core.Conn, activeOnly bool, order []ConnectionOrder, selectors ...ConnectionSelector) ([]ConnectionView, error) {
	profiles, err := ConnectionsBy(ctx, c, selectors...)
	if err != nil {
		return nil, err
	}
	views := make([]ConnectionView, 0, len(profiles))
	for _, profile := range profiles {
		settings, err := profile.Settings(ctx)
		if err != nil {
			return nil, err
		}
		actives, err := ActiveConnectionsFor(ctx, c, profile.Path)
		if err != nil {
			return nil, err
		}
		if activeOnly && len(actives) == 0 {
			continue
		}
		views = append(views, ConnectionView{Connection: profile, Settings: settings, Active: actives})
	}
	sortConnectionViews(views, order)
	return views, nil
}

func sortConnectionViews(views []ConnectionView, order []ConnectionOrder) {
	if len(order) == 0 {
		order = DefaultConnectionOrder()
	}
	sort.SliceStable(views, func(i, j int) bool {
		for _, field := range order {
			left := viewSortKey(views[i], field.Field)
			right := viewSortKey(views[j], field.Field)
			if left == right {
				continue
			}
			if field.Reverse {
				return left > right
			}
			return left < right
		}
		return false
	})
}

func viewSortKey(view ConnectionView, field ConnectionSortField) string {
	switch field {
	case SortByUUID:
		return settingString(view.Settings, settingConnection, "uuid")
	case SortByType:
		return settingString(view.Settings, settingConnection, "type")
	case SortByPath:
		return string(view.Connection.Path)
	case SortByInterface:
		return settingString(view.Settings, settingConnection, "interface-name")
	case SortByActive:
		// Ascending puts active profiles first, matching nmcli's default.
		if len(view.Active) > 0 {
			return "0"
		}
		return "1"
	default:
		return settingString(view.Settings, settingConnection, "id")
	}
}
