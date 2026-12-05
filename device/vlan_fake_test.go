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

package device

import (
	"context"
	"errors"
	"testing"

	"github.com/qinxin0720/go-nmcli/connection"
	"github.com/qinxin0720/go-nmcli/core"
	"github.com/qinxin0720/go-nmcli/internal/nmfake"
)

// These tests drive the VLAN and VXLAN create/list/delete flows against the
// in-memory fake in internal/nmfake, so they run without a system bus.

func TestFakeVLANLifecycle(t *testing.T) {
	ctx := context.Background()
	c := nmfake.NewBus().Conn()
	defer c.Close()

	v, err := CreateVLAN(ctx, c, "vl0", "vl0", "eth0", 10)
	if err != nil {
		t.Fatal(err)
	}
	iface, err := v.Device.Interface(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if iface != "vl0" {
		t.Fatalf("VLAN interface = %q, want vl0", iface)
	}
	typ, err := v.Device.Type(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if typ != DeviceTypeVLAN {
		t.Fatalf("VLAN device type = %v, want DeviceTypeVLAN", typ)
	}
	if uuid, err := v.UUID(ctx); err != nil || uuid == "" {
		t.Fatalf("VLAN UUID = %q, %v; want non-empty", uuid, err)
	}

	vlans, err := ListVLANs(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(vlans) != 1 || vlans[0].Device.Path != v.Device.Path {
		t.Fatalf("ListVLANs = %v, want [%s]", vlans, v.Device.Path)
	}
	found, err := FindVLANByInterface(ctx, c, "vl0")
	if err != nil {
		t.Fatal(err)
	}
	if found.Device.Path != v.Device.Path {
		t.Fatalf("FindVLANByInterface = %s, want %s", found.Device.Path, v.Device.Path)
	}

	if err := v.Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := FindVLANByInterface(ctx, c, "vl0"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("FindVLANByInterface after Delete: err = %v, want ErrNotFound", err)
	}
	profiles, err := connection.Connections(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 0 {
		t.Fatalf("profiles after Delete = %v, want none", profiles)
	}
}

func TestFakeVLANValidation(t *testing.T) {
	ctx := context.Background()
	c := nmfake.NewBus().Conn()
	defer c.Close()

	if _, err := CreateVLAN(ctx, c, "", "vl0", "eth0", 10); !errors.Is(err, core.ErrInvalidArgs) {
		t.Fatalf("empty ID: err = %v, want ErrInvalidArgs", err)
	}
	if _, err := CreateVLAN(ctx, c, "vl0", "", "eth0", 10); !errors.Is(err, core.ErrInvalidArgs) {
		t.Fatalf("empty interface: err = %v, want ErrInvalidArgs", err)
	}
	if _, err := CreateVLAN(ctx, c, "vl0", "vl0", "", 10); !errors.Is(err, core.ErrInvalidArgs) {
		t.Fatalf("empty parent: err = %v, want ErrInvalidArgs", err)
	}
	if _, err := CreateVLANWithSettings(ctx, c, "vl0", "", nil); !errors.Is(err, core.ErrInvalidArgs) {
		t.Fatalf("empty interface (settings): err = %v, want ErrInvalidArgs", err)
	}
}

func TestFakeVXLANLifecycle(t *testing.T) {
	ctx := context.Background()
	c := nmfake.NewBus().Conn()
	defer c.Close()

	v, err := CreateVXLAN(ctx, c, "vx0", "vx0", "eth0", "239.1.1.1", 10)
	if err != nil {
		t.Fatal(err)
	}
	iface, err := v.Device.Interface(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if iface != "vx0" {
		t.Fatalf("VXLAN interface = %q, want vx0", iface)
	}
	typ, err := v.Device.Type(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if typ != DeviceTypeVXLAN {
		t.Fatalf("VXLAN device type = %v, want DeviceTypeVXLAN", typ)
	}

	vxlans, err := ListVXLANs(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(vxlans) != 1 || vxlans[0].Device.Path != v.Device.Path {
		t.Fatalf("ListVXLANs = %v, want [%s]", vxlans, v.Device.Path)
	}
	found, err := FindVXLANByInterface(ctx, c, "vx0")
	if err != nil {
		t.Fatal(err)
	}
	if found.Device.Path != v.Device.Path {
		t.Fatalf("FindVXLANByInterface = %s, want %s", found.Device.Path, v.Device.Path)
	}

	if err := v.Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := FindVXLANByInterface(ctx, c, "vx0"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("FindVXLANByInterface after Delete: err = %v, want ErrNotFound", err)
	}
}

func TestFakeVXLANValidation(t *testing.T) {
	ctx := context.Background()
	c := nmfake.NewBus().Conn()
	defer c.Close()

	if _, err := CreateVXLAN(ctx, c, "", "vx0", "eth0", "239.1.1.1", 10); !errors.Is(err, core.ErrInvalidArgs) {
		t.Fatalf("empty ID: err = %v, want ErrInvalidArgs", err)
	}
	if _, err := CreateVXLAN(ctx, c, "vx0", "vx0", "eth0", "239.1.1.1", 0); !errors.Is(err, core.ErrInvalidArgs) {
		t.Fatalf("zero VNI: err = %v, want ErrInvalidArgs", err)
	}
	if _, err := CreateVXLANWithSettings(ctx, c, "", "vx0", nil); !errors.Is(err, core.ErrInvalidArgs) {
		t.Fatalf("empty ID (settings): err = %v, want ErrInvalidArgs", err)
	}
}
