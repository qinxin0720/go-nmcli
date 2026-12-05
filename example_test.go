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

package nmcli_test

import (
	"fmt"

	nmcli "github.com/qinxin0720/go-nmcli"
)

// Example_bridgeSettings builds a typed bridge profile and inspects the raw
// settings that Client.AddBridge would store.
func Example_bridgeSettings() {
	stp := false
	settings := nmcli.BridgeConfig{ID: "br0", Interface: "br0", STP: &stp}.Settings()

	fmt.Println("type:", settings["connection"]["type"].Value())
	fmt.Println("interface:", settings["connection"]["interface-name"].Value())
	fmt.Println("stp:", settings["bridge"]["stp"].Value())
	// Output:
	// type: bridge
	// interface: br0
	// stp: false
}

// Example_eventKindMatches filters typed events without a D-Bus connection.
// Client.SubscribeKinds applies the same matching to live events.
func Example_eventKindMatches() {
	kind := nmcli.EventKindDevice
	events := []struct {
		label string
		event nmcli.Event
	}{
		{"device state", nmcli.DeviceStateChangedEvent{NewState: nmcli.DeviceStateActivated}},
		{"connection updated", nmcli.ConnectionUpdatedEvent{}},
	}
	for _, item := range events {
		fmt.Printf("%s: %v\n", item.label, kind.Matches(item.event))
	}
	// Output:
	// device state: true
	// connection updated: false
}

// Example_typedConfigDiff compares the settings of a stored profile with a
// desired typed config. Client.ApplyConfig applies the same changes.
func Example_typedConfigDiff() {
	current := nmcli.EthernetConfig{ID: "eth0", Interface: "eth0"}.Settings()
	desired := nmcli.EthernetConfig{
		ID:        "eth0",
		Interface: "eth0",
		IPv4: &nmcli.IPv4Config{
			Addresses: []nmcli.IPv4Address{{Address: "192.168.1.10", Prefix: 24}},
		},
	}
	for _, change := range nmcli.DiffEthernetConfig(current, desired) {
		fmt.Printf("%s.%s\n", change.Section, change.Property)
	}
	// Output:
	// ipv4.address-data
	// ipv4.method
}

// Example_connectionSelector parses the selector syntax accepted by
// connection operations such as Activate and DeleteConnections.
func Example_connectionSelector() {
	for _, value := range []string{
		"Home",
		"id:Home",
		"uuid:2f6f1a",
		"path:/org/freedesktop/NetworkManager/Settings/3",
	} {
		selector, err := nmcli.ParseConnectionSelector(value)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Println(selector)
	}
	// Output:
	// id:Home
	// id:Home
	// uuid:2f6f1a
	// path:/org/freedesktop/NetworkManager/Settings/3
}
