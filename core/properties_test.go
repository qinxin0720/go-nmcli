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

package core

import (
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestPropertyAs(t *testing.T) {
	// getProperties returns unwrapped values.
	raw := map[string]any{
		"State":   uint32(70),
		"Version": "1.58.0",
	}
	state, ok, err := propertyAs[uint32](raw, "State")
	if err != nil || !ok || state != 70 {
		t.Fatalf("propertyAs(State) = %d, %v, %v", state, ok, err)
	}
	version, ok, err := propertyAs[string](raw, "Version")
	if err != nil || !ok || version != "1.58.0" {
		t.Fatalf("propertyAs(Version) = %q, %v, %v", version, ok, err)
	}
	if _, ok, err := propertyAs[uint32](raw, "Missing"); err != nil || ok {
		t.Fatalf("propertyAs(Missing) = %v, %v", ok, err)
	}

	// Direct calls still hold dbus.Variant values.
	variants := map[string]any{
		"State": dbus.MakeVariant(uint32(20)),
	}
	state, ok, err = propertyAs[uint32](variants, "State")
	if err != nil || !ok || state != 20 {
		t.Fatalf("propertyAs(State variant) = %d, %v, %v", state, ok, err)
	}
}
