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

import "testing"

func TestEventKindMatches(t *testing.T) {
	tests := []struct {
		name string
		kind EventKind
		ev   Event
		want bool
	}{
		{"state", EventKindState, StateChangedEvent{State: StateConnectedGlobal}, true},
		{"device", EventKindDevice, DeviceStateChangedEvent{}, true},
		{"connection", EventKindConnection, ConnectionUpdatedEvent{}, true},
		{"active", EventKindActiveConnection, ActiveStateChangedEvent{}, true},
		{"access point", EventKindAccessPoint, AccessPointAddedEvent{}, true},
		{"properties", EventKindProperties, PropertiesChangedEvent{}, true},
		{"wrong kind", EventKindConnection, StateChangedEvent{}, false},
		{
			name: "combined",
			kind: EventKindDevice | EventKindConnection,
			ev:   ConnectionRemovedEvent{},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.kind.Matches(tt.ev); got != tt.want {
				t.Fatalf("Matches() = %t, want %t", got, tt.want)
			}
		})
	}
	if !EventKindAll.Has(EventKindState | EventKindDevice | EventKindConnection |
		EventKindActiveConnection | EventKindAccessPoint | EventKindProperties) {
		t.Fatal("EventKindAll should contain every kind")
	}
}
