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

package networking

import (
	"context"
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
)

type managerRecorder struct {
	dbus.BusObject
	method string
	args   []any
	reply  func(method string, args []any) *dbus.Call
}

func (r *managerRecorder) CallWithContext(_ context.Context, method string, _ dbus.Flags, args ...any) *dbus.Call {
	r.method = method
	r.args = args
	if r.reply != nil {
		return r.reply(method, args)
	}
	return &dbus.Call{}
}

func TestOnOff(t *testing.T) {
	tests := []struct {
		name string
		call func(context.Context, *core.Conn) error
		want bool
	}{
		{name: "on", call: On, want: true},
		{name: "off", call: Off, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := &managerRecorder{}
			c := core.NewWithObjects(recorder, nil)

			if err := tt.call(context.Background(), c); err != nil {
				t.Fatal(err)
			}
			if recorder.method != core.ManagerInterface+".Enable" {
				t.Fatalf("method = %q, want %q", recorder.method, core.ManagerInterface+".Enable")
			}
			if len(recorder.args) != 1 {
				t.Fatalf("got %d args, want 1", len(recorder.args))
			}
			if got, ok := recorder.args[0].(bool); !ok || got != tt.want {
				t.Fatalf("arg = %#v (%T), want %t", recorder.args[0], recorder.args[0], tt.want)
			}
		})
	}
}

func TestEnabledReadsManagerProperty(t *testing.T) {
	recorder := &managerRecorder{
		reply: func(string, []any) *dbus.Call {
			return &dbus.Call{Body: []any{dbus.MakeVariant(true)}}
		},
	}
	c := core.NewWithObjects(recorder, nil)

	got, err := Enabled(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	if !got {
		t.Fatal("Enabled() = false, want true")
	}
	if recorder.method != core.PropertiesInterface+".Get" {
		t.Fatalf("method = %q", recorder.method)
	}
	if len(recorder.args) != 2 ||
		recorder.args[0] != core.ManagerInterface ||
		recorder.args[1] != "NetworkingEnabled" {
		t.Fatalf("args = %#v", recorder.args)
	}
}

func TestConnectivityStateReadsManagerProperty(t *testing.T) {
	recorder := &managerRecorder{
		reply: func(string, []any) *dbus.Call {
			return &dbus.Call{Body: []any{dbus.MakeVariant(uint32(ConnectivityLimited))}}
		},
	}
	c := core.NewWithObjects(recorder, nil)

	got, err := ConnectivityState(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	if got != ConnectivityLimited {
		t.Fatalf("ConnectivityState() = %s, want %s", got, ConnectivityLimited)
	}
	if len(recorder.args) != 2 || recorder.args[1] != "Connectivity" {
		t.Fatalf("args = %#v", recorder.args)
	}
}

func TestCheckForcesConnectivityCheck(t *testing.T) {
	recorder := &managerRecorder{
		reply: func(string, []any) *dbus.Call {
			return &dbus.Call{Body: []any{uint32(ConnectivityFull)}}
		},
	}
	c := core.NewWithObjects(recorder, nil)

	got, err := Check(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	if got != ConnectivityFull {
		t.Fatalf("Check() = %s, want %s", got, ConnectivityFull)
	}
	if recorder.method != core.ManagerInterface+".CheckConnectivity" {
		t.Fatalf("method = %q", recorder.method)
	}
}
