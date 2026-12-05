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

package monitor

import (
	"context"
	"errors"
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
)

func TestSubscribeNilConn(t *testing.T) {
	if _, _, err := Subscribe(context.Background(), nil); !errors.Is(err, core.ErrClosed) {
		t.Fatalf("Subscribe(nil) error = %v, want core.ErrClosed", err)
	}
}

func TestEventFromSignal(t *testing.T) {
	p := dbus.ObjectPath("/org/freedesktop/NetworkManager/Devices/1")

	tests := []struct {
		name string
		sig  *dbus.Signal
		want Event
	}{
		{
			name: "state",
			sig:  &dbus.Signal{Name: core.ManagerInterface + ".StateChanged", Body: []any{uint32(70)}},
			want: StateChangedEvent{State: core.StateConnectedGlobal},
		},
		{
			name: "device added",
			sig:  &dbus.Signal{Name: core.ManagerInterface + ".DeviceAdded", Body: []any{p}},
			want: DeviceAddedEvent{Path: p},
		},
		{
			name: "device state",
			sig: &dbus.Signal{
				Name: core.DeviceInterface + ".StateChanged",
				Path: p,
				Body: []any{uint32(100), uint32(70), uint32(0)},
			},
			want: DeviceStateChangedEvent{
				Path:     p,
				NewState: core.DeviceStateActivated,
				OldState: core.DeviceStateIPConfig,
			},
		},
		{
			name: "unknown",
			sig:  &dbus.Signal{Name: "org.example.Unknown"},
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := eventFromSignal(tt.sig)
			if err != nil {
				t.Fatalf("eventFromSignal: %v", err)
			}
			if got == nil && tt.want == nil {
				return
			}
			switch want := tt.want.(type) {
			case StateChangedEvent:
				g, ok := got.(StateChangedEvent)
				if !ok || g != want {
					t.Fatalf("got %#v, want %#v", got, want)
				}
			case DeviceAddedEvent:
				g, ok := got.(DeviceAddedEvent)
				if !ok || g != want {
					t.Fatalf("got %#v, want %#v", got, want)
				}
			case DeviceStateChangedEvent:
				g, ok := got.(DeviceStateChangedEvent)
				if !ok || g != want {
					t.Fatalf("got %#v, want %#v", got, want)
				}
			default:
				t.Fatalf("unhandled want type %T", tt.want)
			}
		})
	}
}

func TestEventFromSignalMalformed(t *testing.T) {
	sig := &dbus.Signal{Name: core.ManagerInterface + ".StateChanged", Body: []any{"not a uint32"}}
	if _, err := eventFromSignal(sig); err == nil {
		t.Fatal("expected error for malformed signal")
	}
}

func TestSubscriptionSetFilter(t *testing.T) {
	p := dbus.ObjectPath("/org/freedesktop/NetworkManager/Devices/1")
	set := NewSubscriptionSet(nil)
	set.AddPath(p)
	if !set.ContainsPath(p) {
		t.Fatal("path should be present")
	}
	if !set.accept(DeviceAddedEvent{Path: p}) {
		t.Fatal("matching event should be accepted")
	}
	if set.accept(DeviceAddedEvent{Path: "/other"}) {
		t.Fatal("non-matching event should be rejected")
	}
	if !set.accept(StateChangedEvent{}) {
		t.Fatal("global state events should always be accepted")
	}
	set.RemovePath(p)
	if set.ContainsPath(p) {
		t.Fatal("path should have been removed")
	}
}
