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

package general_test

import (
	"context"
	"testing"

	"github.com/qinxin0720/go-nmcli/general"
	"github.com/qinxin0720/go-nmcli/internal/testutil"
)

const testHostname = "nmcli-test-host"

func TestGeneralReadOnly(t *testing.T) {
	testutil.Live(t)
	c := testutil.Open(t)
	ctx := context.Background()

	if _, err := general.Hostname(ctx, c); err != nil {
		t.Fatal(err)
	}
	level, domains, err := general.GetLogging(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("logging level=%s domains=%s", level, domains)
}

func TestSetHostname(t *testing.T) {
	testutil.Destructive(t)
	c := testutil.Open(t)
	old, err := general.Hostname(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := general.SetHostname(context.Background(), c, old); err != nil {
			t.Logf("restore hostname failed: %v", err)
		}
	})
	if err := general.SetHostname(context.Background(), c, testHostname); err != nil {
		t.Fatal(err)
	}
}
