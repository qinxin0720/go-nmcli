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

	"github.com/qinxin0720/go-nmcli/core/enums"
)

// TestEnumAliases guards the re-exports in enums.go: they must stay type
// aliases (not distinct types) so values can flow between core and core/enums
// without conversion, and the methods defined in core/enums must remain
// reachable through core.
func TestEnumAliases(t *testing.T) {
	var d DeviceType = enums.DeviceTypeBridge
	if d != DeviceTypeBridge {
		t.Fatalf("DeviceTypeBridge alias mismatch: %v != %v", d, DeviceTypeBridge)
	}
	if got := DeviceTypeBridge.String(); got != "bridge" {
		t.Fatalf("DeviceTypeBridge.String() = %q, want bridge", got)
	}

	var f ReloadFlags = enums.ReloadFlagConf | enums.ReloadFlagDNSRC
	if !f.Has(ReloadFlagConf) {
		t.Fatal("ReloadFlags alias lost Has")
	}
	if got := ApSecurityFlags(ApSecKeyMgmtSAE).SecurityName(); got != "WPA3-SAE" {
		t.Fatalf("SecurityName() = %q, want WPA3-SAE", got)
	}
}
