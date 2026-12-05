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

package device_test

import (
	"context"
	"testing"
	"time"

	nmcli "github.com/qinxin0720/go-nmcli"
	"github.com/qinxin0720/go-nmcli/device"
	"github.com/qinxin0720/go-nmcli/internal/testutil"
)

const (
	bridgeTestName      = "nmcli-test-br0"
	bridgeTestPortIface = "" // Set locally before running the destructive lifecycle test.
	bridgeTestTimeout   = 30 * time.Second
	bridgeTestCleanup   = 30 * time.Second
)

func TestBridgeSettings(t *testing.T) {
	s := nmcli.NewBridgeConnection(bridgeTestName, bridgeTestName)
	if got := s["connection"]["type"].Value(); got != "bridge" {
		t.Fatalf("connection.type = %v, want bridge", got)
	}
	if got := s["connection"]["interface-name"].Value(); got != bridgeTestName {
		t.Fatalf("connection.interface-name = %v", got)
	}

	port := nmcli.NewBridgePortConnection(bridgeTestName+"-port", "eth0", "uuid-123")
	if got := port["connection"]["slave-type"].Value(); got != "bridge" {
		t.Fatalf("connection.slave-type = %v, want bridge", got)
	}
	if got := port["connection"]["master"].Value(); got != "uuid-123" {
		t.Fatalf("connection.master = %v, want uuid-123", got)
	}
}

func TestBridgeList(t *testing.T) {
	testutil.Live(t)
	c := testutil.Open(t)
	bridges, err := device.ListBridges(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range bridges {
		name, err := b.Device.Interface(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		ports, err := b.Ports(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("bridge %s has %d ports", name, len(ports))
	}
}

func TestBridgeLifecycle(t *testing.T) {
	testutil.Destructive(t)
	if bridgeTestPortIface == "" {
		t.Skip("set bridgeTestPortIface in this file before running")
	}

	c := testutil.Open(t)
	ctx, cancel := context.WithTimeout(context.Background(), bridgeTestTimeout+30*time.Second)
	defer cancel()

	d, err := device.FindByInterface(ctx, c, bridgeTestPortIface)
	if err != nil {
		t.Fatal(err)
	}

	b, err := device.CreateBridge(ctx, c, bridgeTestName)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), bridgeTestCleanup)
		defer cancel()
		if err := b.Delete(cleanupCtx); err != nil {
			t.Logf("cleanup failed: %v", err)
		}
	})
	t.Logf("created bridge %s (%s)", bridgeTestName, b.Device.Path)

	conflicts, err := b.CheckIPConflicts(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	if len(conflicts) > 0 {
		t.Fatalf("IP conflicts: %+v", conflicts)
	}
	if err := b.MigrateDevice(ctx, d, bridgeTestTimeout); err != nil {
		t.Fatal(err)
	}
	t.Logf("migrated %s into %s", bridgeTestPortIface, bridgeTestName)
}
