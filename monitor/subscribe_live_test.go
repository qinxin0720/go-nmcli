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

package monitor_test

import (
	"context"
	"testing"
	"time"

	"github.com/qinxin0720/go-nmcli/device"
	"github.com/qinxin0720/go-nmcli/internal/testutil"
	"github.com/qinxin0720/go-nmcli/monitor"
)

const (
	listenDuration = 3 * time.Second
	closeTimeout   = time.Second
)

func drainUntilClosed[T any](t *testing.T, ch <-chan T) {
	t.Helper()
	deadline := time.NewTimer(closeTimeout)
	defer deadline.Stop()
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return
			}
		case <-deadline.C:
			t.Fatal("subscription channel was not closed after context cancellation")
		}
	}
}

func TestSubscribeLive(t *testing.T) {
	testutil.Live(t)
	c := testutil.Open(t)

	ctx, cancel := context.WithTimeout(context.Background(), listenDuration)
	defer cancel()

	events, errs, err := monitor.Subscribe(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	<-ctx.Done()

	drainUntilClosed(t, events)
	drainUntilClosed(t, errs)
}

func TestSubscribeDeviceLive(t *testing.T) {
	testutil.Live(t)
	c := testutil.Open(t)
	ctx := context.Background()

	devices, err := device.List(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) == 0 {
		t.Skip("no devices to watch")
	}
	ifname, err := devices[0].Interface(ctx)
	if err != nil {
		t.Fatal(err)
	}

	watchCtx, cancel := context.WithTimeout(context.Background(), listenDuration)
	defer cancel()

	events, errs, err := monitor.SubscribeDevice(watchCtx, c, ifname)
	if err != nil {
		t.Fatal(err)
	}
	<-watchCtx.Done()

	drainUntilClosed(t, events)
	drainUntilClosed(t, errs)
}
