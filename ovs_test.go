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

package nmcli

import (
	"errors"
	"testing"
)

func TestNormalizeOVSBridgeSpec(t *testing.T) {
	spec, err := normalizeOVSBridgeSpec(OVSBridgeSpec{
		Bridge: OVSBridgeConfig{ID: "br0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if spec.Bridge.Interface != "br0" {
		t.Fatalf("bridge interface = %q", spec.Bridge.Interface)
	}
	if spec.Port.ID != "br0-port" || spec.Port.Interface != "br0-port" {
		t.Fatalf("port = %+v", spec.Port)
	}
	if spec.Interface.ID != "br0-iface" || spec.Interface.Interface != "br0-iface" {
		t.Fatalf("interface = %+v", spec.Interface)
	}
	if spec.Interface.Type != "internal" {
		t.Fatalf("interface type = %q", spec.Interface.Type)
	}
}

func TestNormalizeOVSBridgeSpecRequiresID(t *testing.T) {
	if _, err := normalizeOVSBridgeSpec(OVSBridgeSpec{}); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("err = %v, want ErrInvalidArgs", err)
	}
}

func TestNormalizeOVSBridgeSpecMultiPort(t *testing.T) {
	spec, err := normalizeOVSBridgeSpec(OVSBridgeSpec{
		Bridge: OVSBridgeConfig{ID: "br0"},
		Ports: []OVSPortSpec{
			{
				Port:       OVSPortConfig{VLANMode: "access", Tag: 100},
				Interfaces: []OVSInterfaceConfig{{}},
			},
			{
				Port: OVSPortConfig{BondMode: "balance-slb"},
				Interfaces: []OVSInterfaceConfig{
					{},
					{},
				},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(spec.Ports) != 2 {
		t.Fatalf("ports = %+v", spec.Ports)
	}
	first := spec.Ports[0]
	if first.Port.ID != "br0-port" || first.Port.Interface != "br0-port" {
		t.Fatalf("first port = %+v", first.Port)
	}
	if first.Port.Tag != 100 || first.Port.VLANMode != "access" {
		t.Fatalf("first port VLAN = %+v", first.Port)
	}
	if got := first.Interfaces[0]; got.ID != "br0-iface" || got.Interface != "br0-iface" || got.Type != "internal" {
		t.Fatalf("first interface = %+v", got)
	}
	second := spec.Ports[1]
	if second.Port.ID != "br0-port-2" || second.Port.Interface != "br0-port-2" {
		t.Fatalf("second port = %+v", second.Port)
	}
	if second.Port.BondMode != "balance-slb" {
		t.Fatalf("second port bond = %+v", second.Port)
	}
	if len(second.Interfaces) != 2 {
		t.Fatalf("second interfaces = %+v", second.Interfaces)
	}
	if got := second.Interfaces[0]; got.ID != "br0-port-2-iface" || got.Interface != "br0-port-2-iface" {
		t.Fatalf("second interface 0 = %+v", got)
	}
	if got := second.Interfaces[1]; got.ID != "br0-port-2-iface-2" || got.Interface != "br0-port-2-iface-2" {
		t.Fatalf("second interface 1 = %+v", got)
	}
	if spec.Port.ID != first.Port.ID || spec.Interface.ID != first.Interfaces[0].ID {
		t.Fatalf("legacy fields = %+v / %+v", spec.Port, spec.Interface)
	}
}

func TestNormalizeOVSBridgeSpecRejectsMixedForms(t *testing.T) {
	_, err := normalizeOVSBridgeSpec(OVSBridgeSpec{
		Bridge: OVSBridgeConfig{ID: "br0"},
		Port:   OVSPortConfig{ID: "legacy"},
		Ports: []OVSPortSpec{{
			Interfaces: []OVSInterfaceConfig{{}},
		}},
	})
	if !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("err = %v, want ErrInvalidArgs", err)
	}
}

func TestNormalizeOVSBridgeSpecRejectsPortWithoutInterfaces(t *testing.T) {
	_, err := normalizeOVSBridgeSpec(OVSBridgeSpec{
		Bridge: OVSBridgeConfig{ID: "br0"},
		Ports:  []OVSPortSpec{{Port: OVSPortConfig{ID: "p0"}}},
	})
	if !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("err = %v, want ErrInvalidArgs", err)
	}
}

func TestNormalizeOVSBridgeSpecRejectsDuplicateNames(t *testing.T) {
	_, err := normalizeOVSBridgeSpec(OVSBridgeSpec{
		Bridge: OVSBridgeConfig{ID: "br0"},
		Ports: []OVSPortSpec{
			{Interfaces: []OVSInterfaceConfig{{ID: "same"}}},
			{Interfaces: []OVSInterfaceConfig{{ID: "same"}}},
		},
	})
	if !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("err = %v, want ErrInvalidArgs", err)
	}
}
