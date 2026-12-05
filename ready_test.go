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
	"testing"
	"time"
)

func TestWaitReadyEventuallySucceeds(t *testing.T) {
	calls := 0
	err := waitReady(context.Background(), time.Millisecond, func(context.Context) error {
		calls++
		if calls < 3 {
			return ErrNotFound
		}
		return nil
	})
	if err != nil {
		t.Fatalf("waitReady = %v, want nil", err)
	}
	if calls != 3 {
		t.Fatalf("probe calls = %d, want 3", calls)
	}
}

func TestWaitReadyReturnsPermanentError(t *testing.T) {
	calls := 0
	err := waitReady(context.Background(), time.Millisecond, func(context.Context) error {
		calls++
		return ErrPermissionDenied
	})
	if !errors.Is(err, ErrPermissionDenied) {
		t.Fatalf("waitReady = %v, want ErrPermissionDenied", err)
	}
	if calls != 1 {
		t.Fatalf("probe calls = %d, want 1", calls)
	}
}

func TestWaitReadyHonorsContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	err := waitReady(ctx, time.Millisecond, func(context.Context) error {
		return ErrNotFound
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("waitReady = %v, want context.DeadlineExceeded", err)
	}
}

func TestWaitReadyRejectsNilClient(t *testing.T) {
	var client *Client
	if err := client.WaitReady(context.Background()); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("nil client error = %v, want ErrInvalidArgs", err)
	}
	if err := client.WaitReadyWithInterval(context.Background(), time.Millisecond); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("nil client error = %v, want ErrInvalidArgs", err)
	}
}

func TestRetryableReadyError(t *testing.T) {
	tests := []struct {
		err  error
		want bool
	}{
		{ErrNotFound, true},
		{ErrAlreadyExists, true},
		{ErrPermissionDenied, false},
		{ErrInvalidArgs, false},
		{ErrNotSupported, false},
		{ErrClosed, false},
		{context.Canceled, false},
		{context.DeadlineExceeded, false},
	}
	for _, tt := range tests {
		if got := retryableReadyError(tt.err); got != tt.want {
			t.Fatalf("retryableReadyError(%v) = %t, want %t", tt.err, got, tt.want)
		}
	}
}
