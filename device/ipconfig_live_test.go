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

	"github.com/qinxin0720/go-nmcli/core"
	"github.com/qinxin0720/go-nmcli/device"
	"github.com/qinxin0720/go-nmcli/internal/testutil"
)

const ipConfigTestIface = "docker0"

func TestIPConfigs(t *testing.T) {
	testutil.Live(t)
	c := testutil.Open(t)
	d, err := device.FindByInterface(context.Background(), c, ipConfigTestIface)
	if errors.Is(err, core.ErrNotFound) {
		t.Skipf("interface %s does not exist", ipConfigTestIface)
	}
	if err != nil {
		t.Fatal(err)
	}
	config, err := device.ReadIPConfigs(context.Background(), c, d)
	if err != nil {
		t.Fatal(err)
	}
	if config.V4 == nil && config.V6 == nil {
		t.Fatal("no IP configuration found")
	}
	if config.V4 != nil {
		t.Logf("ipv4 addresses=%v gateway=%s dns=%v", config.V4.Addresses, config.V4.Gateway, config.V4.DNSServers)
	}
	if config.V6 != nil {
		t.Logf("ipv6 addresses=%v gateway=%s", config.V6.Addresses, config.V6.Gateway)
	}
}
