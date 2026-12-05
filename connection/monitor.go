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

	"github.com/qinxin0720/go-nmcli/core"
	"github.com/qinxin0720/go-nmcli/monitor"
)

// --- connection monitor --------------------------------------------------------

// MonitorConnections subscribes to profile and active-connection events for
// the selected profiles.  With no selectors it monitors all connections.
func MonitorConnections(ctx context.Context, c *core.Conn, selectors ...ConnectionSelector) (<-chan Event, <-chan error, error) {
	if len(selectors) == 0 {
		return monitor.SubscribeWithFilter(ctx, c, func(ev Event) bool {
			switch ev.(type) {
			case ConnectionAddedEvent, ConnectionRemovedEvent, ConnectionUpdatedEvent, ActiveStateChangedEvent:
				return true
			default:
				return false
			}
		})
	}

	set := monitor.NewSubscriptionSet(c)
	profiles, err := ConnectionsBy(ctx, c, selectors...)
	if err != nil {
		return nil, nil, err
	}
	for _, profile := range profiles {
		set.AddPath(profile.Path)
	}
	actives, err := ActiveConnectionsBy(ctx, c, selectors...)
	if err != nil {
		return nil, nil, err
	}
	for _, active := range actives {
		set.AddPath(active.Path)
	}
	return set.Subscribe(ctx)
}
