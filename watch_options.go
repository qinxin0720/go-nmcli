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

import "context"

// WatchOptions controls which events a Client watch receives in addition to
// the object scope selected by the watch method.
type WatchOptions struct {
	// Kinds filters events by type. Zero selects every event in scope.
	Kinds EventKind
}

// WatchDeviceWith watches one device with an event kind filter.
func (c *Client) WatchDeviceWith(ctx context.Context, opts WatchOptions, dev *Device) (<-chan Event, <-chan error, error) {
	return c.WatchDevicesWith(ctx, opts, dev)
}

// WatchDevicesWith watches devices with an event kind filter.
func (c *Client) WatchDevicesWith(ctx context.Context, opts WatchOptions, devices ...*Device) (<-chan Event, <-chan error, error) {
	events, errs, err := c.WatchDevices(ctx, devices...)
	if err != nil {
		return nil, nil, err
	}
	filteredEvents, filteredErrs := filterWatchStream(ctx, events, errs, watchKindFilter(opts))
	return filteredEvents, filteredErrs, nil
}

// WatchConnectionWith watches one profile with an event kind filter.
func (c *Client) WatchConnectionWith(ctx context.Context, opts WatchOptions, profile *Connection) (<-chan Event, <-chan error, error) {
	return c.WatchProfilesWith(ctx, opts, profile)
}

// WatchProfilesWith watches profiles with an event kind filter.
func (c *Client) WatchProfilesWith(ctx context.Context, opts WatchOptions, profiles ...*Connection) (<-chan Event, <-chan error, error) {
	events, errs, err := c.WatchProfiles(ctx, profiles...)
	if err != nil {
		return nil, nil, err
	}
	filteredEvents, filteredErrs := filterWatchStream(ctx, events, errs, watchKindFilter(opts))
	return filteredEvents, filteredErrs, nil
}

// WatchConnectionsWith watches selected profiles with an event kind filter.
// With no selectors it applies the filter to all connection events.
func (c *Client) WatchConnectionsWith(ctx context.Context, opts WatchOptions, selectors ...ConnectionSelector) (<-chan Event, <-chan error, error) {
	events, errs, err := c.WatchConnections(ctx, selectors...)
	if err != nil {
		return nil, nil, err
	}
	filteredEvents, filteredErrs := filterWatchStream(ctx, events, errs, watchKindFilter(opts))
	return filteredEvents, filteredErrs, nil
}

func watchKindFilter(opts WatchOptions) func(Event) bool {
	if opts.Kinds == 0 {
		return nil
	}
	return func(ev Event) bool {
		return opts.Kinds.Matches(ev)
	}
}

// filterWatchStream applies keep to events while forwarding errors and channel
// closure. A nil keep returns the input channels unchanged.
func filterWatchStream(ctx context.Context, events <-chan Event, errs <-chan error, keep func(Event) bool) (<-chan Event, <-chan error) {
	if keep == nil {
		return events, errs
	}
	if ctx == nil {
		ctx = context.Background()
	}

	outEvents := make(chan Event, SignalBuffer)
	outErrs := make(chan error, SignalBuffer)
	go func() {
		defer close(outEvents)
		defer close(outErrs)
		for events != nil || errs != nil {
			select {
			case <-ctx.Done():
				return
			case ev, ok := <-events:
				if !ok {
					events = nil
					continue
				}
				if !keep(ev) {
					continue
				}
				select {
				case outEvents <- ev:
				case <-ctx.Done():
					return
				}
			case err, ok := <-errs:
				if !ok {
					errs = nil
					continue
				}
				select {
				case outErrs <- err:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return outEvents, outErrs
}
