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

package general

import (
	"context"
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
)

// reloadRecorder captures the Manager.Reload call without contacting D-Bus.
type reloadRecorder struct {
	dbus.BusObject
	method string
	flags  dbus.Flags
	args   []any
}

func (r *reloadRecorder) CallWithContext(_ context.Context, method string, flags dbus.Flags, args ...any) *dbus.Call {
	r.method = method
	r.flags = flags
	r.args = args
	return &dbus.Call{}
}

func TestReloadFlags(t *testing.T) {
	if ReloadFlagNone != 0 || ReloadFlagConf != 0x1 || ReloadFlagDNSRC != 0x2 ||
		ReloadFlagDNSFull != 0x4 || ReloadFlagAll != 0x7 {
		t.Fatalf("unexpected reload flags: none=%#x conf=%#x dns-rc=%#x dns-full=%#x all=%#x",
			uint32(ReloadFlagNone), uint32(ReloadFlagConf), uint32(ReloadFlagDNSRC),
			uint32(ReloadFlagDNSFull), uint32(ReloadFlagAll))
	}

	flags := ReloadFlagConf | ReloadFlagDNSFull
	if !flags.Has(ReloadFlagConf) || !flags.Has(ReloadFlagDNSFull) {
		t.Fatal("combined flags should contain both bits")
	}
	if flags.Has(ReloadFlagDNSRC) || !ReloadFlagAll.Has(flags) {
		t.Fatal("Has should report only set bits")
	}
}

func TestReloadPassesFlags(t *testing.T) {
	recorder := &reloadRecorder{}
	c := core.NewWithObjects(recorder, nil)
	flags := ReloadFlagConf | ReloadFlagDNSRC

	if err := Reload(context.Background(), c, flags); err != nil {
		t.Fatal(err)
	}
	if recorder.method != dbusManagerInterface+".Reload" {
		t.Fatalf("method = %q", recorder.method)
	}
	if recorder.flags != 0 {
		t.Fatalf("D-Bus flags = %#x, want 0", uint32(recorder.flags))
	}
	if len(recorder.args) != 1 {
		t.Fatalf("got %d args, want 1", len(recorder.args))
	}
	if got, ok := recorder.args[0].(uint32); !ok || got != uint32(flags) {
		t.Fatalf("arg = %#v (%T), want uint32(%#x)", recorder.args[0], recorder.args[0], uint32(flags))
	}
}

func TestReloadNoFlags(t *testing.T) {
	recorder := &reloadRecorder{}
	c := core.NewWithObjects(recorder, nil)

	if err := Reload(context.Background(), c, ReloadFlagNone); err != nil {
		t.Fatal(err)
	}
	if got, ok := recorder.args[0].(uint32); !ok || got != 0 {
		t.Fatalf("arg = %#v, want uint32(0)", recorder.args[0])
	}
}
