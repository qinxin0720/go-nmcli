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

// Package core provides the shared foundation for the go-nmcli command
// packages: the D-Bus connection, constants, enums, errors, settings types,
// property helpers and event types.
//
// Pure enumerations (manager and device states, device types, connectivity,
// Wi-Fi modes and flags) live in the dependency-free core/enums package and
// are re-exported here for compatibility.
//
// Domain operations live in the nmcli command-group packages, which take a
// *core.Conn explicitly. See https://networkmanager.dev/docs/api/latest/ for
// the upstream API reference.
package core
