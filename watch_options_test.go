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

func TestFilterWatchStreamKindsAndErrors(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	events := make(chan Event, 3)
	errs := make(chan error, 1)
	events <- StateChangedEvent{}
	events <- DeviceStateChangedEvent{}
	events <- ConnectionUpdatedEvent{}
	close(events)

	sentinel := errors.New("watch failed")
	errs <- sentinel
	close(errs)

	gotEvents, gotErrs := filterWatchStream(ctx, events, errs,
		watchKindFilter(WatchOptions{Kinds: EventKindDevice}))

	var kept []Event
	for ev := range gotEvents {
		kept = append(kept, ev)
	}
	if len(kept) != 1 {
		t.Fatalf("kept %d events, want 1: %#v", len(kept), kept)
	}
	if _, ok := kept[0].(DeviceStateChangedEvent); !ok {
		t.Fatalf("kept event = %T, want DeviceStateChangedEvent", kept[0])
	}

	var forwarded []error
	for err := range gotErrs {
		forwarded = append(forwarded, err)
	}
	if len(forwarded) != 1 || !errors.Is(forwarded[0], sentinel) {
		t.Fatalf("forwarded errors = %v, want [%v]", forwarded, sentinel)
	}
}

func TestFilterWatchStreamCancels(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	events := make(chan Event)
	errs := make(chan error)
	gotEvents, gotErrs := filterWatchStream(ctx, events, errs,
		watchKindFilter(WatchOptions{Kinds: EventKindDevice}))
	cancel()

	timeout := time.After(time.Second)
	select {
	case _, ok := <-gotEvents:
		if ok {
			t.Fatal("event channel should be closed after cancellation")
		}
	case <-timeout:
		t.Fatal("event channel was not closed after cancellation")
	}
	select {
	case _, ok := <-gotErrs:
		if ok {
			t.Fatal("error channel should be closed after cancellation")
		}
	case <-timeout:
		t.Fatal("error channel was not closed after cancellation")
	}
}

func TestWatchKindFilterZeroSelectsAll(t *testing.T) {
	if filter := watchKindFilter(WatchOptions{}); filter != nil {
		t.Fatal("zero kinds should not install a filter")
	}
}
