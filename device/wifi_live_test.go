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
	wifiTestSSID       = "" // Set locally before running TestConnectToSSID.
	wifiTestPassword   = "" // Set locally before running TestConnectToSSID.
	wifiTestSettingPSK = "not-a-real-password"
	wifiTestTimeout    = 30 * time.Second
)

func TestWiFiSettings(t *testing.T) {
	s := nmcli.NewWiFiConnection("test-ssid", "test-ssid", wifiTestSettingPSK)
	if _, ok := s["802-11-wireless"]["ssid"]; !ok {
		t.Fatal("missing 802-11-wireless.ssid")
	}
	if got := s["802-11-wireless-security"]["psk"].Value(); got != wifiTestSettingPSK {
		t.Fatalf("psk = %v, want %q", got, wifiTestSettingPSK)
	}
}

func TestConnectToSSID(t *testing.T) {
	testutil.Destructive(t)
	if wifiTestSSID == "" || wifiTestPassword == "" {
		t.Skip("set wifiTestSSID and wifiTestPassword in this file before running")
	}

	c := testutil.Open(t)
	ctx, cancel := context.WithTimeout(context.Background(), wifiTestTimeout+30*time.Second)
	defer cancel()

	devices, err := device.ListWireless(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) == 0 {
		t.Skip("no Wi-Fi device")
	}
	w := devices[0]

	aps, err := device.WiFiList(ctx, w, true) // rescan before looking up the SSID
	if err != nil {
		t.Fatal(err)
	}
	var target *device.AccessPoint
	for _, ap := range aps {
		ssid, err := ap.SSID(ctx)
		if err == nil && ssid == wifiTestSSID {
			target = ap
			break
		}
	}
	if target == nil {
		t.Skipf("access point %q not found after rescan", wifiTestSSID)
	}

	active, err := w.ConnectToAP(ctx, target, wifiTestPassword)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("connected to %q via %s", wifiTestSSID, active.Path)
}
