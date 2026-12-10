package patch

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"codex-speed-patch/internal/asar"
	"codex-speed-patch/internal/platform"
	"codex-speed-patch/internal/state"
)

const RuleVersion = "speed-mode-api-v11"
const CreatedDate = "2026-09-06"

type Service struct {
	CodexHome            string
	AppPath              string
	AllowMacOSTest       bool
	AllowMacOSProduction bool
	OriginalAppPath      string
}

type Result struct {
	Changed  bool             `json:"changed"`
	Status   asar.ProbeStatus `json:"status"`
	Manifest *state.Manifest  `json:"manifest,omitempty"`
}

func (s Service) Status() (*Result, error) {
	inst, err := platform.Detect(s.AppPath)
	if err != nil {
		return nil, err
	}
	archive, err := asar.OpenBundle(inst.AsarPath, inst.WebviewAsarPath)
	if err != nil {
		return nil, err
	}
	probe, err := archive.Probe()
	if err != nil {
		return nil, err
	}
	manifest, _ := state.Load(state.ManifestPath(s.CodexHome))
	status := probe.Status
	if status == asar.StatusPatched {
		plan, err := platform.ModelCatalogPatch(inst, probe.UltrafastModels)
		if err != nil {
			return nil, err
		}
		if plan != nil {
			status = asar.StatusPartial
		}
		if inst.PackageKind == "macos-app" && (!probe.CatalogLoader || !probe.SignedWorker || platform.VerifyOfficialCLI(inst) != nil || platform.VerifyOfficialWorker(inst) != nil) {
			status = asar.StatusPartial
		}
		if err := verifyRecordedCLI(inst, manifest); err != nil {
			return nil, err
		}
		if status == asar.StatusPatched {
			if err := verifyRecordedCatalog(inst, manifest); err != nil {
				return nil, err
			}
		}
	}
	return &Result{Status: status, Manifest: manifest}, nil
}

func (s Service) Repair(sessionID string, markRestart bool) (*Result, error) {
	release, err := state.AcquireLock(state.LockPath(s.CodexHome))
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return &Result{Changed: false, Status: asar.StatusUnknown}, nil
		}
		return nil, fmt.Errorf("acquire patch lock: %w", err)
	}
	defer release()

	inst, err := platform.Detect(s.AppPath)
	if err != nil {
		return nil, err
	}
	if runtime.GOOS == "darwin" {
		appPath := filepath.Clean(inst.AppPath)
		isApplicationsPath := strings.HasPrefix(appPath, "/Applications/") || strings.HasPrefix(appPath, filepath.Join(os.Getenv("HOME"), "Applications")+string(os.PathSeparator))
		if isApplicationsPath && !s.AllowMacOSProduction {
			return nil, errors.New("macOS Applications paths require --allow-macos-production")
		}
		if !isApplicationsPath && !s.AllowMacOSTest {
			return nil, errors.New("isolated macOS copies require --allow-macos-test")
		}
	}
	archive, err := asar.OpenBundle(inst.AsarPath, inst.WebviewAsarPath)
	if err != nil {
		return nil, err
	}
	probe, err := archive.Probe()
	if err != nil {
		return nil, err
	}
	var catalogPlan *platform.CatalogPatch
	status := probe.Status
	if status != asar.StatusUnknown {
		catalogPlan, err = platform.ModelCatalogPatch(inst, probe.UltrafastModels)
		if err != nil {
			return nil, err
		}
		if status == asar.StatusPatched && catalogPlan != nil {
			status = asar.StatusPartial
		}
		if inst.PackageKind == "macos-app" && status == asar.StatusPatched && (!probe.CatalogLoader || !probe.SignedWorker || platform.VerifyOfficialCLI(inst) != nil || platform.VerifyOfficialWorker(inst) != nil) {
			status = asar.StatusPartial
		}
	}
	now := time.Now().UTC()
	manifestPath := state.ManifestPath(s.CodexHome)
	manifest, _ := state.Load(manifestPath)
	if manifest == nil {
		manifest = &state.Manifest{SchemaVersion: state.SchemaVersion, PatchRuleVersion: RuleVersion, CreatedDate: CreatedDate}
	}
	sameInstallation := manifest.AppPath == inst.AppPath && manifest.AppVersion == inst.Version
	originalBackup := manifest.BackupDir
	previousOriginalHash := manifest.OriginalAsarSHA256
	previousWebviewHash := manifest.OriginalWebviewSHA256
	previousOriginalCLIHash := manifest.OriginalCLISHA256
	manifest.AppPath = inst.AppPath
	manifest.AppVersion = inst.Version
	manifest.CLIPath = inst.CLIPath
	manifest.CLIVersion = platform.CLIVersion(inst.CLIPath)
	manifest.Platform = inst.Platform
	manifest.PackageKind = inst.PackageKind
	manifest.LastCheckedAt = now
	if sessionID != "" {
		manifest.ResumeSessionID = sessionID
	}
	var originalCLI *platform.Installation
	if inst.PackageKind == "macos-app" && (platform.VerifyOfficialCLI(inst) != nil || platform.VerifyOfficialWorker(inst) != nil) {
		source := s.OriginalAppPath
		if source == "" && sameInstallation && originalBackup != "" {
			source = filepath.Join(originalBackup, "ChatGPT.app")
		}
		if source == "" {
			return nil, errors.New("same-version official backup is required to restore the CLI signing identity")
		}
		originalCLI, err = platform.Detect(source)
		if err != nil {
			return nil, err
		}
		if originalCLI.Version != inst.Version {
			return nil, errors.New("official CLI backup version differs from the application")
		}
		if err := platform.Verify(originalCLI); err != nil {
			return nil, fmt.Errorf("verify official CLI backup: %w", err)
		}
		if err := platform.VerifyOfficialCLI(originalCLI); err != nil {
			return nil, err
		}
		if err := platform.VerifyOfficialWorker(originalCLI); err != nil {
			return nil, err
		}
	}

	switch status {
	case asar.StatusPatched:
		if sameInstallation {
			if err := verifyRecordedCLI(inst, manifest); err != nil {
				return nil, err
			}
		}
		if err := platform.Verify(inst); err != nil {
			return nil, err
		}
		if err := platform.VerifyUpdateSigning(inst); err != nil {
			return nil, fmt.Errorf("patch source is complete but update signing chain needs repair: %w", err)
		}
		hash, hashErr := asar.FileSHA256(inst.AsarPath)
		if hashErr != nil {
			return nil, hashErr
		}
		manifest.Status = string(asar.StatusPatched)
		manifest.PatchedAsarSHA256 = hash
		manifest.PatchedWebviewSHA256, err = optionalArchiveHash(inst.WebviewAsarPath)
		if err != nil {
			return nil, err
		}
		if inst.CLIPath != "" {
			manifest.PatchedCLISHA256, err = asar.FileSHA256(inst.CLIPath)
			if err != nil {
				return nil, err
			}
		}
		manifest.PatchRuleVersion = RuleVersion
		if inst.PackageKind == "macos-app" {
			manifest.CatalogSHA256, err = asar.FileSHA256(platform.ModelCatalogPath(inst))
			if err != nil {
				return nil, err
			}
		}
		manifest.LastError = ""
		if err := state.Save(manifestPath, manifest); err != nil {
			return nil, err
		}
		return &Result{Changed: false, Status: probe.Status, Manifest: manifest}, nil
	case asar.StatusUnknown:
		manifest.Status = string(asar.StatusUnknown)
		manifest.LastError = "complete supported speed-mode rules were not found"
		_ = state.Save(manifestPath, manifest)
		return nil, errors.New(manifest.LastError)
	case asar.StatusOriginal, asar.StatusPartial:
		if err := platform.Preflight(inst, s.AllowMacOSTest); err != nil {
			return nil, err
		}
		if inst.PackageKind == "appimage-mounted" {
			manifest.Status = "unsupported-package"
			manifest.LastError = "mounted AppImage is immutable; use an extracted or repacked AppImage"
			_ = state.Save(manifestPath, manifest)
			return nil, errors.New(manifest.LastError)
		}
	}

	originalHash, err := asar.FileSHA256(inst.AsarPath)
	if err != nil {
		return nil, err
	}
	originalWebviewHash, err := optionalArchiveHash(inst.WebviewAsarPath)
	if err != nil {
		return nil, err
	}
	originalCLIHash := ""
	if inst.CLIPath != "" {
		originalCLIHash, err = asar.FileSHA256(inst.CLIPath)
		if err != nil {
			return nil, err
		}
	}
	backupDir, err := createBackup(s.CodexHome, inst, originalHash, runtime.GOOS == "darwin")
	if err != nil {
		return nil, err
	}
	rollback := func(cause error) error {
		if restoreErr := restoreBackup(inst, backupDir); restoreErr != nil {
			return fmt.Errorf("%v; rollback failed: %w", cause, restoreErr)
		}
		return cause
	}
	if originalCLI != nil {
		if err := restoreOfficialCLI(inst, originalCLI); err != nil {
			return nil, rollback(err)
		}
		// Plan from the restored signed binary, not its former patched catalog.
		catalogPlan, err = platform.ModelCatalogPatch(inst, probe.UltrafastModels)
		if err != nil {
			return nil, rollback(err)
		}
	}
	if len(probe.Candidates) > 0 {
		const suffix = ".speedpatch.tmp"
		for _, a := range archive.Archives {
			_ = os.Remove(a.Path + suffix)
		}
		copies, err := archive.PatchCopies(suffix)
		if err != nil {
			return nil, rollback(err)
		}
		defer func() {
			for path := range copies {
				_ = os.Remove(path + suffix)
			}
		}()
		for _, a := range archive.Archives {
			if _, changed := copies[a.Path]; changed {
				if err := replaceFile(a.Path+suffix, a.Path); err != nil {
					return nil, rollback(err)
				}
			}
		}
	}
	mainArchive, err := asar.Open(inst.AsarPath)
	if err != nil {
		return nil, rollback(err)
	}
	headerHash := sha256.Sum256(mainArchive.HeaderJSON)
	patchResult := &asar.PatchResult{TargetPath: probe.TargetPath, TargetPaths: probe.TargetPaths, PatchedHeaderHash: hex.EncodeToString(headerHash[:])}

	if err := platform.ApplyModelCatalog(inst, catalogPlan); err != nil {
		return nil, rollback(err)
	}
	if err := platform.Finalize(inst, patchResult.PatchedHeaderHash, catalogPlan != nil && !catalogPlan.External); err != nil {
		return nil, rollback(err)
	}
	verifiedArchive, err := asar.OpenBundle(inst.AsarPath, inst.WebviewAsarPath)
	if err != nil {
		return nil, rollback(err)
	}
	verifiedProbe, err := verifiedArchive.Probe()
	if err != nil || verifiedProbe.Status != asar.StatusPatched {
		if err == nil {
			err = fmt.Errorf("post-finalize probe returned %s", verifiedProbe.Status)
		}
		return nil, rollback(err)
	}
	if inst.PackageKind == "macos-app" {
		if !verifiedProbe.CatalogLoader || !verifiedProbe.SignedWorker {
			return nil, rollback(errors.New("app-server external catalog loader is missing; this application layout is not supported"))
		}
		if err := platform.VerifyOfficialCLI(inst); err != nil {
			return nil, rollback(err)
		}
		if err := platform.VerifyOfficialWorker(inst); err != nil {
			return nil, rollback(err)
		}
		manifest.CatalogSHA256, err = asar.FileSHA256(platform.ModelCatalogPath(inst))
		if err != nil {
			return nil, rollback(err)
		}
	}
	if remaining, err := platform.ModelCatalogPatch(inst, verifiedProbe.UltrafastModels); err != nil || remaining != nil {
		if err == nil {
			err = errors.New("native CLI model catalog still requires a patch")
		}
		return nil, rollback(err)
	}
	finalHash, err := asar.FileSHA256(inst.AsarPath)
	if err != nil {
		return nil, rollback(err)
	}
	manifest.PatchRuleVersion = RuleVersion
	manifest.TargetAsset = patchResult.TargetPath
	manifest.TargetAssets = patchResult.TargetPaths
	manifest.OriginalAsarSHA256 = originalHash
	manifest.PatchedAsarSHA256 = finalHash
	manifest.OriginalWebviewSHA256 = originalWebviewHash
	manifest.PatchedWebviewSHA256, err = optionalArchiveHash(inst.WebviewAsarPath)
	if err != nil {
		return nil, rollback(err)
	}
	manifest.OriginalCLISHA256 = originalCLIHash
	if inst.CLIPath != "" {
		manifest.PatchedCLISHA256, err = asar.FileSHA256(inst.CLIPath)
		if err != nil {
			return nil, rollback(err)
		}
	}
	manifest.BackupDir = backupDir
	if status == asar.StatusPartial && sameInstallation && originalBackup != "" {
		// Upgrading a UI-only patch must not discard the original rollback copy.
		manifest.BackupDir = originalBackup
		manifest.OriginalAsarSHA256 = previousOriginalHash
		manifest.OriginalWebviewSHA256 = previousWebviewHash
		manifest.OriginalCLISHA256 = previousOriginalCLIHash
	}
	manifest.Status = string(asar.StatusPatched)
	manifest.PatchedAt = now
	manifest.LastError = ""
	manifest.RestartRequired = markRestart
	manifest.RestartFailure = ""
	manifest.RestartAttemptID = ""
	manifest.RestartAttemptedAt = time.Time{}
	manifest.RestartCompletedAt = time.Time{}
	if err := state.Save(manifestPath, manifest); err != nil {
		return nil, rollback(err)
	}
	return &Result{Changed: true, Status: asar.StatusPatched, Manifest: manifest}, nil
}

func verifyRecordedCLI(inst *platform.Installation, manifest *state.Manifest) error {
	if manifest == nil || manifest.AppPath != inst.AppPath || manifest.AppVersion != inst.Version || manifest.Status != "patched" || manifest.PatchedCLISHA256 == "" {
		return nil
	}
	hash, err := asar.FileSHA256(inst.CLIPath)
	if err != nil {
		return err
	}
	if hash != manifest.PatchedCLISHA256 {
		return errors.New("native CLI hash differs from the recorded patched version")
	}
	return nil
}

func verifyRecordedCatalog(inst *platform.Installation, manifest *state.Manifest) error {
	if manifest == nil || manifest.AppPath != inst.AppPath || manifest.AppVersion != inst.Version || manifest.CatalogSHA256 == "" {
		return nil
	}
	hash, err := asar.FileSHA256(platform.ModelCatalogPath(inst))
	if err != nil {
		return err
	}
	if hash != manifest.CatalogSHA256 {
		return errors.New("external model catalog differs from the recorded version")
	}
	return nil
}

func restoreOfficialCLI(inst, original *platform.Installation) error {
	if err := platform.VerifyOfficialCLI(original); err != nil {
		return err
	}
	cliBundle := filepath.Join(inst.AppPath, "Contents", "Resources", "codex-cli", "CodexCLI.app")
	originalBundle := filepath.Join(original.AppPath, "Contents", "Resources", "codex-cli", "CodexCLI.app")
	if _, err := os.Stat(cliBundle); errors.Is(err, os.ErrNotExist) {
		return copyFile(original.CLIPath, inst.CLIPath)
	} else if err != nil {
		return err
	}
	work, err := os.MkdirTemp(filepath.Dir(cliBundle), ".official-cli-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	copyPath := filepath.Join(work, "CodexCLI.app")
	if output, err := exec.Command("/bin/cp", "-cR", originalBundle, copyPath).CombinedOutput(); err != nil {
		return fmt.Errorf("clone official CLI: %s", strings.TrimSpace(string(output)))
	}
	previous := filepath.Join(work, "previous.app")
	if err := os.Rename(cliBundle, previous); err != nil {
		return err
	}
	if err := os.Rename(copyPath, cliBundle); err != nil {
		_ = os.Rename(previous, cliBundle)
		return err
	}
	if err := platform.VerifyOfficialCLI(inst); err != nil {
		return err
	}
	worker := platform.OfficialWorkerPath(inst)
	workerCopy := filepath.Join(work, "official-service.app")
	if output, err := exec.Command("/bin/cp", "-cR", platform.OfficialWorkerPath(original), workerCopy).CombinedOutput(); err != nil {
		return fmt.Errorf("clone official service helper: %s", strings.TrimSpace(string(output)))
	}
	if err := os.Rename(worker, filepath.Join(work, "previous-service.app")); err != nil {
		return err
	}
	if err := os.Rename(workerCopy, worker); err != nil {
		_ = os.Rename(filepath.Join(work, "previous-service.app"), worker)
		return err
	}
	return platform.VerifyOfficialWorker(inst)
}

func (s Service) Restore() error {
	release, err := state.AcquireLock(state.LockPath(s.CodexHome))
	if err != nil {
		return fmt.Errorf("acquire patch lock: %w", err)
	}
	defer release()
	manifestPath := state.ManifestPath(s.CodexHome)
	manifest, err := state.Load(manifestPath)
	if err != nil {
		return err
	}
	if manifest == nil || manifest.BackupDir == "" {
		return errors.New("no patch backup is recorded")
	}
	inst, err := platform.Detect(manifest.AppPath)
	if err != nil {
		return err
	}
	if manifest.AppVersion == "" || inst.Version != manifest.AppVersion {
		return fmt.Errorf("backup version %q differs from installed version %q; restore skipped", manifest.AppVersion, inst.Version)
	}
	if err := restoreBackup(inst, manifest.BackupDir); err != nil {
		return err
	}
	manifest.Status = "restored"
	manifest.RestartRequired = false
	manifest.RestartFailure = ""
	manifest.LastCheckedAt = time.Now().UTC()
	return state.Save(manifestPath, manifest)
}

func createBackup(codexHome string, inst *platform.Installation, originalHash string, fullAppBackup bool) (string, error) {
	version := sanitize(inst.Version)
	if version == "" {
		version = "unknown"
	}
	name := version + "-" + originalHash[:12]
	if inst.WebviewAsarPath != "" {
		hash, err := optionalArchiveHash(inst.WebviewAsarPath)
		if err != nil {
			return "", err
		}
		name += "-" + hash[:12]
	}
	dir := filepath.Join(state.Root(codexHome), "backups", name)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create backup directory: %w", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "app.asar")); errors.Is(err, os.ErrNotExist) {
		if err := copyFile(inst.AsarPath, filepath.Join(dir, "app.asar")); err != nil {
			return "", err
		}
	}
	if inst.WebviewAsarPath != "" {
		target := filepath.Join(dir, "webview.asar")
		if _, err := os.Stat(target); errors.Is(err, os.ErrNotExist) {
			if err := copyFile(inst.WebviewAsarPath, target); err != nil {
				return "", err
			}
		}
	}
	if inst.CLIPath != "" && !fullAppBackup {
		if _, err := os.Stat(filepath.Join(dir, "native-cli")); errors.Is(err, os.ErrNotExist) {
			if err := copyFile(inst.CLIPath, filepath.Join(dir, "native-cli")); err != nil {
				return "", err
			}
		}
	}
	if runtime.GOOS == "darwin" {
		if _, err := os.Stat(filepath.Join(dir, "Info.plist")); errors.Is(err, os.ErrNotExist) {
			if err := copyFile(inst.InfoPlist, filepath.Join(dir, "Info.plist")); err != nil {
				return "", err
			}
		}
		if _, err := os.Stat(filepath.Join(dir, "ChatGPT")); errors.Is(err, os.ErrNotExist) {
			if err := copyFile(inst.Executable, filepath.Join(dir, "ChatGPT")); err != nil {
				return "", err
			}
		}
		signatureDir := filepath.Join(inst.AppPath, "Contents", "_CodeSignature")
		if _, err := os.Stat(filepath.Join(dir, "_CodeSignature")); errors.Is(err, os.ErrNotExist) {
			if err := copyTree(signatureDir, filepath.Join(dir, "_CodeSignature")); err != nil {
				return "", err
			}
		}
		if fullAppBackup {
			fullBackupPath := filepath.Join(dir, "ChatGPT.app")
			if _, err := os.Stat(fullBackupPath); errors.Is(err, os.ErrNotExist) {
				if output, err := exec.Command("/bin/cp", "-cR", inst.AppPath, fullBackupPath).CombinedOutput(); err != nil {
					return "", fmt.Errorf("clone full macOS app backup: %s", strings.TrimSpace(string(output)))
				}
			}
		}
	}
	return dir, nil
}

func restoreBackup(inst *platform.Installation, backupDir string) error {
	if runtime.GOOS == "darwin" {
		fullBackupPath := filepath.Join(backupDir, "ChatGPT.app")
		if info, err := os.Stat(fullBackupPath); err == nil && info.IsDir() {
			restoredPath := inst.AppPath + ".speedpatch.restore"
			brokenPath := inst.AppPath + ".speedpatch.broken"
			_ = os.RemoveAll(restoredPath)
			_ = os.RemoveAll(brokenPath)
			if output, err := exec.Command("/bin/cp", "-cR", fullBackupPath, restoredPath).CombinedOutput(); err != nil {
				return fmt.Errorf("clone full app restore: %s", strings.TrimSpace(string(output)))
			}
			if err := os.Rename(inst.AppPath, brokenPath); err != nil {
				return fmt.Errorf("stage patched app for restore: %w", err)
			}
			if err := os.Rename(restoredPath, inst.AppPath); err != nil {
				_ = os.Rename(brokenPath, inst.AppPath)
				return fmt.Errorf("activate restored app: %w", err)
			}
			_ = os.RemoveAll(brokenPath)
			return platform.Verify(inst)
		}
	}
	if err := copyFile(filepath.Join(backupDir, "app.asar"), inst.AsarPath); err != nil {
		return err
	}
	if inst.WebviewAsarPath != "" {
		if err := copyFile(filepath.Join(backupDir, "webview.asar"), inst.WebviewAsarPath); err != nil {
			return err
		}
	}
	if inst.CLIPath != "" {
		if _, err := os.Stat(filepath.Join(backupDir, "native-cli")); err == nil {
			if err := copyFile(filepath.Join(backupDir, "native-cli"), inst.CLIPath); err != nil {
				return err
			}
		}
	}
	if runtime.GOOS == "darwin" {
		if err := copyFile(filepath.Join(backupDir, "Info.plist"), inst.InfoPlist); err != nil {
			return err
		}
		if err := copyFile(filepath.Join(backupDir, "ChatGPT"), inst.Executable); err != nil {
			return err
		}
		signatureDir := filepath.Join(inst.AppPath, "Contents", "_CodeSignature")
		if err := os.RemoveAll(signatureDir); err != nil {
			return err
		}
		if err := copyTree(filepath.Join(backupDir, "_CodeSignature"), signatureDir); err != nil {
			return err
		}
	}
	return platform.Verify(inst)
}

func replaceFile(tempPath, destination string) error {
	rollbackPath := destination + ".speedpatch.old"
	_ = os.Remove(rollbackPath)
	if err := os.Rename(destination, rollbackPath); err != nil {
		return fmt.Errorf("stage original ASAR: %w", err)
	}
	if err := os.Rename(tempPath, destination); err != nil {
		_ = os.Rename(rollbackPath, destination)
		return fmt.Errorf("activate patched ASAR: %w", err)
	}
	if err := os.Remove(rollbackPath); err != nil {
		return fmt.Errorf("remove staged original ASAR: %w", err)
	}
	return nil
}

func copyFile(source, destination string) error {
	input, err := os.Open(source)
	if err != nil {
		return fmt.Errorf("open %s: %w", source, err)
	}
	defer input.Close()
	info, err := input.Stat()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0o700); err != nil {
		return err
	}
	output, err := os.OpenFile(destination, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, info.Mode().Perm())
	if err != nil {
		return fmt.Errorf("create %s: %w", destination, err)
	}
	if _, err := io.Copy(output, input); err != nil {
		output.Close()
		return err
	}
	if err := output.Sync(); err != nil {
		output.Close()
		return err
	}
	return output.Close()
}

func copyTree(source, destination string) error {
	return filepath.Walk(source, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(destination, relative)
		if info.IsDir() {
			return os.MkdirAll(target, info.Mode().Perm())
		}
		if info.Mode().IsRegular() {
			return copyFile(path, target)
		}
		return nil
	})
}

func sanitize(value string) string {
	value = strings.TrimSpace(value)
	value = strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, value)
	return strings.Trim(value, "-")
}

func RandomID() string {
	data := make([]byte, 12)
	if _, err := rand.Read(data); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(data)
}

func optionalArchiveHash(path string) (string, error) {
	if path == "" {
		return "", nil
	}
	return asar.FileSHA256(path)
}
