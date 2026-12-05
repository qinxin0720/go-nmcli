# nmcli 能力清单

目标：按 `nmcli` 的**命令树**逐项实现等价能力。仍然不解析命令行、不格式化 CLI 输出；这里只把 `nmcli <object> <command>` 作为功能边界，底层全部走 NetworkManager D-Bus。

规则：每一轮只做一个命令（或一个明确的小子命令组），完成后更新本清单并单独汇报，便于你逐项验证。

代码按 `nmcli` 命令树分到子包，且**实现也放在子包里**，不再是 API 转发：

- `general/`、`networking/`、`radio/`、`connection/`、`device/`、`monitor/`
- `core/` 只保留共享的连接、D-Bus 常量、类型、错误和 settings 构造
- 根 `nmcli` 包只保留构造函数和共享类型别名；命令调用形式为 `general.Status(ctx, c)`、`device.Status(ctx, c)` 等

状态：

- ✅ 已有等价 D-Bus API
- 🟡 部分覆盖
- ⬜ 未实现

## 顶层

| 命令 | 状态 | 对应 API / 备注 |
| --- | --- | --- |
| `nmcli -v` | ✅ | `general.Status(ctx, c).Version` |
| `nmcli monitor` | ✅ | `monitor.Subscribe(ctx, c)` |
| `nmcli general` | 见下 | |
| `nmcli networking` | 见下 | |
| `nmcli radio` | 见下 | |
| `nmcli connection` | 见下 | |
| `nmcli device` | 见下 | |
| `agent secret` | ✅ | `agent.SecretAgent` / `Client.NewSecretAgent`：注册到 AgentManager，provider 回调返回 secrets（WPA-Enterprise、VPN 等） |
| `agent polkit` | ⬜ | 刻意不实现：polkit agent 拥有系统级授权对话框，属安全敏感的桌面组件；库只返回 `ErrPermissionDenied` |

全局选项如 `-t/-m/-f/-p/-c/-a/-s/-w` 属于 CLI 展示/交互层，不在本清单的实现范围内；其中 `--wait` 的语义由各操作的 `context`/timeout 参数承担。

## `nmcli general`

| 命令 | 状态 | 对应 API |
| --- | --- | --- |
| `status` | ✅ | `general.Status` |
| `hostname [<hostname>]` | ✅ | `general.Hostname` / `general.SetHostname` |
| `permissions` | ✅ | `general.GetPermissions` |
| `logging [level ...] [domains ...]` | ✅ | `general.GetLogging` / `general.SetLogging` |
| `reload [<flags>]` | ✅ | `general.Reload(ctx, c, ReloadFlags)`；`conf`/`dns-rc`/`dns-full`/`all`，`0` 表示全部 |

## `nmcli networking`

| 命令 | 状态 | 对应 API |
| --- | --- | --- |
| `on` | ✅ | `networking.On` |
| `off` | ✅ | `networking.Off` |
| `connectivity [check]` | ✅ | `networking.ConnectivityState` / `networking.Check` |

## `nmcli radio`

| 命令 | 状态 | 对应 API |
| --- | --- | --- |
| `all [on/off]` | ✅ | `radio.All` / `radio.AllOn` / `radio.AllOff` |
| `wifi [on/off]` | ✅ | `radio.WiFiEnabled` / `radio.WiFiOn` / `radio.WiFiOff` |
| `wwan [on/off]` | ✅ | `radio.WWANEnabled` / `radio.WWANOn` / `radio.WWANOff` |

## `nmcli connection`

| 命令 | 状态 | 对应 API / 备注 |
| --- | --- | --- |
| `show [--active] [--order ...]` | ✅ | `connection.List` / `connection.ListOrder`，支持 active 过滤、多字段排序和 `-` 反向 |
| `show [id\|uuid\|path\|apath] <ID>` | ✅ | `connection.ConnectionsBy` / `connection.Show` |
| `up [id\|uuid\|path] ...` | ✅ | `connection.Up`，支持省略 ID + ifname、ap、passwd-file，默认等待 90s |
| `down [id\|uuid\|path\|apath] ...` | ✅ | `connection.Down`，支持多个 ID，默认等待 10s |
| `add` | ✅ | `New*Connection` builders + `connection.Add2`；常用类型有 typed config（`Client.Add*`），软件设备用 `Client.Create*` 一步创建并激活；原始 `Settings` 可表达任意类型 |
| `modify [--temporary] ...` | ✅ | `connection.Modify` / `connection.ModifyTemporary`，含 `+`/`-` 和 `remove <setting>`；对象层可用 `Diff*Config` + `Client.ApplyConfig` 做幂等更新，或用 `Client.EnsureConfig` 按 ID 创建或更新 |
| `clone [--temporary] ...` | ✅ | `connection.Clone` |
| `edit ...` | ✅ | `Client.Edit` / `connection.Edit`（`Update2` + 版本检查）提供原子更新；交互式编辑器属 CLI UI，不在库内实现 |
| `delete ...` | ✅ | `connection.Delete` |
| `monitor ...` | ✅ | `connection.MonitorConnections` |
| `reload` | ✅ | `connection.Reload` |
| `load <filename>...` | ✅ | `connection.Load` |
| `import [--temporary] type <type> file <file>` | ✅ | keyfile：`connection.Load` / `Client.LoadKeyfiles`（走 NM keyfile 插件，文件需对 NM 进程可读）；库自有格式：`connection.Import`（无损 JSON） |
| `export [id\|uuid\|path] <ID> [file]` | 🟡 | `connection.Export` 为无损 JSON。keyfile 文本导出无对应 D-Bus 方法（libnm 的 keyfile 写入是本地库能力），无法在纯 D-Bus 客户端中实现 |
| `migrate [--plugin plugin] [ID...]` | ✅ | `connection.Migrate`，空 plugin 默认 `keyfile`，无 ID 迁移全部；需要 NM 1.38+ |

## `nmcli device`

| 命令 | 状态 | 对应 API / 备注 |
| --- | --- | --- |
| `status` | ✅ | `device.Status` |
| `show [<ifname>]` | ✅ | `device.Show` / `Device.Properties` |
| `set [ifname] <ifname> [autoconnect ...] [managed ...]` | ✅ | `device.Set` |
| `connect <ifname>` | ✅ | `device.Connect` |
| `reapply <ifname>` | ✅ | `device.Reapply` |
| `modify <ifname> ([+\|-]setting.property value)+` | ✅ | `device.Modify` |
| `disconnect <ifname>...` | ✅ | `device.Disconnect` |
| `delete <ifname>...` | ✅ | `device.Delete` |
| `monitor <ifname>...` | ✅ | `monitor.SubscribeDevice(ctx, c, ifname)` / `Client.WatchDeviceInterface`；按设备路径过滤状态、AP 与属性事件 |
| `wifi list [ifname ...] [bssid ...] [--rescan ...]` | ✅ | `device.WiFiList` / `WirelessDevice.Scan` |
| `wifi connect <SSID> [password ...] [bssid ...] [name ...] [private ...] [hidden ...]` | ✅ | `device.WiFiConnect` / `ConnectToAP`，`opts` 支持 `WithWirelessHidden` / `WithPrivateUser`；类型化 `WiFiConfig.Hidden/WEP/Private`（`Client.AddWiFi`），WEP 亦可用 `NewWEPConnection` |
| `wifi hotspot [band ...] [channel ...] ...` | ✅ | `HotspotConfig.Band/Channel`；低层 `device.Hotspot` + `WithWirelessBand` / `WithWirelessChannel` |
| `wifi rescan [ifname ...] [ssid ...]` | ✅ | `WirelessDevice.ScanWith(ScanOptions{SSIDs})` / `Client.ScanWiFi(..., ScanOptions)` |
| `wifi show-password [ifname ...]` | ✅ | `Client.WiFiPassword(ifname)` / `WirelessDevice.ShowPassword` / `Connection.WiFiPassword`；支持 WPA-PSK、WEP、802.1X |
| `lldp [list [ifname ...]]` | ✅ | `device.LLDP` / `Device.LLDPNeighbors` |

## 嵌入 Go 应用

| 能力 | 状态 | 对应 API / 说明 |
| --- | --- | --- |
| 单例客户端、并发调用 | ✅ | `nmcli.NewClient` + 共享 `*Client`；对象句柄只读 |
| 生命周期与关闭 | ✅ | `Client.Close` / `Client.Done` / `Client.Connected` |
| 启动时序 | ✅ | `Client.WaitReady` 轮询到 NetworkManager 可响应；瞬时错误重试 |
| 超时与取消 | ✅ | 所有 API 接收 `context.Context`；`context.Canceled` / `DeadlineExceeded` 可被 `errors.Is` 识别 |
| 版本能力判断 | ✅ | `Client.Version` / `VersionInfo` / `VersionAtLeast` |
| 错误分类 | ✅ | `ErrPermissionDenied`、`ErrNotFound`、`ErrAlreadyExists` 等 sentinel |
| 软件设备对象层 | ✅ | `Client.CreateBridge/Bond/VLAN/VXLAN`（存 profile + 激活 + 返回句柄）与 `Bridges/Bonds/VLANs/VXLANs` + `*ByInterface` 查询；桥/共用 `AddPort`/`RemovePort`/`Delete` 端口模型 |
| 会话总线 / 自定义连接 | ✅ | `NewSessionClient` / `NewClientWithConn` / `core.NewConnection` |
| 事件订阅 | ✅ | 按发送者和路径过滤信号，支持 `EventKind` 过滤与按接口订阅；有界缓冲，消费过慢时丢弃并通过错误通道报告 `ErrChannelFull`（与 nmcli monitor 一致） |
| 后台自动重连 | 🟡 | 刻意不做透明重连：总线断开后对象路径与句柄会失效，隐藏重建会产生陈旧句柄。用 `Client.Connected`/`Done` 检测，断开后重建 `Client` 并重新枚举 |
| 交互式密钥代理 | ✅ | `agent.SecretAgent` + provider 回调；交互式提示由调用方在 provider 内实现（终端、GUI、密钥库均可），库不绑定 UI |
| polkit 代理 | ⬜ | 刻意不实现：非 root 操作依赖系统 polkit，库不弹出授权对话框，只返回 `ErrPermissionDenied` |

## 推荐顺序

按“小而独立、可只读验证、风险递增”排列：

1. `nmcli device monitor`（按 ifname 过滤）
2. ~~`nmcli device wifi show-password`~~（已完成）
3. `nmcli device wifi connect` 的 hidden/private/WEP 参数
4. `nmcli device wifi hotspot` 的 band/channel
5. `nmcli connection add` 的连接类型逐个补齐
6. `nmcli connection import/export` 的 keyfile 格式
7. ~~`nmcli agent secret`~~（已完成）；`polkit` 刻意不做

每轮交付：

- 只改上述一行对应的功能
- 一个功能源文件（必要时）+ 一个 `_test.go`
- 默认跳过的只读 live 测试（常量开关，不用 flags）
- `go test ./... && go vet ./... && go build ./...`
- 单独汇报，等你确认后再做下一项
