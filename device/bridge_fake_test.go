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

// These tests drive the bridge create/list/delete flow against the in-memory
// fake in internal/nmfake, so they run without a system bus.

func TestFakeCreateBridgeWithSettings(t *testing.T) {
	ctx := context.Background()
	c := nmfake.NewBus().Conn()
	defer c.Close()

	b, err := CreateBridgeWithSettings(ctx, c, "brf0", "brf0", core.NewBridgeConnection("brf0", "brf0"))
	if err != nil {
		t.Fatal(err)
	}
	iface, err := b.Device.Interface(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if iface != "brf0" {
		t.Fatalf("bridge interface = %q, want brf0", iface)
	}
	typ, err := b.Device.Type(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if typ != DeviceTypeBridge {
		t.Fatalf("bridge device type = %v, want DeviceTypeBridge", typ)
	}
	uuid, err := b.UUID(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if uuid == "" {
		t.Fatal("bridge profile has no UUID")
	}

	// The same profile ID must be rejected.
	if _, err := CreateBridgeWithSettings(ctx, c, "brf0", "brf1", core.NewBridgeConnection("brf0", "brf1")); !errors.Is(err, core.ErrAlreadyExists) {
		t.Fatalf("duplicate ID: err = %v, want ErrAlreadyExists", err)
	}
	// A realised interface must be rejected too.
	if _, err := CreateBridgeWithSettings(ctx, c, "brf2", "brf0", core.NewBridgeConnection("brf2", "brf0")); !errors.Is(err, core.ErrAlreadyExists) {
		t.Fatalf("taken interface: err = %v, want ErrAlreadyExists", err)
	}

	bridges, err := ListBridges(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(bridges) != 1 || bridges[0].Device.Path != b.Device.Path {
		t.Fatalf("ListBridges = %v, want [%s]", bridgePaths(bridges), b.Device.Path)
	}

	found, err := FindBridgeByInterface(ctx, c, "brf0")
	if err != nil {
		t.Fatal(err)
	}
	if found.Device.Path != b.Device.Path {
		t.Fatalf("FindBridgeByInterface = %s, want %s", found.Device.Path, b.Device.Path)
	}
}

func TestFakeBridgeDelete(t *testing.T) {
	ctx := context.Background()
	c := nmfake.NewBus().Conn()
	defer c.Close()

	b, err := CreateBridgeWithSettings(ctx, c, "brd0", "brd0", core.NewBridgeConnection("brd0", "brd0"))
	if err != nil {
		t.Fatal(err)
	}

	if err := b.Delete(ctx); err != nil {
		t.Fatal(err)
	}

	if _, err := FindBridgeByInterface(ctx, c, "brd0"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("FindBridgeByInterface after Delete: err = %v, want ErrNotFound", err)
	}
	profiles, err := connection.Connections(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) != 0 {
		t.Fatalf("profiles after Delete = %v, want none", profilePaths(profiles))
	}
}

func bridgePaths(bridges []*Bridge) []any {
	out := make([]any, len(bridges))
	for i, b := range bridges {
		out[i] = b.Device.Path
	}
	return out
}

func profilePaths(profiles []*connection.Connection) []any {
	out := make([]any, len(profiles))
	for i, p := range profiles {
		out[i] = p.Path
	}
	return out
}
