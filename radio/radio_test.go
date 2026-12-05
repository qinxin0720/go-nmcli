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

package radio

import (
	"context"
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
)

type callRecord struct {
	method string
	args   []any
}

type managerRecorder struct {
	dbus.BusObject
	calls []callRecord
	reply func(method string, args []any) *dbus.Call
}

func (r *managerRecorder) CallWithContext(_ context.Context, method string, _ dbus.Flags, args ...any) *dbus.Call {
	r.calls = append(r.calls, callRecord{method: method, args: args})
	if r.reply != nil {
		return r.reply(method, args)
	}
	return &dbus.Call{}
}

func boolProperty(value bool) func(string, []any) *dbus.Call {
	return func(string, []any) *dbus.Call {
		return &dbus.Call{Body: []any{dbus.MakeVariant(value)}}
	}
}

func TestRadioOnOffCommands(t *testing.T) {
	tests := []struct {
		name     string
		call     func(context.Context, *core.Conn) error
		property string
		want     bool
	}{
		{name: "wifi on", call: WiFiOn, property: "WirelessEnabled", want: true},
		{name: "wifi off", call: WiFiOff, property: "WirelessEnabled", want: false},
		{name: "wwan on", call: WWANOn, property: "WwanEnabled", want: true},
		{name: "wwan off", call: WWANOff, property: "WwanEnabled", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := &managerRecorder{}
			c := core.NewWithObjects(recorder, nil)

			if err := tt.call(context.Background(), c); err != nil {
				t.Fatal(err)
			}
			if len(recorder.calls) != 1 {
				t.Fatalf("got %d calls, want 1", len(recorder.calls))
			}
			call := recorder.calls[0]
			if call.method != core.PropertiesInterface+".Set" {
				t.Fatalf("method = %q", call.method)
			}
			if len(call.args) != 3 ||
				call.args[0] != core.ManagerInterface ||
				call.args[1] != tt.property {
				t.Fatalf("args = %#v", call.args)
			}
			variant, ok := call.args[2].(dbus.Variant)
			if !ok {
				t.Fatalf("value = %#v (%T), want dbus.Variant", call.args[2], call.args[2])
			}
			if got, ok := variant.Value().(bool); !ok || got != tt.want {
				t.Fatalf("value = %#v, want %t", variant.Value(), tt.want)
			}
		})
	}
}

func TestRadioStatusCommands(t *testing.T) {
	recorder := &managerRecorder{
		reply: func(_ string, args []any) *dbus.Call {
			prop, _ := args[1].(string)
			switch prop {
			case "WirelessEnabled", "WirelessHardwareEnabled":
				return &dbus.Call{Body: []any{dbus.MakeVariant(true)}}
			case "WwanEnabled", "WwanHardwareEnabled":
				return &dbus.Call{Body: []any{dbus.MakeVariant(false)}}
			default:
				return &dbus.Call{Body: []any{dbus.MakeVariant(false)}}
			}
		},
	}
	c := core.NewWithObjects(recorder, nil)
	ctx := context.Background()

	wifi, err := WiFiEnabled(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if !wifi {
		t.Fatal("WiFiEnabled() = false, want true")
	}
	wwan, err := WWANEnabled(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if wwan {
		t.Fatal("WWANEnabled() = true, want false")
	}
	wifi, wwan, err = All(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if !wifi || wwan {
		t.Fatalf("All() = (%t, %t), want (true, false)", wifi, wwan)
	}

	for i, want := range []string{"WirelessEnabled", "WwanEnabled", "WirelessEnabled", "WwanEnabled"} {
		if recorder.calls[i].args[1] != want {
			t.Fatalf("call %d property = %v, want %s", i, recorder.calls[i].args[1], want)
		}
	}
}

func TestRadioAllOnOff(t *testing.T) {
	tests := []struct {
		name string
		call func(context.Context, *core.Conn) error
		want bool
	}{
		{name: "all on", call: AllOn, want: true},
		{name: "all off", call: AllOff, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := &managerRecorder{}
			c := core.NewWithObjects(recorder, nil)

			if err := tt.call(context.Background(), c); err != nil {
				t.Fatal(err)
			}
			if len(recorder.calls) != 2 {
				t.Fatalf("got %d calls, want 2", len(recorder.calls))
			}
			for i, wantProp := range []string{"WirelessEnabled", "WwanEnabled"} {
				call := recorder.calls[i]
				if call.method != core.PropertiesInterface+".Set" {
					t.Fatalf("call %d method = %q", i, call.method)
				}
				if call.args[1] != wantProp {
					t.Fatalf("call %d property = %v, want %s", i, call.args[1], wantProp)
				}
				variant := call.args[2].(dbus.Variant)
				if got := variant.Value().(bool); got != tt.want {
					t.Fatalf("call %d value = %t, want %t", i, got, tt.want)
				}
			}
		})
	}
}

func TestHardwareStatusProperties(t *testing.T) {
	recorder := &managerRecorder{reply: boolProperty(true)}
	c := core.NewWithObjects(recorder, nil)

	if got, err := WirelessHardwareEnabled(context.Background(), c); err != nil || !got {
		t.Fatalf("WirelessHardwareEnabled() = %t, %v", got, err)
	}
	if got, err := WwanHardwareEnabled(context.Background(), c); err != nil || !got {
		t.Fatalf("WwanHardwareEnabled() = %t, %v", got, err)
	}
	if recorder.calls[0].args[1] != "WirelessHardwareEnabled" {
		t.Fatalf("property = %v", recorder.calls[0].args[1])
	}
	if recorder.calls[1].args[1] != "WwanHardwareEnabled" {
		t.Fatalf("property = %v", recorder.calls[1].args[1])
	}
}
