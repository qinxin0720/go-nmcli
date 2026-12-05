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
	"github.com/qinxin0720/go-nmcli/agent"
)

// NewSecretAgent returns a secret agent that answers NetworkManager's secret
// requests (WPA-Enterprise, VPN and other credentials) with provider. Register
// it before activating a connection that needs secrets and Unregister it at
// shutdown:
//
//	secrets := client.NewSecretAgent(func(ctx context.Context, req nmcli.SecretRequest) (nmcli.Settings, error) {
//		return lookupSecrets(req.SettingName)
//	})
//	if err := secrets.Register(ctx, "my-app"); err != nil {
//		return err
//	}
//	defer secrets.Unregister(ctx)
func (c *Client) NewSecretAgent(provider SecretProvider) *SecretAgent {
	return agent.NewSecretAgent(c.conn, provider)
}
