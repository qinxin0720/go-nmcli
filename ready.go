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
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/qinxin0720/go-nmcli/general"
)

// defaultReadyInterval is how often WaitReady probes NetworkManager.
const defaultReadyInterval = 250 * time.Millisecond

// WaitReady blocks until NetworkManager answers D-Bus requests or ctx ends.
//
// NewClient only establishes the bus connection; it does not require the
// NetworkManager daemon to be running yet. Applications that start early
// during boot can therefore create the Client and then wait for the daemon:
//
//	client, err := nmcli.NewClient(ctx)
//	if err != nil {
//	    return err
//	}
//	defer client.Close()
//	if err := client.WaitReady(ctx); err != nil {
//	    return err
//	}
//
// Transient failures such as ServiceUnknown are retried. Permanent failures
// (permission denied, invalid arguments, unsupported API, a closed client)
// are returned immediately. If ctx has no deadline, WaitReady retries until
// ctx is cancelled.
func (c *Client) WaitReady(ctx context.Context) error {
	return c.WaitReadyWithInterval(ctx, defaultReadyInterval)
}

// WaitReadyWithInterval is WaitReady with a custom polling interval. A
// non-positive interval uses defaultReadyInterval.
func (c *Client) WaitReadyWithInterval(ctx context.Context, interval time.Duration) error {
	if c == nil || c.conn == nil {
		return fmt.Errorf("%w: nil Client", ErrInvalidArgs)
	}
	return waitReady(ctx, interval, func(ctx context.Context) error {
		_, err := general.Version(ctx, c.conn)
		return err
	})
}

func waitReady(ctx context.Context, interval time.Duration, probe func(context.Context) error) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if interval <= 0 {
		interval = defaultReadyInterval
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	var lastErr error
	for {
		err := probe(ctx)
		if err == nil {
			return nil
		}
		if !retryableReadyError(err) {
			return err
		}
		lastErr = err

		select {
		case <-ctx.Done():
			return fmt.Errorf("nmcli: waiting for NetworkManager: %w (last error: %v)", ctx.Err(), lastErr)
		case <-ticker.C:
		}
	}
}

func retryableReadyError(err error) bool {
	switch {
	case errors.Is(err, ErrPermissionDenied),
		errors.Is(err, ErrInvalidArgs),
		errors.Is(err, ErrNotSupported),
		errors.Is(err, ErrClosed),
		errors.Is(err, context.Canceled),
		errors.Is(err, context.DeadlineExceeded):
		return false
	default:
		return true
	}
}
