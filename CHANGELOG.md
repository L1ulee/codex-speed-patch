# 更新日志 / Changelog

[中文说明](README.md) · [English guide](README_EN.md)

按版本倒序记录变更与历史验证结果。 / Changes and historical validation results, newest first.

## 0.1.11

### 中文

- 规则升级为 `speed-mode-api-v14`，适配 Codex Desktop `26.1218.51550`（build `48034`）的新保存档位函数和请求读取器。
- 识别保存档位函数开头的原生 `"use owl ic1:…"` 指令，只调整原有认证守卫，保留指令内容及组织策略检查。
- 识别返回 `{serviceTier, models}` 的新版速度读取器，核对 Standard 提前返回、策略导入、scope／host 参数、模型请求及 provider 绑定，沿实际依赖定位速度策略。
- 保留原生 Standard、显式 `null`、显式档位覆盖和模型元数据返回语义；沿用已有速度权限、Ultra 过滤、签名保留及同版本备份／回滚流程。
- CLI 升版为 `0.1.11`，更新中英文使用说明、下载链接和六平台构建示例。

#### 验证记录（2026-12-27）

在 Apple Silicon macOS、Codex Desktop `26.1218.51550`（build `48034`）上完成验证：

- 新版真实资源回归先复现原生指令与对象读取器匹配失败，修复后通过；旧版兼容回归、全量本地 Go 测试及 `go vet` 通过。
- 4 个实际变更的 JavaScript 资源通过语法检查；原生前端模块运行时验证对象结果及模型元数据、Standard／显式 `null` 提前返回、显式档位覆盖、provider 传递、速度映射、组织与认证限制、权限缓存和 Ultra 过滤。
- 隔离副本正常启动并稳定运行；完整应用签名、更新签名链及官方 CLI／Service helper 身份检查通过。
- 正式应用整包替换并重开，部署状态为 `deployed`，补丁状态为 `patched`；捕获的独立运行时进程保持原启动标识。

发布准备时应用已进一步更新到 `26.1218.102019`，该版本尚未完成本轮兼容性验证。macOS Intel、Windows/Linux 仅完成交叉构建与格式检查。真实上游、自动派生子代理工具、Keychain、推送和实际官方更新安装仍待端到端验证。推理 `ultra` 与速度 `ultrafast` 独立，内置 CLI 的原生 Ultra→`xhigh` 执行语义保持原样。

<details>
<summary>English</summary>

- Upgrades the rule to `speed-mode-api-v14` for the new saved tier function and request reader in Codex Desktop `26.1218.51550` (build `48034`).
- Recognizes the native `"use owl ic1:…"` directive at the start of saved tier readers, changing only the existing authentication guard while preserving directive text and organization policy checks.
- Recognizes the newer `{serviceTier, models}` reader, checking the Standard short-circuit, policy import, scope/host arguments, model request, and provider binding before following its actual policy dependency.
- Retains native Standard, explicit `null`, explicit tier override, and model metadata semantics, together with existing Speed/Ultra access, official runtime signatures, and same-version backup/rollback behavior.
- Bumps the CLI to `0.1.11` and updates both guides, download links, and six-platform build examples.

#### Validation (2026-12-27)

Validated on Apple Silicon macOS with Codex Desktop `26.1218.51550` (build `48034`):

- Native fixtures reproduced the directive and object-reader matching failures before the fix and passed afterward. Older compatibility regressions, the full local Go test suite, and `go vet` passed.
- All 4 changed JavaScript assets passed syntax checks. Runtime checks against actual frontend modules verified object results and model metadata, Standard/explicit-null early exits, explicit tier overrides, provider forwarding, tier mapping, organization/auth restrictions, permission caching, and Ultra filtering.
- The isolated app launched and remained running. Full bundle, update signer-chain, and official CLI/Service helper identity checks passed.
- Production bundle replacement and relaunch completed with states `deployed` and `patched`. Captured independent runtime processes retained their original start identities.

The installed app had further updated to `26.1218.102019` during release preparation; that version has not been validated in this release. macOS Intel and Windows/Linux binaries were cross-compiled and checked for format only. Real upstream requests, autonomous subagent tools, Keychain, push notifications, and actual official update installation still require end-to-end verification. Reasoning `ultra` and speed `ultrafast` remain separate; the bundled CLI's native Ultra-to-`xhigh` behavior is retained.

</details>

## 0.1.10

### 中文

- 规则升级为 `speed-mode-api-v13`，适配 Codex Desktop `26.1212.41730`（build `42668`），并保留此前 `26.1209.41427` 的 host 分块适配。
- 保存速度档位的读取器可位于固定 host 入口或编号／哈希分块；仍核对唯一读取器、函数契约和 provider 参数。
- 支持直接成员调用与旧版 `(0, module.export)(...)` 调用，沿实际导入关系核对速度策略、身份读取器及配置请求的参数绑定。
- 适配拆出的 Speed 登录方式辅助函数，补齐 API 路径；无登录 provider 仍需明确的 `requiresAuth: false`。权限判断每次渲染重算，避免登录方式缓存保留过期权限。
- 适配内联 Ultra 选择器，复用原生 custom-provider 结果，保留 include 开关、用户偏好、模型能力和线程 provider 覆盖条件。
- macOS 部署按父子关系识别选定应用及其后代，使用进程启动时间区分 PID 复用，并持续追踪重挂父进程或执行新程序的助手。Orca 等独立 CLI 使用附带运行时不再阻塞正式替换；仍拒绝把无法确认归属的孤儿进程视为已退出，保持正常退出及失败回滚流程。
- CLI 升版为 `0.1.10`，更新中英文使用说明、下载链接和六平台构建示例。

#### 验证记录（2026-12-17）

在 Apple Silicon macOS、Codex Desktop `26.1212.41730`（build `42668`）上完成验证：

- 隔离副本与正式应用均正常启动；正式部署状态为 `deployed`、补丁状态为 `patched`，完整签名及更新签名链检查通过，官方 CLI／Service helper 身份保留。
- 新版真实资源回归先复现三处匹配失败，修复后通过；25 个变更 JavaScript 资源通过语法检查。
- 真实前端模块运行时验证 Fast→`priority`、Ultrafast→`ultrafast`、Standard→`null`，以及组织策略、认证限制、权限撤销／恢复缓存、Ultra 偏好、模型能力及 provider 覆盖条件。
- 正式应用的 Computer Use 操作计算器并读回 `2+3=5`；内置浏览器成功打开并读取 IANA 页面，测试页随后关闭。
- 正式替换后，Orca 独立 CLI 及其两个运行时进程保留原 PID 和启动时间；归属回归覆盖外部进程、应用后代、重挂父进程、exec、PID 复用、未知孤儿进程与异常进程快照。
- 全量本地 Go 测试与 `go vet` 通过。

macOS Intel、Windows/Linux 仅完成交叉构建与格式检查。真实上游、自动派生子代理工具、Keychain、推送和实际官方更新安装仍待端到端验证。推理 `ultra` 与速度 `ultrafast` 独立，内置 CLI 的原生 Ultra→`xhigh` 执行语义保持原样。

<details>
<summary>English</summary>

- Upgrades the rule to `speed-mode-api-v13` for Codex Desktop `26.1212.41730` (build `42668`), retaining the host chunk adaptation for `26.1209.41427`.
- Recognizes saved tier readers in the fixed host entry or numbered/hashed chunks while checking reader uniqueness, function contracts, and provider arguments.
- Supports direct member calls and older `(0, module.export)(...)` calls, following imports and checking arguments across Speed policies, identity readers, and configuration requests.
- Adapts the separate Speed auth helper for API access. Optional-auth providers still require explicit `requiresAuth: false`, recalculated on each render so auth-method memoization cannot retain revoked access.
- Adapts the inline Ultra selector using the native custom-provider result, retaining include flags, preferences, model capabilities, and thread provider overrides.
- Tracks the selected macOS app and its descendants by ancestry and process start time, including reparented children and exec transitions. Independent CLIs such as Orca may use bundled runtimes without blocking replacement. Unknown orphan ownership remains a refusal condition; graceful shutdown and failure rollback remain in place.
- Bumps the CLI to `0.1.10` and updates both guides, download links, and six-platform build examples.

#### Validation (2026-12-17)

Validated on Apple Silicon macOS with Codex Desktop `26.1212.41730` (build `42668`):

- Isolated and installed apps launched successfully. Production replacement reports `deployed` and `patched`; bundle and update signer-chain checks passed, preserving official CLI/Service helper identities.
- Native fixtures reproduced all three matching failures before the fix and passed afterward. All 25 changed JavaScript assets passed syntax checks.
- Runtime checks against actual frontend modules verified Fast→`priority`, Ultrafast→`ultrafast`, Standard→`null`, organization/auth restrictions, cached permission revocation/restoration, Ultra preferences, capabilities, and provider overrides.
- Desktop Computer Use operated Calculator and read `2+3=5`; the in-app browser opened and read an IANA page, then closed the test tab.
- The independent Orca CLI and both runtime processes retained their original PIDs and start times after replacement. Ownership regressions cover external consumers, app descendants, reparenting, exec, PID reuse, unknown orphans, and malformed snapshots.
- The full local Go test suite and `go vet` passed.

macOS Intel and Windows/Linux binaries were cross-compiled and checked for format only. Real upstream requests, autonomous subagent tools, Keychain, push notifications, and actual official update installation still require end-to-end verification. Reasoning `ultra` and speed `ultrafast` are separate; the bundled CLI's native Ultra-to-`xhigh` behavior is retained.

</details>

## 0.1.9

### 中文

- 规则升级为 `speed-mode-api-v11`，适配新版分离的 `app.asar` 与 `webview.asar`；联合识别规则、按档案归属改写资源，并保留旧版单 ASAR 流程。
- 沿新版 Speed 请求读取器导入的策略导出追踪身份读取器，处理分块副本，恢复 API/custom provider 的速度权限路径；组织禁用策略继续生效。
- 适配 Ultra 查询内的 provider 缓存判断，复用原生检测器处理线程 provider 覆盖；继续遵循 include 开关、用户偏好与模型声明的推理档位。
- 原生模型描述表移除后，保留用户已确认的 `gpt-6.1-sol`、`gpt-5.6-sol`、`gpt-6-astra` 的 Ultrafast 支持；其他模型按目录声明提供档位。
- 分别更新两个 ASAR 的 Header JSON 完整性记录，再同步 Framework 字典摘要；备份、部署前检查、退出后二次检查和失败回滚均覆盖两个档案。
- 延续 v10 的官方 CLI／Service helper 签名保留方案及外部模型目录加载方式，保留 Computer Use 和内置浏览器所需的身份链。
- CLI 升版为 `0.1.9`，更新中英文使用说明、下载链接与构建示例。

#### 验证记录（2026-12-11）

在 Apple Silicon macOS、Codex Desktop `26.1204.51411`（build `36969`）上完成验证：

- 隔离副本与正式应用均成功启动；正式整包部署状态为 `deployed`，补丁状态为 `patched`，签名和更新签名链检查通过。
- 用户确认隔离与正式窗口的 Speed／Fast／Ultrafast，以及模型支持的推理强度 Ultra 均显示且可切换。
- 正式应用的桌面 Computer Use 操作计算器并读回 `2+3=5`；内置浏览器成功打开并读取测试页面。
- 26 个变更 JavaScript 资源通过语法检查。真实前端代码运行时回归验证 Fast→`priority`、Ultrafast→`ultrafast`、Standard→`null`，以及组织策略、认证、Ultra 偏好和 provider 覆盖条件；同一检查在未修补代码上失败。
- 全量本地 Go 测试与 `go vet` 通过；回归验证双档案归属与联合校验、缺失依赖拒绝、部署输入变更检测及失败回滚。

macOS Intel、Windows/Linux 发布产物仅完成交叉构建与格式检查。真实上游、自动派生子代理工具、Keychain、推送和实际官方更新安装仍待端到端验证。推理 `ultra` 与速度 `ultrafast` 独立；内置 CLI 的原生 Ultra→`xhigh` 执行语义保持原样。

<details>
<summary>English</summary>

- Upgrades the rule to `speed-mode-api-v11` for separate `app.asar` and `webview.asar` packages. Rules are inspected jointly and assets are rewritten in their owning archives, retaining the older single-ASAR flow.
- Follows the policy export imported by the native Speed request reader to its identity reader across chunk copies, restoring API/custom-provider speed access while retaining organization restrictions.
- Adapts the Ultra query's provider cache binding and reuses native detection for thread provider overrides, preserving include flags, preferences, and model reasoning capabilities.
- Retains operator-confirmed Ultrafast support for `gpt-6.1-sol`, `gpt-5.6-sol`, and `gpt-6-astra` after removal of the native description table. Other models follow their catalog declarations.
- Updates both ASAR Header JSON integrity records before recomputing the Framework dictionary digest. Backups, deployment checks, shutdown revalidation, and failure rollback cover both archives.
- Retains v10's official CLI and Service helper signatures and external catalog loading, preserving the authentication chain used by Computer Use and the in-app browser.
- Bumps the CLI to `0.1.9` and updates both guides, download links, and build examples.

#### Validation (2026-12-11)

Validated on Apple Silicon macOS with Codex Desktop `26.1204.51411` (build `36969`):

- Isolated and installed apps launched successfully. Production replacement reports `deployed` and `patched`; signature and update signer-chain checks passed.
- The user confirmed working Speed/Fast/Ultrafast and supported Ultra reasoning controls in both isolated and installed windows.
- Desktop Computer Use operated Calculator and read `2+3=5`; the in-app browser opened and read a test page.
- All 26 changed JavaScript assets passed syntax checks. Runtime checks against actual frontend code verified Fast→`priority`, Ultrafast→`ultrafast`, Standard→`null`, organization and authentication restrictions, Ultra preferences, and provider overrides; the same check failed on unpatched code.
- The full local Go test suite and `go vet` passed. Regressions covered archive ownership and joint verification, missing dependencies, changed deployment inputs, and failure rollback.

macOS Intel and Windows/Linux release binaries were cross-compiled and checked for format only. Real upstream requests, autonomous subagent tools, Keychain, push notifications, and actual official update installation still require end-to-end verification. Reasoning `ultra` and speed `ultrafast` are separate; the bundled CLI's native Ultra-to-`xhigh` behavior is retained.

</details>

## 0.1.8

### 中文

- 规则升级为 `speed-mode-api-v10`，保留内置 CLI 和 `Codex (Service)` 辅助程序的 OpenAI 官方签名，恢复 Computer Use 所需的身份链。
- 将补齐后的目录保存到 `Contents/Resources/codex-speed-models.json`，通过原生 `model_catalog_json` 启动参数加载；macOS 不再改写或重签 CLI 二进制。
- app-server host 通过原生 `browser-subprocess-path` 选择官方 Service helper，使内置浏览器连接恢复；原生连接身份校验保持启用。
- 既有 v9 安装从 manifest 记录的同版本完整官方备份恢复 CLI 和辅助程序；备份缺失、版本不同或签名验证失败时停止迁移。
- 外部目录纳入应用资源签名和部署校验，保留原始官方备份；部署失败时恢复原应用及 manifest，重复修补返回无改动。
- Windows/Linux 沿用内置目录修补流程。用户配置、认证和 Hook 不被改写。

#### 验证记录（2026-11-24）

本版修复 macOS 补丁重签导致的 Computer Use 与内置浏览器连接失败，同时保留原生速度档位和推理强度控件。验证结果如下：

- 正式应用已完成 v9→v10 迁移、整包替换与重开，部署状态为 `deployed`；内置 CLI 和 Service helper 均保留 OpenAI 官方签名。
- 正式应用的桌面 Computer Use 成功点击计算器并读回 `2+3=5`；内置浏览器成功打开并读取测试页面。
- 最终隔离副本的 40 个相关 JavaScript 资源通过语法检查；签名、更新签名链、启动与重复修补检查通过，用户确认 Speed／Fast／Ultrafast 和支持的 Ultra 控件显示且可切换。
- 外部模型目录为 `gpt-6.1-sol`、`gpt-5.6-sol`、`gpt-6-astra` 保留 `priority`（Fast）和 `ultrafast`；本地模拟上游捕获这两个请求值。
- 全量 Go 测试和 `go vet` 通过。回归覆盖目录及启动参数、官方 CLI 保留、迁移校验、异常数据拒绝、重复修补和失败回滚。

macOS Intel、Windows/Linux 发布产物仅完成交叉构建与格式检查。真实上游、自动派生子代理工具、Keychain、推送和实际官方更新安装仍待端到端验证。

<details>
<summary>English</summary>

- Upgrades the rule to `speed-mode-api-v10`, preserving the OpenAI signatures of the CLI and `Codex (Service)` helper to restore Computer Use authentication.
- Writes the augmented catalog to `Contents/Resources/codex-speed-models.json` and loads it through the native `model_catalog_json` startup flag. macOS no longer modifies or re-signs the CLI binary.
- Selects the official Service helper through native `browser-subprocess-path` when starting the app-server host, restoring in-app browser connections while keeping peer authentication enabled.
- Restores the CLI and helper of existing v9 installations from the same-version official full backup recorded in the manifest. Missing backups, version mismatches, or signature failures stop migration.
- Includes the external catalog in the application seal and deployment checks, retaining the official original backup. Failed deployment restores the prior app and manifest; repeated repair reports no changes.
- Windows/Linux retain embedded catalog patching. User configuration, authentication, and Hooks are not rewritten.

#### Validation (2026-11-24)

This release fixes macOS Computer Use and in-app browser connection failures caused by patch re-signing, while retaining native speed tiers and reasoning controls. Validation established:

- The installed app completed v9-to-v10 migration, bundle replacement, and relaunch with deployment state `deployed`. The bundled CLI and Service helper retain their OpenAI signatures.
- Desktop Computer Use in the installed app operated Calculator and read `2+3=5`; the in-app browser opened and read a test page.
- All 40 relevant JavaScript assets in the final isolated copy passed syntax checks. Signature, update signer-chain, startup, and idempotency checks passed. The user confirmed working Speed/Fast/Ultrafast and supported Ultra controls.
- The external catalog retains `priority` (Fast) and `ultrafast` for `gpt-6.1-sol`, `gpt-5.6-sol`, and `gpt-6-astra`. A local mock upstream captured both request values.
- The full Go test suite and `go vet` passed. Regressions cover the catalog and startup flags, CLI preservation, migration checks, rejected inconsistent data, idempotency, and failure rollback.

macOS Intel and Windows/Linux release binaries were cross-compiled and checked for format only. Real upstream requests, autonomous subagent tools, Keychain, push notifications, and actual official update installation still require end-to-end verification.

</details>

## 0.1.7

### 中文

- 规则升级为 `speed-mode-api-v9`，兼容保存档位函数新增的第 5 个 provider 参数，同时核对第 4 个认证回调和模型请求的 provider 绑定。
- 覆盖 app-server host、early bootstrap 和 webview 三处保存档位读取；保留旧版一至两处读取的兼容性，拒绝额外或不符合三处布局的目标。
- 同时识别 Rspack 方法形式和 `id:(function(...){...})` 函数包装，正确处理混合布局中的模块归属及副本。
- 适配 Ultra 查询的双参数 provider 判断，保留原生计算，并验证覆盖值与 `model/list` 请求一致；继续遵循默认 provider 开关、用户偏好及模型能力。
- 增加对应运行时和异常结构回归，更新中英文说明及六平台构建与下载链接。

<details>
<summary>English</summary>

- Upgrades the rule to `speed-mode-api-v9` for the fifth provider parameter in saved tier readers, checking both the fourth authentication callback and the model request's provider binding.
- Covers saved tier readers in the app-server host, early bootstrap, and webview. Existing one- and two-reader layouts remain supported; extra targets and inconsistent three-reader layouts are rejected.
- Recognizes both Rspack methods and `id:(function(...){...})` wrappers, resolving modules and their copies in mixed layouts.
- Supports two-argument provider detection in the Ultra query, retaining the native calculation and checking that its override matches `model/list`. Default-provider gating, preferences, and model capabilities retain their behavior.
- Adds runtime and rejection regressions and updates both READMEs, download links, and six-platform build examples.

</details>

## 0.1.6

### 中文

- 规则升级为 `speed-mode-api-v8`，适配 Rspack 模块作用域、分块中的模块副本、双引号字符串和匿名内联函数；同名辅助函数按所属模块识别。
- 沿 Speed 策略实际引用的身份模块补齐 API／无登录 provider 路径，并处理各分块副本；依赖缺失、变量绑定不一致或目标不明确时终止。
- 适配 Ultra 查询的默认参数、查询内计算的 custom provider 和导入成员形式的开关；继续遵循显式关闭、用户偏好和模型能力。
- 识别新版结构化模型描述中的 Ultrafast 能力，并沿用内置 CLI 目录同步及完整签名验证。
- 增加 Rspack 运行时回归，覆盖 Speed 权限、保存档位读取、身份与策略限制、Ultra 过滤、缺失依赖和重复修补。

<details>
<summary>English</summary>

- Upgrades the rule to `speed-mode-api-v8` for Rspack module scopes, copies across chunks, double-quoted strings, and anonymous inline functions. Helper names are resolved within their owning modules.
- Follows the identity module actually imported by the Speed policy to restore API/optional-auth provider access across chunk copies. Missing dependencies, mismatched bindings, and ambiguous targets stop the patch.
- Supports default Ultra query parameters, custom-provider detection computed inside the query, and imported feature members while retaining explicit opt-outs, preferences, and model capabilities.
- Recognizes Ultrafast capabilities in newer structured model descriptions, retaining embedded CLI catalog reconciliation and full signature checks.
- Adds Rspack runtime regressions for Speed permissions, saved tier readers, identity and policy restrictions, Ultra filtering, missing dependencies, and idempotency.

</details>

## 0.1.5

### 中文

- CLI 升版为 `0.1.5`，沿用 `speed-mode-api-v6` 补丁规则。
- 补充 `26.1027.51404` 的正式部署与独立浏览器资料对照结果，记录当时尚未解决的 Speed 显示问题。
- 更新中英文说明、下载链接和六平台构建示例。

<details>
<summary>English</summary>

- Bumps the CLI to `0.1.5`, retaining patch rule `speed-mode-api-v6`.
- Adds production deployment and independent-browser-data comparisons for `26.1027.51404`, recording the Speed visibility issue that was unresolved at that time.
- Updates both READMEs, download links, and six-platform build examples.

</details>

## 0.1.4

### 中文

- 修复 `requires_openai_auth = false` 且没有 OpenAI 登录身份时 Speed 控件被隐藏和请求档位丢失的问题。仅将明确返回 `account: null`、`requiresOpenaiAuth: false` 的 provider 纳入 Speed 处理；保留全局登录状态、未知身份和明确关闭 Fast／Ultrafast 的策略。
- 修复 API 登录和无登录 custom provider 下 reasoning Ultra 被原生模型查询过滤的问题。无登录路径要求查询明确标记 `isCustomModelProvider: true` 且登录身份为空；ChatGPT 登录继续沿用原有开关。
- 保留 Ultra 显式关闭、用户偏好和模型声明的能力；不为未声明支持的模型添加推理档位。
- 将 v4／v5 的 API-only 判断识别为需要升级，校验目标变量绑定并拒绝不明确的查询结构，重复修补保持幂等。
- 修复部分补丁升级时原始 CLI 哈希被覆盖的问题，保留原始 CLI 备份的校验依据。

在设置的 `Model features → Available reasoning efforts` 中按需启用 Max／Ultra；Max 不会被强制勾选，各模型显示的档位仍以自身能力为准。`Light` 是 `low` 的原生显示文案。

0.1.4 在 `26.1021.31345` 的隔离验证覆盖 `low`、`medium`、`high`、`xhigh`、`max`、`ultra` 六档、显式关闭和偏好过滤、模型能力限制、其他登录方式的原生开关、Speed 控件与请求权限、保存档位读取、旧补丁升级和重复修补。应用稳定运行 12 秒，主进程正常退出，并通过 `codesign --verify --deep --strict`、嵌套 CLI 与 Sparkle 更新签名链检查。

<details>
<summary>English</summary>

- Restores Speed controls and request-tier access when `requires_openai_auth = false` and no OpenAI account is signed in. Only an explicit `account: null` with `requiresOpenaiAuth: false` enables this Speed path; global login state, unknown identities, and explicit Fast/Ultrafast policy denials retain their behavior.
- Restores reasoning Ultra in the native model query for API-key authentication and custom providers without an OpenAI identity. The latter requires an explicit `isCustomModelProvider: true` and a null identity. ChatGPT authentication keeps its existing gate.
- Retains explicit Ultra opt-outs, preferences, and model capabilities. Models without declared support do not gain additional reasoning levels.
- Detects the API-only v4/v5 gate as requiring an upgrade, validates parameter bindings, rejects ambiguous query layouts, and remains idempotent.
- Preserves the original CLI hash during partial-patch upgrades so the original backup keeps its verification metadata.

Enable Max/Ultra as needed in `Model features → Available reasoning efforts`. Max is not forced on; each model retains its declared capabilities. `Light` is the native display label for `low`.

Validation of 0.1.4 on an isolated `26.1021.31345` copy covered all six levels (`low`, `medium`, `high`, `xhigh`, `max`, `ultra`), explicit opt-outs and preference filtering, model capabilities, native gates for other authentication methods, Speed controls and request permissions, saved-tier readers, upgrades, and idempotency. The app remained stable for 12 seconds, its main process exited normally, and `codesign --verify --deep --strict`, nested CLI, and Sparkle signer-chain checks passed.

</details>

## 0.1.3

### 中文

- 补丁规则升级为 `speed-mode-api-v3`，同时修复原生档位选项与选中值解析，兼容菜单和解析器分布在独立模块中的 `26.1013.40934` 布局。
- 优先读取原生模型变体和 provider 档位声明；对用户确认支持 Ultrafast 的 `gpt-6.1-sol`、`gpt-5.6-sol`、`gpt-6-astra`，在应用内存在对应模型描述时补齐能力。其他模型保留自己的档位，不按模型家族猜测 Ultrafast。
- 同步补齐内置 CLI 模型目录，避免只显示控件却在请求中丢弃 `ultrafast`。目录等长替换，保留可执行文件偏移、未知元数据与目录外字节。
- 修复升级旧补丁时未计入目录保留空白容量而报“空间不足”的问题，重复修补保持幂等。
- 兼容嵌套的 `codex-cli/CodexCLI.app`，仅在 CLI 实际修改后重签其应用包；状态与部署流程核对 CLI 哈希，回滚保留原始 ASAR 和 CLI 备份。

此版曾验证三个模型的原生 Speed 子菜单、Ultrafast 选中值和命令交互；本地模拟上游捕获首轮、推理续跑和桌面派生线程的 `ultrafast`／`priority` 档位，并完成正式应用整包替换与启动检查。

<details>
<summary>English</summary>

- Rule `speed-mode-api-v3` repairs both native tier options and selected-tier resolution, including the separate menu/resolver modules in `26.1013.40934`.
- Uses native model variants and provider tier declarations first. The operator-confirmed `gpt-6.1-sol`, `gpt-5.6-sol`, and `gpt-6-astra` gain Ultrafast when their structured descriptions exist in the app. Other models keep their declared tiers; model-family names do not imply Ultrafast support.
- Updates the embedded CLI model catalog as well as the UI, preventing the CLI from dropping `ultrafast` from requests. Equal-length replacement preserves executable offsets, unknown metadata, and bytes outside the catalog.
- Reuses whitespace reserved by earlier patches when extending the catalog, fixing false insufficient-space errors and preserving idempotency.
- Detects the nested `codex-cli/CodexCLI.app` and re-signs it only when the CLI changes. Status and deployment checks validate CLI hashes; rollback retains original ASAR and CLI backups.

This release previously passed native Speed submenu, selected-Ultrafast, and command checks for all three models. A local mock upstream captured `ultrafast`/`priority` on first turns, reasoning continuations, and desktop-derived threads; production bundle replacement and startup checks also completed.

</details>

## 0.1.2

### 中文

- 规则 `speed-mode-api-v2` 修复保存档位、队列及续跑/派生线程读取路径；Fast 保留模型目录的真实 ID（例如 `priority`）。
- 兼容独立 Fast/Ultrafast 权限，保留明确关闭档位的策略检查。
- 修复 Sparkle 更新辅助程序与宿主签名身份不一致的链路，保留更新公钥及包验证。实际官方更新安装仍需端到端验证。
- `repair --allow-macos-production` 支持完整备份、一次性整包替换、启动验证及失败回滚；Hook 不触发整包部署。旧版本备份不会覆盖已更新的应用。

<details>
<summary>English</summary>

- Rule `speed-mode-api-v2` covers saved tier readers, queued execution, and continuation/derived-thread paths. Fast retains the model catalog's actual tier ID, such as `priority`.
- Supports independent Fast/Ultrafast permissions and preserves explicit policy denials.
- Repairs signer identity mismatches between Sparkle helpers and the host while retaining update public keys and package validation. Actual official update installation still requires end-to-end verification.
- `repair --allow-macos-production` provides a full backup, one-shot bundle replacement, startup checks, and rollback on failure. Hooks do not trigger bundle deployment, and stale backups cannot overwrite an updated app.

</details>
