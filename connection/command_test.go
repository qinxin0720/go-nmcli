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
	"errors"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
)

type commandCall struct {
	method string
	args   []any
}

type commandRecorder struct {
	dbus.BusObject
	calls    []commandCall
	settings Settings
}

func (r *commandRecorder) CallWithContext(_ context.Context, method string, _ dbus.Flags, args ...any) *dbus.Call {
	r.calls = append(r.calls, commandCall{method: method, args: args})
	switch method {
	case dbusSettingsConnectionInterface + ".GetSettings":
		settings := r.settings
		if settings == nil {
			settings = Settings{}
		}
		return &dbus.Call{Body: []any{map[string]map[string]dbus.Variant(settings)}}
	case dbusSettingsConnectionInterface + ".Update2":
		return &dbus.Call{Body: []any{map[string]dbus.Variant{}}}
	default:
		return &dbus.Call{}
	}
}

func TestSortConnectionViews(t *testing.T) {
	stringVariant := func(value string) dbus.Variant { return dbus.MakeVariant(value) }
	views := []ConnectionView{
		{
			Connection: &Connection{Path: "/org/freedesktop/NetworkManager/Settings/3"},
			Settings: Settings{settingConnection: map[string]dbus.Variant{
				"id":   stringVariant("zeta"),
				"type": stringVariant("bridge"),
			}},
		},
		{
			Connection: &Connection{Path: "/org/freedesktop/NetworkManager/Settings/1"},
			Settings: Settings{settingConnection: map[string]dbus.Variant{
				"id":   stringVariant("alpha"),
				"type": stringVariant("802-11-wireless"),
			}},
			Active: []*ActiveConnection{{Path: "/org/freedesktop/NetworkManager/ActiveConnection/1"}},
		},
		{
			Connection: &Connection{Path: "/org/freedesktop/NetworkManager/Settings/2"},
			Settings: Settings{settingConnection: map[string]dbus.Variant{
				"id":   stringVariant("beta"),
				"type": stringVariant("802-11-wireless"),
			}},
		},
	}

	sortConnectionViews(views, nil)
	if got := viewIDs(views); !equalStrings(got, []string{"alpha", "beta", "zeta"}) {
		t.Fatalf("default order = %v, want active first then name", got)
	}

	sortConnectionViews(views, []ConnectionOrder{{Field: SortByID, Reverse: true}})
	if got := viewIDs(views); !equalStrings(got, []string{"zeta", "beta", "alpha"}) {
		t.Fatalf("reverse name order = %v", got)
	}

	sortConnectionViews(views, []ConnectionOrder{
		{Field: SortByType},
		{Field: SortByID, Reverse: true},
	})
	if got := viewIDs(views); !equalStrings(got, []string{"beta", "alpha", "zeta"}) {
		t.Fatalf("type/name order = %v", got)
	}
}

func viewIDs(views []ConnectionView) []string {
	out := make([]string, len(views))
	for i, view := range views {
		out[i] = settingString(view.Settings, settingConnection, "id")
	}
	return out
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func TestConnectionMigrate(t *testing.T) {
	tests := []struct {
		name   string
		plugin string
		want   string
	}{
		{name: "explicit plugin", plugin: "ifcfg-rh", want: "ifcfg-rh"},
		{name: "default plugin", plugin: "", want: DefaultSettingsPlugin},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := &commandRecorder{}
			c := core.NewWithObjects(nil, recorder)
			// The Settings object is used as a stand-in profile object so the
			// Update2 call can be recorded without a live bus.
			profile := NewConnection(c, dbus.ObjectPath(core.SettingsPath))

			if err := profile.Migrate(context.Background(), tt.plugin); err != nil {
				t.Fatal(err)
			}
			if len(recorder.calls) != 1 {
				t.Fatalf("got %d calls, want 1", len(recorder.calls))
			}
			call := recorder.calls[0]
			if call.method != dbusSettingsConnectionInterface+".Update2" {
				t.Fatalf("method = %q", call.method)
			}
			if len(call.args) != 3 {
				t.Fatalf("got %d args, want 3", len(call.args))
			}
			settings, ok := call.args[0].(map[string]map[string]dbus.Variant)
			if !ok || len(settings) != 0 {
				t.Fatalf("settings = %#v, want empty", call.args[0])
			}
			if flags, ok := call.args[1].(uint32); !ok || flags != uint32(Update2ToDisk) {
				t.Fatalf("flags = %#v, want %#x", call.args[1], uint32(Update2ToDisk))
			}
			args, ok := call.args[2].(map[string]dbus.Variant)
			if !ok {
				t.Fatalf("args = %#v (%T)", call.args[2], call.args[2])
			}
			plugin, err := variantAs[string](args["plugin"])
			if err != nil || plugin != tt.want {
				t.Fatalf("plugin = %q (%v), want %q", plugin, err, tt.want)
			}
		})
	}
}

func TestMigrateResolvesSelectors(t *testing.T) {
	recorder := &commandRecorder{settings: Settings{
		settingConnection: map[string]dbus.Variant{
			"id": dbus.MakeVariant("Home"),
		},
	}}
	c := core.NewWithObjects(nil, recorder)

	err := Migrate(context.Background(), c, "", ByPath(core.SettingsPath))
	if err != nil {
		t.Fatal(err)
	}
	if len(recorder.calls) != 2 {
		t.Fatalf("got %d calls, want GetSettings then Update2", len(recorder.calls))
	}
	if recorder.calls[0].method != dbusSettingsConnectionInterface+".GetSettings" {
		t.Fatalf("first method = %q", recorder.calls[0].method)
	}
	if recorder.calls[1].method != dbusSettingsConnectionInterface+".Update2" {
		t.Fatalf("second method = %q", recorder.calls[1].method)
	}
}

func TestConnectionRemoveSetting(t *testing.T) {
	recorder := &commandRecorder{settings: Settings{
		settingConnection: map[string]dbus.Variant{
			"id": dbus.MakeVariant("Home"),
		},
		settingIPv4: map[string]dbus.Variant{
			"method": dbus.MakeVariant("auto"),
		},
	}}
	c := core.NewWithObjects(nil, recorder)
	profile := NewConnection(c, dbus.ObjectPath(core.SettingsPath))

	if err := profile.RemoveSetting(context.Background(), settingIPv4); err != nil {
		t.Fatal(err)
	}
	if len(recorder.calls) != 2 {
		t.Fatalf("got %d calls, want GetSettings then Update", len(recorder.calls))
	}
	if recorder.calls[1].method != dbusSettingsConnectionInterface+".Update" {
		t.Fatalf("method = %q", recorder.calls[1].method)
	}
	updated, ok := recorder.calls[1].args[0].(map[string]map[string]dbus.Variant)
	if !ok {
		t.Fatalf("settings arg = %#v (%T)", recorder.calls[1].args[0], recorder.calls[1].args[0])
	}
	if _, ok := updated[settingIPv4]; ok {
		t.Fatal("ipv4 section was not removed")
	}
	if _, ok := updated[settingConnection]; !ok {
		t.Fatal("connection section should remain")
	}
}

func TestDeactivateWithoutSelectors(t *testing.T) {
	err := DeactivateBySelectors(context.Background(), nil, time.Second)
	if !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("err = %v, want ErrInvalidArgs", err)
	}
}

func TestActivateWithoutIDNeedsInterface(t *testing.T) {
	_, err := ActivateBySelector(context.Background(), nil, ConnectionSelector{}, ActivationOptions{})
	if !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("err = %v, want ErrInvalidArgs", err)
	}
}

func TestConnectionUUID(t *testing.T) {
	recorder := &commandRecorder{settings: Settings{
		settingConnection: map[string]dbus.Variant{
			"uuid": dbus.MakeVariant("abc-123"),
		},
	}}
	c := core.NewWithObjects(nil, recorder)
	profile := NewConnection(c, dbus.ObjectPath(core.SettingsPath))

	uuid, err := profile.UUID(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if uuid != "abc-123" {
		t.Fatalf("uuid = %q", uuid)
	}
}
