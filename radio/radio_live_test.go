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

package radio_test

import (
	"context"
	"testing"

	"github.com/qinxin0720/go-nmcli/core"
	"github.com/qinxin0720/go-nmcli/internal/testutil"
	"github.com/qinxin0720/go-nmcli/radio"
)

func TestRadioReadOnly(t *testing.T) {
	testutil.Live(t)
	c := testutil.Open(t)
	ctx := context.Background()

	if _, err := radio.WiFiEnabled(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := radio.WWANEnabled(ctx, c); err != nil {
		t.Fatal(err)
	}
}

func TestSetRadio(t *testing.T) {
	testutil.Destructive(t)
	c := testutil.Open(t)
	ctx := context.Background()

	type radioSwitch struct {
		name     string
		enabled  func(context.Context, *core.Conn) (bool, error)
		hardware func(context.Context, *core.Conn) (bool, error)
		on       func(context.Context, *core.Conn) error
		off      func(context.Context, *core.Conn) error
	}

	for _, sw := range []radioSwitch{
		{
			name:     "wifi",
			enabled:  radio.WiFiEnabled,
			hardware: radio.WirelessHardwareEnabled,
			on:       radio.WiFiOn,
			off:      radio.WiFiOff,
		},
		{
			name:     "wwan",
			enabled:  radio.WWANEnabled,
			hardware: radio.WwanHardwareEnabled,
			on:       radio.WWANOn,
			off:      radio.WWANOff,
		},
	} {
		available, err := sw.hardware(ctx, c)
		if err != nil {
			t.Fatal(err)
		}
		if !available {
			t.Logf("radio %s is disabled by hardware; skipping toggle", sw.name)
			continue
		}

		old, err := sw.enabled(ctx, c)
		if err != nil {
			t.Fatal(err)
		}

		var restore func(context.Context, *core.Conn) error
		if old {
			restore = sw.on
		} else {
			restore = sw.off
		}
		name := sw.name
		t.Cleanup(func() {
			if err := restore(context.Background(), c); err != nil {
				t.Logf("restore radio %s failed: %v", name, err)
			}
		})

		var toggle func(context.Context, *core.Conn) error
		if old {
			toggle = sw.off
		} else {
			toggle = sw.on
		}
		if err := toggle(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
}
