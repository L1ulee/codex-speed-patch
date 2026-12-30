# Codex API Speed Mode 补丁

[English](README_EN.md) · [下载 v0.1.11](https://github.com/L1ulee/codex-speed-patch/releases/tag/v0.1.11) · [更新日志](CHANGELOG.md) · [许可证](LICENSE.md)

这是一个版本感知的 Codex Desktop 补丁器，用于在 API/custom model provider 模式下显示 Codex 原生 Speed 速度选择器。

补丁器复用 Codex 已有的模型目录、`service_tiers`、`service_tier` 配置写入和请求传递流程，补齐 API 登录下 Speed 控件、保存档位读取及续跑/派生线程的权限路径。

## 导航

[快速开始](#快速开始) · [兼容性](#兼容性) · [使用与回滚](#使用与回滚) · [自动维护](#自动维护) · [工作原理与安全机制](#工作原理与安全机制) · [源码构建](#从源码构建) · [状态文件](#状态文件) · [已知限制](#已知限制)

## 快速开始

> **macOS：** 补丁后的应用使用本地 ad-hoc 签名，可能影响自动更新、Keychain、推送等依赖官方签名的功能。正式部署会退出并重启整个应用，请先完成当前任务；完整官方备份可用于恢复。

### 1. 下载

从 [v0.1.11 Release](https://github.com/L1ulee/codex-speed-patch/releases/tag/v0.1.11) 选择对应平台与架构的文件：

| 平台 | 架构 | 下载 |
| --- | --- | --- |
| macOS | Apple Silicon · ARM64 | [codex-speed-patch-darwin-arm64](https://github.com/L1ulee/codex-speed-patch/releases/download/v0.1.11/codex-speed-patch-darwin-arm64) |
| macOS | Intel · AMD64 | [codex-speed-patch-darwin-amd64](https://github.com/L1ulee/codex-speed-patch/releases/download/v0.1.11/codex-speed-patch-darwin-amd64) |
| Windows | AMD64 | [codex-speed-patch-windows-amd64.exe](https://github.com/L1ulee/codex-speed-patch/releases/download/v0.1.11/codex-speed-patch-windows-amd64.exe) |
| Windows | ARM64 | [codex-speed-patch-windows-arm64.exe](https://github.com/L1ulee/codex-speed-patch/releases/download/v0.1.11/codex-speed-patch-windows-arm64.exe) |
| Linux | AMD64 | [codex-speed-patch-linux-amd64](https://github.com/L1ulee/codex-speed-patch/releases/download/v0.1.11/codex-speed-patch-linux-amd64) |
| Linux | ARM64 | [codex-speed-patch-linux-arm64](https://github.com/L1ulee/codex-speed-patch/releases/download/v0.1.11/codex-speed-patch-linux-arm64) |

校验清单：[SHA256SUMS.txt](https://github.com/L1ulee/codex-speed-patch/releases/download/v0.1.11/SHA256SUMS.txt)。请使用同一 Release 的清单核对下载文件。

### 2. 安装并检查状态

macOS Apple Silicon 示例，在下载文件所在目录执行；Intel 用户将文件名替换为 `codex-speed-patch-darwin-amd64`：

```bash
mkdir -p "$HOME/.codex/patches/speed-mode/bin"
chmod +x ./codex-speed-patch-darwin-arm64
cp ./codex-speed-patch-darwin-arm64 "$HOME/.codex/patches/speed-mode/bin/codex-speed-patch"
export PATH="$HOME/.codex/patches/speed-mode/bin:$PATH"

codex-speed-patch version
codex-speed-patch status --app "/Applications/ChatGPT.app"
```

`export PATH` 仅对当前终端生效；后续可使用二进制完整路径，或将该目录加入 Shell 的 `PATH`。Windows/Linux 用户将下载文件重命名为 `codex-speed-patch`（Windows 为 `codex-speed-patch.exe`）并放入 `PATH`；Linux 还需执行 `chmod +x` 赋予可执行权限。

示例应用路径为 `/Applications/ChatGPT.app`；若实际安装为 `Codex.app`，请按实际路径调整 `--app`。

### 3. 应用补丁

**macOS 正式应用：**

```bash
codex-speed-patch repair --allow-macos-production --app "/Applications/ChatGPT.app"
```

`status: scheduled` 表示整包替换已调度。应用重开后，再运行 `status`；`deployment.status: deployed` 表示部署与启动检查完成，失败时查看 `deployment.error` 和 `rolled_back`。

**Windows/Linux 可写安装目录：**

```bash
codex-speed-patch repair
```

自动检测不到安装目录时，用 `--app` 指定路径。权限与软件包限制见[平台说明](#平台说明)。

### 4. 查看结果

`status` 中的应用状态含义如下：

| 状态 | 含义 |
| --- | --- |
| `original` | 尚未应用补丁。 |
| `patched` | 补丁已生效。 |
| `partial` | 控件、请求路径、模型目录或运行组件签名仍需修复。 |
| `unknown` | 当前版本不符合安全补丁规则。 |
| `restored` | manifest 记录应用已经回滚。 |

## 兼容性

| 项目 | 当前值 |
| --- | --- |
| 补丁器版本 | `0.1.11` |
| 补丁规则 | `speed-mode-api-v14` |
| 最新验证 Codex Desktop | `26.1218.51550`（build `48034`） |
| macOS 实测日期 | `2026-12-27` |

<details>
<summary>此前已测试的 Codex Desktop 版本</summary>

`26.1212.41730`、`26.1209.41427`、`26.1204.51411`、`26.1111.71704`、`26.1111.21308`、`26.1106.51428`、`26.1103.60933`、`26.1027.51404`、`26.1021.31345`、`26.1013.40934`、`26.1007.30912`。

</details>

`26.1218.102019` 尚未完成本轮兼容性验证；已验证版本见上表。

macOS Intel、Windows/Linux 发布产物仅完成交叉构建与格式检查。真实上游、自动派生子代理工具、Keychain、推送和实际官方更新安装仍待端到端验证。历史变更与验证记录见 [CHANGELOG.md](CHANGELOG.md)。

### 平台说明

| 平台 | 安装与权限 |
| --- | --- |
| macOS | 提供 Apple Silicon / Intel 构建。正式应用使用 `--allow-macos-production`；临时副本使用 `--allow-macos-test`，同时传入两个参数可测试整包替换。完整 APFS 应用备份可恢复原签名版本。 |
| Windows | 提供 AMD64 / ARM64 构建。安装目录须可写，`Program Files` 等系统目录可能需要管理员权限。安装器更新可能覆盖补丁，`SessionStart` Hook 会重新检测。 |
| Linux | 提供 AMD64 / ARM64 构建。支持可写的 `.deb`、`.rpm` 或解压安装目录；不原位修改挂载中的只读 AppImage，以及不可变的 Snap / Flatpak 软件包。 |

## 使用与回滚

### 推理档位

在 `Model features → Available reasoning efforts` 中按需启用 Max／Ultra；Max 不会被强制勾选，各模型显示的档位以自身能力为准。`Light` 是 `low` 的原生显示文案。

### 常用命令

| 用途 | 命令 |
| --- | --- |
| 查看状态 | `codex-speed-patch status` |
| 自动检测并修复 | `codex-speed-patch repair` |
| macOS 正式部署 | `codex-speed-patch repair --allow-macos-production` |
| 恢复备份 | `codex-speed-patch restore --app "/Applications/ChatGPT.app"` |
| 安装 Hook | `codex-speed-patch install-hook --binary /absolute/path/to/codex-speed-patch` |
| 删除 Hook | `codex-speed-patch remove-hook` |
| 诊断重启 | `codex-speed-patch restart-diagnose` |
| 标记待重启 | `codex-speed-patch mark-restart --session-id SESSION_ID` |
| 延迟重启 | `codex-speed-patch schedule-restart --session-id SESSION_ID --delay 20s` |
| 清除重启状态 | `codex-speed-patch clear-restart` |
| 查看版本 | `codex-speed-patch version` |

### macOS 隔离副本测试

```bash
# 从未补丁的官方签名应用复制
cp -cR "/Applications/ChatGPT.app" "/private/tmp/Codex-Speed-Test.app"

codex-speed-patch repair \
  --allow-macos-test \
  --app "/private/tmp/Codex-Speed-Test.app" \
  --restart=never
```

测试模式仅允许临时目录中的副本；即使副本保留官方签名，也会先完整备份，再执行 ad-hoc 重签。

整包替换测试可以同时传入两个范围参数及独立状态目录：

```bash
codex-speed-patch repair --allow-macos-production --allow-macos-test \
  --app "/private/tmp/Codex-Speed-Test.app" --codex-home "/private/tmp/Codex-Speed-Test-State"
```

这会完整替换指定测试包，并用独立浏览器资料和空认证配置启动；不会复用正式应用的会话。

### macOS 部署与签名

补丁包使用本地 ad-hoc 签名；完整官方备份保留 OpenAI 原始 Developer ID。正式部署会在临时目录中调用现有补丁和签名逻辑，验证后将整个应用包切换到原来的正式路径。

独立的一次性任务请求选定进程退出，按父子关系等待该应用及其后代退出后替换并重启；独立 CLI（如 Orca）使用应用附带的运行时，不会被当作应用助手。已确认的助手会在重挂父进程后继续被追踪。应用在准备后被官方更新时会取消替换，保留新版本。

正式整包部署必需退出与启动应用，`--restart` 仅控制原有原位补丁流程。已经完整补丁且签名链正常的应用返回 `changed: false`，不重复替换或重启。备份和部署日志保存在所选 `--codex-home` 下，用户配置与认证不被复制或改写。

ad-hoc 签名不能保留 OpenAI Developer ID 和原始 TeamIdentifier，可能影响：

- Sparkle 自动更新。
- Keychain 访问组。
- 推送通知。
- Application Groups。
- 依赖官方签名身份的系统服务。

已修改过的应用可使用完整官方备份恢复原签名身份。

### 回滚

```bash
codex-speed-patch restore --app "/Applications/ChatGPT.app"
```

仅当 manifest 记录了备份时，`restore` 才能恢复。先前版本创建的完整备份通常位于：

```text
~/.codex/patches/speed-mode/backups/<APP_VERSION>-<ASAR_HASH>/ChatGPT.app
```

manifest 记录完整 macOS `.app` 备份且版本与安装版本一致时，恢复流程会克隆官方备份，将补丁应用移动到暂存路径，启用官方应用，验证官方签名，最后删除暂存的补丁应用。

同时删除自动维护 hook：

```bash
codex-speed-patch remove-hook
```

## 自动维护

**macOS 官方签名应用不应安装自动补丁 Hook。** 正式应用通过手动 `repair --allow-macos-production` 部署；Hook 不触发整包替换。

二进制应放在稳定路径；快速开始中使用的路径为：

```text
~/.codex/patches/speed-mode/bin/codex-speed-patch
```

安装 hook：

```bash
~/.codex/patches/speed-mode/bin/codex-speed-patch install-hook \
  --binary ~/.codex/patches/speed-mode/bin/codex-speed-patch
```

安装器会在 `~/.codex/hooks.json` 中添加以下 Hook：

- `SessionStart`：检测 Codex 更新并重新应用补丁。
- `Stop`：当前轮次完成后调度一次延迟重启。

Codex 会为 hook 计算 `currentHash`。新 hook 需要在 Codex 中审核，或将确认后的哈希写入 `hooks.state`。

### 更新与重启

`SessionStart` hook 会读取当前版本和 ASAR 哈希。若更新恢复了原始速度权限逻辑，它会创建新版本完整备份，要求目标唯一匹配，应用补丁并验证完整性，成功后写入 `restart_required`。

`Stop` hook 会在当前轮次结束后启动独立重启助手。助手请求 Codex 正常退出，最多等待 15 秒，随后重新启动应用；存在 session ID 时会打开 `codex://threads/SESSION_ID`。

正常退出失败时保留待重启状态，不执行强制终止。

## 工作原理与安全机制

<details>
<summary>模型档位、ASAR 与签名处理流程</summary>

Codex 模型目录已经可以声明速度档位：

```json
{
  "additional_speed_tiers": ["fast"],
  "service_tiers": [
    { "id": "priority", "name": "Fast" },
    { "id": "ultrafast", "name": "Ultrafast" }
  ]
}
```

桌面端仍会根据登录方式计算 `isServiceTierAllowed`。API/custom provider 即使提供合法速度档位，也可能被 Speed 专用权限或身份读取过滤，导致界面隐藏控件或请求丢失档位。

补丁器按以下流程工作：

1. 联合解析 `app.asar` 与新版独立的 `webview.asar` 文件索引；旧版单档案结构继续使用原流程。
2. 在 JavaScript 资源中核对控件、请求权限及保存档位读取规则；按 Rspack 模块识别逻辑目标和分块副本，目标缺失或存在歧义时终止。
3. 保留原始数据区（包括共享内容范围），追加变更资源并重建它们的索引。
4. 重算每个变更资源的 SHA-256 和 ASAR 分块哈希。
5. 更新 Header JSON 的偏移、大小和完整性记录，保留链接、unpacked 与未知元数据。
6. macOS 上分别更新两个档案的 Header JSON SHA-256，再同步 Framework 的完整 `ElectronAsarIntegrity` 字典摘要。
7. 根据已验证的模型能力生成目录；macOS 通过外部 JSON 保留官方 CLI 签名，其他平台沿用内置目录修补，再验证 Electron、Sparkle 和外层应用的签名及更新链身份。

</details>

<details>
<summary>目标校验、备份与重启保护</summary>

- 请求权限按一个逻辑目标校验；存在原生 Ultra 查询时按其逻辑模块校验。同一 Rspack 模块分布在多个分块时处理全部副本，并覆盖控件与保存档位读取函数。
- 旧版三处保存档位读取须对应 app-server host、early bootstrap 和 webview；新版双档案结构须同时匹配 host／webview 读取器、独立请求策略、Speed 与 Ultra 查询。provider 参数须与模型请求绑定一致。
- app-server host 的保存档位读取器可位于固定入口或 `app-server-host-<数字>-<十六进制哈希>.js` 分块；仍要求唯一 host 读取器，并核对原函数契约。
- 支持导入模块的直接成员调用与旧版 `(0, module.export)(...)` 调用，并核对策略、身份和配置请求的参数绑定。
- 保存档位读取器保留原生 `"use owl …"` 指令。新版请求读取器的 `{serviceTier, models}` 返回结构、Standard 提前返回和显式档位语义保持原样；补丁按实际导入关系定位速度策略。
- Speed 的独立登录方式辅助函数允许 API；无登录 provider 仍需明确的 `requiresAuth: false`，并在每次渲染时重算以避免缓存过期。Ultra 内联选择器沿用原生 provider 判断、用户偏好和模型能力过滤。
- 新版按请求读取器导入的策略导出追踪身份依赖，处理全部分块副本；部署、退出后二次检查及回滚均核对两个档案。
- 原生描述表被移除时，仅沿用用户已确认的 `gpt-6.1-sol`、`gpt-5.6-sol`、`gpt-6-astra` 的 Ultrafast 支持；其他模型遵循目录声明。
- 必需目标或身份依赖缺失、逻辑目标存在歧义、变量绑定不一致时终止修改。
- 仅更新匹配规则所在资源的索引，其余原始数据保持完整。
- 修改前验证文件哈希和全部分块哈希。
- 修改后重新打开 ASAR，并确认状态为 `patched`。
- 每个 Codex 版本使用独立备份目录。
- macOS 上在写入前检查签名身份和路径；正式应用通过完整验证后的补丁包替换，官方签名预检保留在隔离修补流程中。
- 对允许补丁的 macOS 应用，修改前使用 APFS clone 备份整个 `.app`。
- 未知版本不会进行猜测性修改。
- 自动重启只请求正常退出，不使用强制终止。
- 重启 attempt ID 用于防止循环重启。

</details>

<details>
<summary>ElectronAsarIntegrity 与启动完整性错误</summary>

`ElectronAsarIntegrity` 使用 **ASAR Header JSON 的 SHA-256**，不是整个 `app.asar` 文件的 SHA-256。

写入整个 ASAR 文件哈希会导致 Electron 启动完整性失败，可能出现：

```text
RBSRequestErrorDomain Code=5
NSPOSIXErrorDomain Code=163
Launchd job spawn failed
```

当前实现还会更新 Framework 中对整个 `ElectronAsarIntegrity` 字典的摘要。只更新 `Info.plist` 会导致 Electron 报 `Failed to get integrity for validatable asar archive`。

</details>

## 从源码构建

要求 Go `1.24` 或更高版本。

```bash
go vet ./...
go build -o dist/v0.1.11/codex-speed-patch ./cmd/codex-speed-patch
```

<details>
<summary>六平台交叉构建</summary>

```bash
GOOS=darwin GOARCH=arm64 go build -o dist/v0.1.11/codex-speed-patch-darwin-arm64 ./cmd/codex-speed-patch
GOOS=darwin GOARCH=amd64 go build -o dist/v0.1.11/codex-speed-patch-darwin-amd64 ./cmd/codex-speed-patch
GOOS=linux GOARCH=amd64 go build -o dist/v0.1.11/codex-speed-patch-linux-amd64 ./cmd/codex-speed-patch
GOOS=linux GOARCH=arm64 go build -o dist/v0.1.11/codex-speed-patch-linux-arm64 ./cmd/codex-speed-patch
GOOS=windows GOARCH=amd64 go build -o dist/v0.1.11/codex-speed-patch-windows-amd64.exe ./cmd/codex-speed-patch
GOOS=windows GOARCH=arm64 go build -o dist/v0.1.11/codex-speed-patch-windows-arm64.exe ./cmd/codex-speed-patch
```

</details>

发布产物的校验值见同一 Release 的 [SHA256SUMS.txt](https://github.com/L1ulee/codex-speed-patch/releases/download/v0.1.11/SHA256SUMS.txt)。[CHECKSUMS.txt](CHECKSUMS.txt) 仅记录 `v0.1.0` 的历史二进制校验值。

## 状态文件

默认状态目录为 `~/.codex/patches/speed-mode/`：

| 文件或目录 | 用途 |
| --- | --- |
| `manifest.json` | 版本、补丁规则、哈希、备份和重启状态。 |
| `deployment.json` | 最近一次整包替换的状态、错误及回滚结果。 |
| `deployments/` | 各部署任务的原 manifest、一次性助手和日志。 |
| `patch.lock` | 补丁并发锁。 |
| `restart.lock` | 重启并发锁。 |
| `backups/` | 各 Codex 版本的回滚副本。 |
| `bin/` | 稳定安装的补丁器二进制。 |

## 已知限制

- macOS v10 及后续规则在该桌面应用的启动配置中指定版本对应的模型目录，不写入用户 `config.toml`；目录随应用更新后重新生成。
- reasoning `ultra` 与速度 `ultrafast` 独立。内置 CLI 对 `gpt-6.1-sol` 的原生 Ultra 模式会发送 `xhigh`；补丁保留该执行语义。
- Codex 前端结构变化后，旧语义规则可能返回 `unknown`。
- 整包替换后的应用使用 ad-hoc 签名，依赖官方 Developer ID 的能力仍需验证。
- 自动更新程序本身可能依赖官方签名。
- 多窗口或并行任务期间重启会影响整个 Codex 应用。
- API 服务端必须实际接受所选 `service_tier`；显示按钮不代表上游一定支持该档位。

## 许可证

本项目采用 [GNU AGPL v3](LICENSE.md) 许可证。
