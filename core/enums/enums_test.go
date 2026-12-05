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

package enums

import "testing"

func TestEnumStrings(t *testing.T) {
	if got := StateConnectedGlobal.String(); got != "connected-global" {
		t.Fatalf("State.String() = %q", got)
	}
	if got := ConnectivityFull.String(); got != "full" {
		t.Fatalf("Connectivity.String() = %q", got)
	}
	if got := DeviceTypeWiFi.String(); got != "wifi" {
		t.Fatalf("DeviceType.String() = %q", got)
	}
	if got := DeviceStateActivated.String(); got != "activated" {
		t.Fatalf("DeviceState.String() = %q", got)
	}
	if got := ActiveStateActivated.String(); got != "activated" {
		t.Fatalf("ActiveConnectionState.String() = %q", got)
	}
	if got := IPTunnelModeGRETAP.String(); got != "gretap" {
		t.Fatalf("IPTunnelMode.String() = %q", got)
	}
}

func TestApSecurityName(t *testing.T) {
	if got := ApSecurityFlags(ApSecKeyMgmtSAE | ApSecPairCCMP).SecurityName(); got != "WPA3-SAE" {
		t.Fatalf("SecurityName() = %q", got)
	}
	if got := ApSecurityFlags(0).SecurityName(); got != "open" {
		t.Fatalf("SecurityName() = %q", got)
	}
}

func TestReloadFlagsHas(t *testing.T) {
	if !ReloadFlagAll.Has(ReloadFlagConf | ReloadFlagDNSRC) {
		t.Fatal("ReloadFlagAll should contain Conf|DNSRC")
	}
	if ReloadFlagConf.Has(ReloadFlagDNSFull) {
		t.Fatal("ReloadFlagConf should not contain DNSFull")
	}
}
