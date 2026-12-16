package restart

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"codex-speed-patch/internal/patch"
	"codex-speed-patch/internal/platform"
	"codex-speed-patch/internal/state"
)

type Service struct {
	CodexHome string
	AppPath   string
}

type Diagnostic struct {
	AppPath    string `json:"app_path"`
	Executable string `json:"executable"`
	PID        int    `json:"pid"`
}

func (s Service) Diagnose() (*Diagnostic, error) {
	inst, err := platform.Detect(s.AppPath)
	if err != nil {
		return nil, err
	}
	pid, err := findPID(inst)
	if err != nil {
		return nil, err
	}
	return &Diagnostic{AppPath: inst.AppPath, Executable: inst.Executable, PID: pid}, nil
}

func (s Service) Schedule(sessionID string, delay time.Duration) (bool, error) {
	release, err := state.AcquireLock(state.RestartLockPath(s.CodexHome))
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return false, nil
		}
		return false, err
	}
	defer release()

	manifestPath := state.ManifestPath(s.CodexHome)
	manifest, err := state.Load(manifestPath)
	if err != nil {
		return false, err
	}
	if manifest == nil || !manifest.RestartRequired || manifest.Status != "patched" {
		return false, nil
	}
	if sessionID != "" {
		manifest.ResumeSessionID = sessionID
	}
	attemptID := patch.RandomID()
	manifest.RestartRequired = false
	manifest.RestartAttemptID = attemptID
	manifest.RestartRequestedAt = time.Now().UTC()
	manifest.RestartFailure = ""
	if err := state.Save(manifestPath, manifest); err != nil {
		return false, err
	}
	executable, err := os.Executable()
	if err != nil {
		return false, err
	}
	args := []string{
		"restart-worker",
		"--codex-home", s.CodexHome,
		"--attempt-id", attemptID,
		"--delay", delay.String(),
	}
	if manifest.AppPath != "" {
		args = append(args, "--app", manifest.AppPath)
	}
	if err := startDetached(executable, args); err != nil {
		manifest.RestartRequired = true
		manifest.RestartFailure = err.Error()
		_ = state.Save(manifestPath, manifest)
		return false, err
	}
	return true, nil
}

func (s Service) RunWorker(attemptID string, delay time.Duration) error {
	manifestPath := state.ManifestPath(s.CodexHome)
	manifest, err := state.Load(manifestPath)
	if err != nil {
		return err
	}
	if manifest == nil || manifest.RestartAttemptID != attemptID || attemptID == "" {
		return errors.New("restart attempt is stale or missing")
	}
	if delay > 0 {
		time.Sleep(delay)
	}
	inst, err := platform.Detect(firstNonEmpty(s.AppPath, manifest.AppPath))
	if err != nil {
		return s.fail(manifest, err)
	}
	manifest.RestartAttemptedAt = time.Now().UTC()
	if err := state.Save(manifestPath, manifest); err != nil {
		return err
	}

	if err := requestQuit(inst); err != nil {
		return s.fail(manifest, err)
	}
	if err := waitForExit(inst, 15*time.Second); err != nil {
		return s.fail(manifest, err)
	}
	if err := launch(inst, manifest.ResumeSessionID); err != nil {
		return s.fail(manifest, err)
	}
	manifest.RestartCompletedAt = time.Now().UTC()
	manifest.RestartFailure = ""
	return state.Save(manifestPath, manifest)
}

func (s Service) fail(manifest *state.Manifest, cause error) error {
	manifest.RestartRequired = true
	manifest.RestartFailure = cause.Error()
	_ = state.Save(state.ManifestPath(s.CodexHome), manifest)
	return cause
}

func requestQuit(inst *platform.Installation) error {
	switch runtime.GOOS {
	case "darwin":
		output, err := exec.Command("/usr/bin/osascript", "-e", "tell application "+strconv.Quote(inst.AppPath)+" to quit").CombinedOutput()
		if err != nil {
			return fmt.Errorf("request Codex quit: %s", strings.TrimSpace(string(output)))
		}
		return nil
	case "windows":
		pid, err := findPID(inst)
		if err != nil || pid == 0 {
			return nil
		}
		output, err := exec.Command("taskkill", "/PID", strconv.Itoa(pid)).CombinedOutput()
		if err != nil {
			return fmt.Errorf("request Codex quit: %s", strings.TrimSpace(string(output)))
		}
		return nil
	case "linux":
		pid, err := findPID(inst)
		if err != nil || pid == 0 {
			return nil
		}
		if output, err := exec.Command("kill", "-TERM", strconv.Itoa(pid)).CombinedOutput(); err != nil {
			return fmt.Errorf("request Codex quit: %s", strings.TrimSpace(string(output)))
		}
		return nil
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

func waitForExit(inst *platform.Installation, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		pid, err := findPID(inst)
		if err != nil {
			return err
		}
		if pid == 0 {
			return nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	return fmt.Errorf("Codex did not exit within %s; force termination is disabled", timeout)
}

// QuitAndWait stops only the selected application and waits for its helpers.
// Process inspection errors abort replacement instead of treating it as stopped.
func QuitAndWait(inst *platform.Installation, timeout time.Duration) error {
	if runtime.GOOS != "darwin" {
		return errors.New("bundle replacement requires macOS")
	}
	tracker := &bundleProcessTracker{executable: inst.Executable, prefix: filepath.Clean(inst.AppPath) + "/Contents/", owned: make(map[int]string), external: make(map[int]string)}
	remaining := func() (int, bool, error) {
		output, err := exec.Command("/bin/ps", "-axo", "pid=,ppid=,lstart=,comm=").Output()
		if err != nil {
			return 0, false, fmt.Errorf("inspect application processes: %w", err)
		}
		processes, err := parseBundleProcesses(string(output))
		if err != nil {
			return 0, false, err
		}
		return tracker.observe(processes)
	}
	pid, running, err := remaining()
	if err != nil || !running {
		return err
	}
	if pid == 0 {
		return errors.New("application helpers remain without a main process; replacement cancelled")
	}
	// NSRunningApplication sends the normal quit event to this exact PID and
	// lets the app clean up its native children. SIGTERM can orphan monitors.
	script := fmt.Sprintf(`ObjC.import("AppKit"); var selected = $.NSRunningApplication.runningApplicationWithProcessIdentifier(%d); if (!selected.isNil() && !selected.terminate) throw Error("Application rejected normal termination");`, pid)
	if output, err := exec.Command("/usr/bin/osascript", "-l", "JavaScript", "-e", script).CombinedOutput(); err != nil {
		return fmt.Errorf("request application shutdown: %s", strings.TrimSpace(string(output)))
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		_, running, err = remaining()
		if err != nil || !running {
			return err
		}
		time.Sleep(250 * time.Millisecond)
	}
	return fmt.Errorf("application or helpers still running after %s; replacement cancelled", timeout)
}

type bundleProcess struct {
	parent           int
	started, command string
}

func parseBundleProcesses(output string) (map[int]bundleProcess, error) {
	processes := make(map[int]bundleProcess)
	for _, line := range strings.Split(output, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 8 {
			return nil, errors.New("incomplete application process snapshot")
		}
		pid, err := strconv.Atoi(fields[0])
		if err != nil || pid <= 0 {
			return nil, errors.New("invalid process ID in application snapshot")
		}
		parent, err := strconv.Atoi(fields[1])
		if err != nil || parent < 0 {
			return nil, errors.New("invalid parent process ID in application snapshot")
		}
		if _, duplicate := processes[pid]; duplicate {
			return nil, errors.New("duplicate process ID in application snapshot")
		}
		command := strings.TrimSpace(line)
		for _, field := range fields[:7] {
			command = strings.TrimSpace(strings.TrimPrefix(command, field))
		}
		processes[pid] = bundleProcess{parent: parent, started: strings.Join(fields[2:7], " "), command: command}
	}
	if len(processes) == 0 {
		return nil, errors.New("empty application process snapshot")
	}
	return processes, nil
}

// Keep ownership across reparenting, using the start time to distinguish PID
// reuse. External tools can use bundled executables without belonging to the app.
type bundleProcessTracker struct {
	executable, prefix string
	owned, external    map[int]string
}

func (t *bundleProcessTracker) observe(processes map[int]bundleProcess) (int, bool, error) {
	owned := make(map[int]bool)
	main := 0
	for pid, p := range processes {
		if t.owned[pid] == p.started {
			owned[pid] = true
		}
		if p.command == t.executable {
			if main != 0 {
				return 0, false, errors.New("multiple selected application instances; replacement cancelled")
			}
			main = pid
			owned[pid] = true
		}
	}
	for changed := true; changed; {
		changed = false
		for pid, p := range processes {
			if !owned[pid] && owned[p.parent] {
				owned[pid] = true
				changed = true
			}
		}
	}
	for pid := range owned {
		t.owned[pid] = processes[pid].started
	}
	unknown := false
	for pid, p := range processes {
		if owned[pid] || !strings.HasPrefix(p.command, t.prefix) || t.external[pid] == p.started {
			continue
		}
		// Crashpad is independently launched and normally has launchd as parent.
		// It is not an ordinary application child and receives no signal here.
		if p.parent == 1 && filepath.Base(p.command) == "browser_crashpad_handler" {
			continue
		}
		parent, seen := p.parent, make(map[int]bool)
		external := false
		for parent > 1 && !seen[parent] {
			seen[parent] = true
			ancestor, ok := processes[parent]
			if !ok {
				break
			}
			if !strings.HasPrefix(ancestor.command, t.prefix) {
				external = true
				break
			}
			parent = ancestor.parent
		}
		if external {
			t.external[pid] = p.started
		} else {
			unknown = true
		}
	}
	return main, len(owned) > 0 || unknown, nil
}

type LaunchOptions struct {
	Args []string
	Env  []string
}

// LaunchAndVerify detects immediate crashes, not just a successful open command.
func LaunchAndVerify(inst *platform.Installation, sessionID string, options ...LaunchOptions) error {
	if err := launch(inst, sessionID, options...); err != nil {
		return err
	}
	deadline := time.Now().Add(15 * time.Second)
	var pid int
	for time.Now().Before(deadline) {
		var err error
		pid, err = findPID(inst)
		if err != nil {
			return err
		}
		if pid != 0 {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if pid == 0 {
		return errors.New("application did not start")
	}
	time.Sleep(10 * time.Second)
	current, err := findPID(inst)
	if err != nil {
		return err
	}
	if current != pid {
		return errors.New("application exited shortly after launch")
	}
	return nil
}

func findPID(inst *platform.Installation) (int, error) {
	switch runtime.GOOS {
	case "darwin", "linux":
		psPath, err := exec.LookPath("ps")
		if err != nil {
			return 0, err
		}
		output, err := exec.Command(psPath, "-axo", "pid=,command=").Output()
		if err != nil {
			return 0, err
		}
		for _, line := range strings.Split(string(output), "\n") {
			fields := strings.Fields(strings.TrimSpace(line))
			if len(fields) < 2 {
				continue
			}
			pid, parseErr := strconv.Atoi(fields[0])
			if parseErr != nil || pid <= 0 || pid == os.Getpid() {
				continue
			}
			commandLine := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), fields[0]))
			if commandLine == inst.Executable || strings.HasPrefix(commandLine, inst.Executable+" ") {
				return pid, nil
			}
		}
		return 0, nil
	case "windows":
		command := exec.Command("powershell", "-NoProfile", "-Command", fmt.Sprintf(`(Get-Process | Where-Object {$_.Path -eq '%s'} | Select-Object -First 1 -ExpandProperty Id)`, strings.ReplaceAll(inst.Executable, "'", "''")))
		output, err := command.Output()
		if err != nil {
			return 0, nil
		}
		for _, line := range strings.Fields(string(output)) {
			pid, parseErr := strconv.Atoi(strings.TrimSpace(line))
			if parseErr == nil && pid > 0 && pid != os.Getpid() {
				return pid, nil
			}
		}
		return 0, nil
	default:
		return 0, nil
	}
}

func launch(inst *platform.Installation, sessionID string, options ...LaunchOptions) error {
	deepLink := ""
	if sessionID != "" {
		deepLink = "codex://threads/" + sessionID
	}
	switch runtime.GOOS {
	case "darwin":
		args := []string{"-na", inst.AppPath}
		if len(options) > 0 {
			for _, entry := range options[0].Env {
				args = append(args, "--env", entry)
			}
			if len(options[0].Args) > 0 {
				args = append(args, "--args")
				args = append(args, options[0].Args...)
			}
		}
		if output, err := exec.Command("/usr/bin/open", args...).CombinedOutput(); err != nil {
			return fmt.Errorf("launch Codex: %s", strings.TrimSpace(string(output)))
		}
		if deepLink != "" {
			time.Sleep(2 * time.Second)
			_ = exec.Command("/usr/bin/open", deepLink).Run()
		}
		return nil
	case "windows":
		args := []string{}
		if deepLink != "" {
			args = append(args, deepLink)
		}
		return exec.Command(inst.Executable, args...).Start()
	case "linux":
		args := []string{}
		if deepLink != "" {
			args = append(args, deepLink)
		}
		return exec.Command(inst.Executable, args...).Start()
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
