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
	"time"

	"github.com/qinxin0720/go-nmcli/connection"
	"github.com/qinxin0720/go-nmcli/core"
	"github.com/qinxin0720/go-nmcli/internal/nmfake"
)

func TestFakeBridgePorts(t *testing.T) {
	ctx := context.Background()
	bus := nmfake.NewBus()
	c := bus.Conn()
	defer c.Close()

	b, err := CreateBridgeWithSettings(ctx, c, "brp0", "brp0", core.NewBridgeConnection("brp0", "brp0"))
	if err != nil {
		t.Fatal(err)
	}
	ethPath := bus.AddDevice("ethp0", uint32(core.DeviceTypeEthernet))
	eth := NewDevice(c, ethPath)
	if _, err := connection.Add(ctx, c, core.NewEthernetConnection("ethp0", "ethp0")); err != nil {
		t.Fatal(err)
	}
	uuid, err := b.UUID(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if err := b.AddPort(ctx, eth); err != nil {
		t.Fatal(err)
	}
	ports, err := b.Ports(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(ports) != 1 || ports[0].Path != ethPath {
		t.Fatalf("Ports = %v, want [%s]", ports, ethPath)
	}
	// Enslaving twice must be rejected.
	if err := b.AddPort(ctx, eth); !errors.Is(err, core.ErrAlreadyExists) {
		t.Fatalf("duplicate AddPort: err = %v, want ErrAlreadyExists", err)
	}
	// The port profile is rewritten as a bridge port.
	settings := settingsForInterface(t, ctx, c, "ethp0")
	testVariantString(t, settings, settingConnection, "master", uuid)
	testVariantString(t, settings, settingConnection, "slave-type", "bridge")
	testVariantString(t, settings, settingIPv4, "method", "disabled")
	if _, ok := settings[settingBridgePort]; !ok {
		t.Fatal("bridge-port section missing from port profile")
	}

	if err := b.RemovePort(ctx, eth); err != nil {
		t.Fatal(err)
	}
	settings = settingsForInterface(t, ctx, c, "ethp0")
	if master := settingString(settings, settingConnection, "master"); master != "" {
		t.Fatalf("master after RemovePort = %q, want empty", master)
	}
	testVariantString(t, settings, settingIPv4, "method", "auto")
	if _, ok := settings[settingBridgePort]; ok {
		t.Fatal("bridge-port section should be removed after RemovePort")
	}
	ports, err = b.Ports(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(ports) != 0 {
		t.Fatalf("Ports after RemovePort = %v, want none", ports)
	}
}

func TestFakeBridgeMigrateDevice(t *testing.T) {
	ctx := context.Background()
	bus := nmfake.NewBus()
	c := bus.Conn()
	defer c.Close()

	b, err := CreateBridgeWithSettings(ctx, c, "brm0", "brm0", core.NewBridgeConnection("brm0", "brm0"))
	if err != nil {
		t.Fatal(err)
	}
	bridgeUUID, err := b.UUID(ctx)
	if err != nil {
		t.Fatal(err)
	}

	ethPath := bus.AddDevice("ethm0", uint32(core.DeviceTypeEthernet))
	eth := NewDevice(c, ethPath)
	ethProfile, err := connection.Add(ctx, c, core.NewEthernetConnection("ethm0", "ethm0"))
	if err != nil {
		t.Fatal(err)
	}
	ethActive, err := ethProfile.Activate(ctx, ethPath, noObject)
	if err != nil {
		t.Fatal(err)
	}
	bus.SetActiveIP4Config(ethActive.Path, nmfake.IPAddress{Address: "192.168.1.60", Prefix: 24})

	if err := b.MigrateDevice(ctx, eth, 2*time.Second); err != nil {
		t.Fatal(err)
	}

	// The bridge profile carries the migrated address.
	bridgeSettings := settingsForInterface(t, ctx, c, "brm0")
	testVariantString(t, bridgeSettings, settingIPv4, "method", "manual")
	if addrs := settingsAddresses(bridgeSettings, settingIPv4); len(addrs) != 1 || addrs[0] != "192.168.1.60" {
		t.Fatalf("bridge addresses = %v, want [192.168.1.60]", addrs)
	}

	// The source device is now a bridge port without IP configuration.
	portSettings := settingsForInterface(t, ctx, c, "ethm0")
	testVariantString(t, portSettings, settingConnection, "master", bridgeUUID)
	testVariantString(t, portSettings, settingConnection, "slave-type", "bridge")
	testVariantString(t, portSettings, settingIPv4, "method", "disabled")
	if _, ok := portSettings[settingBridgePort]; !ok {
		t.Fatal("bridge-port section missing from migrated port profile")
	}

	ports, err := b.Ports(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(ports) != 1 || ports[0].Path != ethPath {
		t.Fatalf("Ports = %v, want [%s]", ports, ethPath)
	}
}
