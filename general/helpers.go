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

package general

import "github.com/qinxin0720/go-nmcli/core"

// Shared types and constants used by the general command group.
type (
	State        = core.State
	Connectivity = core.Connectivity
	ReloadFlags  = core.ReloadFlags
)

const (
	dbusManagerPath      = core.ManagerPath
	dbusManagerInterface = core.ManagerInterface

	ReloadFlagNone    = core.ReloadFlagNone
	ReloadFlagConf    = core.ReloadFlagConf
	ReloadFlagDNSRC   = core.ReloadFlagDNSRC
	ReloadFlagDNSFull = core.ReloadFlagDNSFull
	ReloadFlagAll     = core.ReloadFlagAll
)

// ErrNotSupported is returned when the daemon is too old for an operation.
var ErrNotSupported = core.ErrNotSupported
