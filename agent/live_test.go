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

package agent_test

import (
	"context"
	"testing"

	"github.com/qinxin0720/go-nmcli/agent"
	"github.com/qinxin0720/go-nmcli/core"
	"github.com/qinxin0720/go-nmcli/internal/testutil"
)

func TestSecretAgentRegisterLive(t *testing.T) {
	testutil.Live(t)
	c := testutil.Open(t)

	a := agent.NewSecretAgent(c, func(context.Context, agent.SecretRequest) (agent.Settings, error) {
		return nil, core.ErrNoSecrets
	})
	ctx := context.Background()
	if err := a.Register(ctx, "go-nmcli-test"); err != nil {
		t.Fatal(err)
	}
	if err := a.Unregister(ctx); err != nil {
		t.Fatal(err)
	}
}
