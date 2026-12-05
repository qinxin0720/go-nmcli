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

// Package testutil contains helpers shared by the repository's tests.
package testutil

import (
	"context"
	"testing"

	nmcli "github.com/qinxin0720/go-nmcli"
)

// EnableLiveTests must be set to true locally to run tests that talk to a
// real NetworkManager instance.  Unit tests never require a system bus.
const EnableLiveTests = false

// EnableDestructiveTests additionally gates tests that change network state.
const EnableDestructiveTests = false

// Live skips the calling test unless live NetworkManager tests are enabled.
func Live(t testing.TB) {
	t.Helper()
	if !EnableLiveTests {
		t.Skip("live NetworkManager tests are disabled; set testutil.EnableLiveTests")
	}
}

// Destructive skips the calling test unless both live and destructive tests
// are explicitly enabled in source.
func Destructive(t testing.TB) {
	t.Helper()
	Live(t)
	if !EnableDestructiveTests {
		t.Skip("destructive tests are disabled; set testutil.EnableDestructiveTests")
	}
}

// Open connects to NetworkManager and registers cleanup.  It skips the test
// when no system bus or NetworkManager is available.
func Open(t testing.TB) *nmcli.Conn {
	t.Helper()
	c, err := nmcli.NewWithContext(context.Background())
	if err != nil {
		t.Skipf("NetworkManager D-Bus is unavailable: %v", err)
	}
	t.Cleanup(c.Close)
	return c
}
