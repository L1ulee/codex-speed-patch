# Codex API Speed Mode Patch

[中文](README.md) · [Download v0.1.11](https://github.com/L1ulee/codex-speed-patch/releases/tag/v0.1.11) · [Changelog](CHANGELOG.md) · [License](LICENSE.md)

This is a version-aware Codex Desktop patcher that exposes the native Speed selector when Codex uses an API/custom model provider.

The patcher reuses Codex's existing model catalog, `service_tiers`, `service_tier` configuration writes, and request forwarding. It covers the API-authenticated Speed control, saved tier readers, and continuation/derived-thread permission paths.

## Contents

[Quick start](#quick-start) · [Compatibility](#compatibility) · [Usage and rollback](#usage-and-rollback) · [Automatic maintenance](#automatic-maintenance) · [How it works and safety](#how-it-works-and-safety) · [Build from source](#building-from-source) · [State files](#state-files) · [Known limitations](#known-limitations)

## Quick Start

> **macOS:** The patched app uses a local ad-hoc signature, which may affect automatic updates, Keychain, push notifications, and other capabilities that depend on official signing. Production deployment exits and relaunches the entire app, so finish active tasks first. A full official backup can restore the original app.

### 1. Download

Select your platform and architecture from the [v0.1.11 Release](https://github.com/L1ulee/codex-speed-patch/releases/tag/v0.1.11):

| Platform | Architecture | Download |
| --- | --- | --- |
| macOS | Apple Silicon · ARM64 | [codex-speed-patch-darwin-arm64](https://github.com/L1ulee/codex-speed-patch/releases/download/v0.1.11/codex-speed-patch-darwin-arm64) |
| macOS | Intel · AMD64 | [codex-speed-patch-darwin-amd64](https://github.com/L1ulee/codex-speed-patch/releases/download/v0.1.11/codex-speed-patch-darwin-amd64) |
| Windows | AMD64 | [codex-speed-patch-windows-amd64.exe](https://github.com/L1ulee/codex-speed-patch/releases/download/v0.1.11/codex-speed-patch-windows-amd64.exe) |
| Windows | ARM64 | [codex-speed-patch-windows-arm64.exe](https://github.com/L1ulee/codex-speed-patch/releases/download/v0.1.11/codex-speed-patch-windows-arm64.exe) |
| Linux | AMD64 | [codex-speed-patch-linux-amd64](https://github.com/L1ulee/codex-speed-patch/releases/download/v0.1.11/codex-speed-patch-linux-amd64) |
| Linux | ARM64 | [codex-speed-patch-linux-arm64](https://github.com/L1ulee/codex-speed-patch/releases/download/v0.1.11/codex-speed-patch-linux-arm64) |

Checksum manifest: [SHA256SUMS.txt](https://github.com/L1ulee/codex-speed-patch/releases/download/v0.1.11/SHA256SUMS.txt). Verify downloads against the manifest from the same Release.

### 2. Install and Inspect the State

For macOS Apple Silicon, run these commands in the download directory. Intel users should substitute `codex-speed-patch-darwin-amd64`:

```bash
mkdir -p "$HOME/.codex/patches/speed-mode/bin"
chmod +x ./codex-speed-patch-darwin-arm64
cp ./codex-speed-patch-darwin-arm64 "$HOME/.codex/patches/speed-mode/bin/codex-speed-patch"
export PATH="$HOME/.codex/patches/speed-mode/bin:$PATH"

codex-speed-patch version
codex-speed-patch status --app "/Applications/ChatGPT.app"
```

`export PATH` applies to the current terminal only. Later, use the full binary path or add the directory to your shell's `PATH`. On Windows/Linux, rename the download to `codex-speed-patch` (`codex-speed-patch.exe` on Windows) and put it on `PATH`. On Linux, also grant executable permission with `chmod +x`.

Examples use `/Applications/ChatGPT.app`. If your installation is named `Codex.app`, adjust `--app` to match its actual path.

### 3. Apply the Patch

**Installed macOS app:**

```bash
codex-speed-patch repair --allow-macos-production --app "/Applications/ChatGPT.app"
```

`status: scheduled` means bundle replacement has been scheduled. Run `status` again after relaunch; `deployment.status: deployed` confirms deployment and startup checks. On failure, inspect `deployment.error` and `rolled_back`.

**Writable Windows/Linux installation:**

```bash
codex-speed-patch repair
```

Use `--app` to specify the installation path if detection fails. See [Platform notes](#platform-notes) for permissions and package restrictions.

### 4. Read the Result

Application states in `status` output:

| State | Meaning |
| --- | --- |
| `original` | The patch is not active. |
| `patched` | The patch is active. |
| `partial` | UI, request paths, the model catalog, or runtime signatures still need repair. |
| `unknown` | The installed version does not match a safe patch rule. |
| `restored` | The manifest records a completed rollback. |

## Compatibility

| Item | Current value |
| --- | --- |
| Patcher version | `0.1.11` |
| Patch rule | `speed-mode-api-v14` |
| Latest validated Codex Desktop | `26.1218.51550` (build `48034`) |
| macOS test date | `2026-12-27` |

<details>
<summary>Previously tested Codex Desktop versions</summary>

`26.1212.41730`, `26.1209.41427`, `26.1204.51411`, `26.1111.71704`, `26.1111.21308`, `26.1106.51428`, `26.1103.60933`, `26.1027.51404`, `26.1021.31345`, `26.1013.40934`, `26.1007.30912`.

</details>

`26.1218.102019` has not been validated in this release. The table above lists the validated build.

macOS Intel and Windows/Linux release binaries were cross-compiled and checked for format only. Real upstream requests, autonomous subagent tools, Keychain, push notifications, and actual official update installation still require end-to-end verification. See [CHANGELOG.md](CHANGELOG.md) for historical changes and validation records.

### Platform Notes

| Platform | Installation and permissions |
| --- | --- |
| macOS | Apple Silicon / Intel builds. Use `--allow-macos-production` for an installed app and `--allow-macos-test` for a temporary copy; both flags enable isolated bundle replacement testing. A full APFS backup can restore the original signed app. |
| Windows | AMD64 / ARM64 builds. The installation directory must be writable; system locations such as `Program Files` may require elevation. Installer updates may overwrite the patch; the `SessionStart` hook detects this state. |
| Linux | AMD64 / ARM64 builds. Writable `.deb`, `.rpm`, and extracted installations are supported. Mounted read-only AppImages and immutable Snap / Flatpak packages are not modified in place. |

## Usage and Rollback

### Reasoning Levels

Enable Max/Ultra as needed in `Model features → Available reasoning efforts`. Max is not forced on; each model retains its declared capabilities. `Light` is the native display label for `low`.

### Command Reference

| Action | Command |
| --- | --- |
| Inspect state | `codex-speed-patch status` |
| Detect and repair | `codex-speed-patch repair` |
| Deploy an installed macOS app | `codex-speed-patch repair --allow-macos-production` |
| Restore a backup | `codex-speed-patch restore --app "/Applications/ChatGPT.app"` |
| Install hooks | `codex-speed-patch install-hook --binary /absolute/path/to/codex-speed-patch` |
| Remove hooks | `codex-speed-patch remove-hook` |
| Diagnose restart | `codex-speed-patch restart-diagnose` |
| Mark a pending restart | `codex-speed-patch mark-restart --session-id SESSION_ID` |
| Schedule restart | `codex-speed-patch schedule-restart --session-id SESSION_ID --delay 20s` |
| Clear restart state | `codex-speed-patch clear-restart` |
| Print the version | `codex-speed-patch version` |

### Test an Isolated macOS Copy

```bash
# Copy an unpatched, officially signed app
cp -cR "/Applications/ChatGPT.app" "/private/tmp/Codex-Speed-Test.app"

codex-speed-patch repair \
  --allow-macos-test \
  --app "/private/tmp/Codex-Speed-Test.app" \
  --restart=never
```

Test mode only allows copies in temporary directories. Even when a copy retains the official signature, it is fully backed up before ad-hoc re-signing.

To test complete bundle replacement, pass both scope flags and a separate state directory:

```bash
codex-speed-patch repair --allow-macos-production --allow-macos-test \
  --app "/private/tmp/Codex-Speed-Test.app" --codex-home "/private/tmp/Codex-Speed-Test-State"
```

This replaces only the selected test bundle and launches it with a separate browser profile and empty authentication configuration.

### macOS Deployment and Signing

The patched bundle uses a local ad-hoc signature, while the full official backup retains the OpenAI Developer ID. Production deployment repairs a temporary copy using the existing patching and signing logic, verifies it, and activates the complete bundle at the installed path.

An independent one-shot job requests graceful shutdown and tracks the selected app and its descendants before replacement and relaunch. Independent CLIs such as Orca may use bundled runtimes without being treated as app helpers; established app children remain tracked after reparenting. If an official update changes the app after preparation, deployment is cancelled and the updated app is retained.

Bundle replacement always requires exit and relaunch; `--restart` controls the existing in-place repair flow only. An already complete patch with valid signer identities returns `changed: false` without another replacement or restart. Backups and logs live under the selected `--codex-home`; user configuration and authentication are not copied or rewritten.

An ad-hoc signature cannot retain the OpenAI Developer ID or original TeamIdentifier. Potentially affected capabilities include:

- Sparkle automatic updates.
- Keychain access groups.
- Push notifications.
- Application Groups.
- System services that depend on the official signing identity.

A full official application backup restores the original signing identity.

### Rollback

```bash
codex-speed-patch restore --app "/Applications/ChatGPT.app"
```

`restore` requires a backup recorded in the manifest. Full backups from earlier versions are commonly stored under:

```text
~/.codex/patches/speed-mode/backups/<APP_VERSION>-<ASAR_HASH>/ChatGPT.app
```

When the manifest records a full macOS backup matching the installed version, rollback clones it, stages the patched app, activates the official copy, verifies its signature, and removes the staged patched app.

To remove the automatic maintenance hooks as well:

```bash
codex-speed-patch remove-hook
```

## Automatic Maintenance

**Do not install the automatic patch hook for officially signed macOS apps.** Deploy installed apps manually with `repair --allow-macos-production`; hooks do not trigger bundle replacement.

Keep the binary at a stable path; Quick Start uses:

```text
~/.codex/patches/speed-mode/bin/codex-speed-patch
```

Install the hooks:

```bash
~/.codex/patches/speed-mode/bin/codex-speed-patch install-hook \
  --binary ~/.codex/patches/speed-mode/bin/codex-speed-patch
```

The installer adds these entries to `~/.codex/hooks.json`:

- `SessionStart`: detects Codex updates and reapplies the patch.
- `Stop`: schedules one deferred restart after the active turn completes.

Codex calculates a `currentHash` for each hook. A new hook must be reviewed in Codex, or its confirmed hash must be written to `hooks.state`.

### Update and Restart

The `SessionStart` hook reads the current version and ASAR hash. If an update restores the original speed gate, it creates a new full-version backup, requires one unique target, applies the patch, verifies integrity, and then sets `restart_required`.

The `Stop` hook starts a detached restart helper after the current turn finishes. The helper requests graceful Codex shutdown, waits for up to 15 seconds, relaunches the app, and opens `codex://threads/SESSION_ID` when a session ID is available.

If graceful shutdown fails, the pending restart state is preserved. Codex is not force-terminated.

## How It Works and Safety

<details>
<summary>Model tiers, ASAR, and signing flow</summary>

The Codex model catalog can already advertise speed tiers:

```json
{
  "additional_speed_tiers": ["fast"],
  "service_tiers": [
    { "id": "priority", "name": "Fast" },
    { "id": "ultrafast", "name": "Ultrafast" }
  ]
}
```

Codex Desktop still computes `isServiceTierAllowed` from the authentication mode. Speed-specific permissions or identity readers can filter an API/custom provider even when its model advertises valid tiers, hiding the control or dropping the request tier.

The patcher performs these steps:

1. Inspect `app.asar` and the newer separate `webview.asar` as one rule set; older single-archive packages retain their existing flow.
2. Match the UI, request-permission, and saved tier reader rules, resolving logical Rspack modules and their chunk copies; stop if required targets are missing or ambiguous.
3. Preserve the original payload, including shared content ranges, append changed assets, and rebuild their index nodes.
4. Recalculate every changed asset's SHA-256 and ASAR block hashes.
5. Update Header JSON offsets, sizes, and integrity while retaining links, unpacked entries, and unknown metadata.
6. On macOS, update each archive's Header JSON SHA-256 before recomputing the Framework digest of the complete `ElectronAsarIntegrity` dictionary.
7. Build the catalog from verified model capabilities. macOS uses external JSON to preserve the official CLI signature; other platforms retain embedded catalog patching. Verify signatures and update signer identities across Electron, Sparkle, and the outer app.

</details>

<details>
<summary>Target validation, backups, and restart protection</summary>

- Request permissions resolve to one logical target; a native Ultra query, when present, is validated by its logical module. All copies of the same Rspack module across chunks are handled, along with UI and saved tier reader functions.
- Older packages require the host, bootstrap, and webview saved readers. Split packages require both host and webview saved readers, extracted request policy, Speed UI, and Ultra query together. Provider parameters must match the native model request.
- The saved-tier reader may live in the fixed host entry or an `app-server-host-<number>-<hex hash>.js` chunk. Exactly one host reader and its original function contract are still required.
- Supports direct member calls and older `(0, module.export)(...)` calls, checking argument bindings across policy, identity, and configuration requests.
- Preserves native `"use owl …"` directives in saved tier readers. The newer request reader retains its `{serviceTier, models}` result, Standard short-circuit and explicit tier semantics; the patch follows its actual policy import.
- The separate Speed auth helper allows API access. Optional-auth providers still require explicit `requiresAuth: false`, recomputed on every render to avoid stale caching. The inline Ultra selector retains native provider detection, preferences, and model capability filtering.
- Follow the request reader's imported policy export to its identity reader and process every chunk copy. Deployment, shutdown revalidation, and rollback check both archives.
- When the native description table is absent, retain operator-confirmed Ultrafast support only for `gpt-6.1-sol`, `gpt-5.6-sol`, and `gpt-6-astra`; other models follow their catalog declarations.
- Missing required targets or identity dependencies, ambiguous logical targets, and mismatched variable bindings stop the patch.
- Only changed asset index nodes are redirected; the original payload remains intact.
- The original file hash and every block hash are verified before modification.
- The patched ASAR is reopened and must report the `patched` state.
- Each Codex version uses a separate backup directory.
- On macOS, signing identity and path are checked before writing; installed apps are replaced with verified patched bundles, retaining signing preflight in the isolated repair flow.
- A full APFS-cloned `.app` backup is created before modifying an eligible macOS app.
- Unknown Codex versions are not modified speculatively.
- Automatic restart requests graceful shutdown only; force termination is disabled.
- Restart attempt IDs prevent restart loops.

</details>

<details>
<summary>ElectronAsarIntegrity and startup integrity errors</summary>

`ElectronAsarIntegrity` contains the **SHA-256 of the ASAR Header JSON**, not the SHA-256 of the complete `app.asar` file.

Writing the complete ASAR file hash causes Electron startup integrity failure. Typical errors include:

```text
RBSRequestErrorDomain Code=5
NSPOSIXErrorDomain Code=163
Launchd job spawn failed
```

The current implementation also updates the Framework digest of the complete `ElectronAsarIntegrity` dictionary. Updating only `Info.plist` causes Electron to report `Failed to get integrity for validatable asar archive`.

</details>

## Building from Source

Go `1.24` or newer is required.

```bash
go vet ./...
go build -o dist/v0.1.11/codex-speed-patch ./cmd/codex-speed-patch
```

<details>
<summary>Cross-compile for all six platforms</summary>

```bash
GOOS=darwin GOARCH=arm64 go build -o dist/v0.1.11/codex-speed-patch-darwin-arm64 ./cmd/codex-speed-patch
GOOS=darwin GOARCH=amd64 go build -o dist/v0.1.11/codex-speed-patch-darwin-amd64 ./cmd/codex-speed-patch
GOOS=linux GOARCH=amd64 go build -o dist/v0.1.11/codex-speed-patch-linux-amd64 ./cmd/codex-speed-patch
GOOS=linux GOARCH=arm64 go build -o dist/v0.1.11/codex-speed-patch-linux-arm64 ./cmd/codex-speed-patch
GOOS=windows GOARCH=amd64 go build -o dist/v0.1.11/codex-speed-patch-windows-amd64.exe ./cmd/codex-speed-patch
GOOS=windows GOARCH=arm64 go build -o dist/v0.1.11/codex-speed-patch-windows-arm64.exe ./cmd/codex-speed-patch
```

</details>

Release checksums are in [SHA256SUMS.txt](https://github.com/L1ulee/codex-speed-patch/releases/download/v0.1.11/SHA256SUMS.txt) from the same Release. [CHECKSUMS.txt](CHECKSUMS.txt) records only historical `v0.1.0` binary checksums.

## State Files

The default state directory is `~/.codex/patches/speed-mode/`:

| File or directory | Purpose |
| --- | --- |
| `manifest.json` | version, patch rule, hashes, backup, and restart state. |
| `deployment.json` | the most recent bundle replacement status, error, and rollback result. |
| `deployments/` | previous manifests, one-shot workers, and logs for each attempt. |
| `patch.lock` | patch concurrency lock. |
| `restart.lock` | restart concurrency lock. |
| `backups/` | rollback copies for each Codex version. |
| `bin/` | stable patcher binary. |

## Known Limitations

- On macOS, v10 and later rules select a version-specific model catalog in this desktop application's startup configuration without writing user `config.toml`; it is regenerated after an app update.
- Reasoning `ultra` is independent of speed `ultrafast`. The bundled CLI sends `xhigh` for the native Ultra mode on `gpt-6.1-sol`; the patch retains that execution behavior.
- A Codex frontend change can cause the existing semantic rule to return `unknown`.
- Replaced bundles use ad-hoc signatures; capabilities depending on the official Developer ID still require verification.
- The automatic updater itself may depend on the official signing identity.
- Restarting during multiple windows or parallel tasks affects the entire Codex application.
- The upstream API must accept the selected `service_tier`; displaying the control does not guarantee server-side tier support.

## License

This project is licensed under the [GNU AGPL v3](LICENSE.md).
