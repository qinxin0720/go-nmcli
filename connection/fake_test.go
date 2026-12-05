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

	"github.com/qinxin0720/go-nmcli/core"
	"github.com/qinxin0720/go-nmcli/internal/nmfake"
)

// These tests exercise the profile CRUD and activation paths against the
// in-memory fake in internal/nmfake, so they run without a system bus.

func TestFakeConnectionCRUD(t *testing.T) {
	ctx := context.Background()
	c := nmfake.NewBus().Conn()
	defer c.Close()

	profile, err := Add(ctx, c, core.NewBridgeConnection("crud0", "crud0"))
	if err != nil {
		t.Fatal(err)
	}
	if profile.Path == "" || profile.Path == core.NoObject {
		t.Fatalf("Add returned path %q", profile.Path)
	}

	list, err := Connections(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Path != profile.Path {
		t.Fatalf("Connections = %v, want [%s]", connectionPaths(list), profile.Path)
	}

	id, err := profile.ID(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if id != "crud0" {
		t.Fatalf("ID = %q, want crud0", id)
	}

	got, err := profile.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if s, ok := core.ConnectionID(got); !ok || s != "crud0" {
		t.Fatalf("GetSettings connection.id = %q %v, want crud0", s, ok)
	}

	resolved, err := ResolveConnection(ctx, c, ByID("crud0"))
	if err != nil {
		t.Fatal(err)
	}
	if resolved.Path != profile.Path {
		t.Fatalf("ResolveConnection(ByID) = %s, want %s", resolved.Path, profile.Path)
	}

	if err := profile.Update(ctx, core.NewBridgeConnection("crud1", "crud0")); err != nil {
		t.Fatal(err)
	}
	id, err = profile.ID(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if id != "crud1" {
		t.Fatalf("ID after Update = %q, want crud1", id)
	}

	if err := profile.Delete(ctx); err != nil {
		t.Fatal(err)
	}
	list, err = Connections(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Fatalf("Connections after Delete = %v, want none", connectionPaths(list))
	}
	if _, err := profile.Settings(ctx); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("Settings after Delete: err = %v, want ErrNotFound", err)
	}
}

func TestFakeAddAndActivate(t *testing.T) {
	ctx := context.Background()
	c := nmfake.NewBus().Conn()
	defer c.Close()

	settings := core.NewBridgeConnection("act0", "act0")
	profilePath, activePath, err := AddAndActivateConnection(ctx, c, settings, core.NoObject, core.NoObject)
	if err != nil {
		t.Fatal(err)
	}
	if profilePath == "" || activePath == "" {
		t.Fatalf("AddAndActivateConnection returned %q, %q", profilePath, activePath)
	}

	active, err := WaitForActivation(ctx, c, profilePath, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	state, err := active.State(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if state != ActiveStateActivated {
		t.Fatalf("State = %v, want ActiveStateActivated", state)
	}
	profile, err := active.Profile(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if profile != profilePath {
		t.Fatalf("active profile = %s, want %s", profile, profilePath)
	}
	devices, err := active.Devices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 {
		t.Fatalf("active devices = %v, want exactly one", devices)
	}

	actives, err := ActiveConnections(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(actives) != 1 || actives[0].Path != activePath {
		t.Fatalf("ActiveConnections = %v, want [%s]", activePaths(actives), activePath)
	}

	if err := DeactivateConnection(ctx, c, activePath); err != nil {
		t.Fatal(err)
	}
	actives, err = ActiveConnections(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(actives) != 0 {
		t.Fatalf("ActiveConnections after Deactivate = %v, want none", activePaths(actives))
	}
}

func connectionPaths(list []*Connection) []any {
	out := make([]any, len(list))
	for i, p := range list {
		out[i] = p.Path
	}
	return out
}

func activePaths(list []*ActiveConnection) []any {
	out := make([]any, len(list))
	for i, a := range list {
		out[i] = a.Path
	}
	return out
}
