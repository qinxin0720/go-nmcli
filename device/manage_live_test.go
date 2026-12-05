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
	"errors"
	"testing"
	"time"

	nmcli "github.com/qinxin0720/go-nmcli"
	"github.com/qinxin0720/go-nmcli/core"
	"github.com/qinxin0720/go-nmcli/device"
	"github.com/qinxin0720/go-nmcli/internal/testutil"
)

const (
	manageTestIface      = "docker0"
	manageTestDNSAddress = "1.1.1.1"
	manageTestCleanup    = 30 * time.Second
)

func findManageTestDevice(t *testing.T, c *nmcli.Conn) *device.Device {
	t.Helper()
	d, err := device.FindByInterface(context.Background(), c, manageTestIface)
	if errors.Is(err, core.ErrNotFound) {
		t.Skipf("interface %s does not exist", manageTestIface)
	}
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestDeviceReadOnly(t *testing.T) {
	testutil.Live(t)
	c := testutil.Open(t)
	d := findManageTestDevice(t, c)

	state, err := d.State(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	autoconnect, err := d.Autoconnect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%s state=%s autoconnect=%t", manageTestIface, state, autoconnect)
}

func TestDeviceModify(t *testing.T) {
	testutil.Destructive(t)
	c := testutil.Open(t)
	d := findManageTestDevice(t, c)

	applied, err := d.GetAppliedConnection(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	original := applied.Settings["ipv4"]["dns-data"]
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), manageTestCleanup)
		defer cancel()
		_ = d.Modify(ctx, nmcli.SettingChange{
			Section: "ipv4", Property: "dns-data", Value: original,
		})
	})
	if err := d.Modify(context.Background(), nmcli.SettingChange{
		Section: "ipv4", Property: "dns-data", Value: []string{manageTestDNSAddress},
	}); err != nil {
		t.Fatal(err)
	}
}

func TestDeviceDisconnect(t *testing.T) {
	testutil.Destructive(t)
	c := testutil.Open(t)
	d := findManageTestDevice(t, c)
	if err := device.Disconnect(context.Background(), d); err != nil {
		t.Fatal(err)
	}
}
