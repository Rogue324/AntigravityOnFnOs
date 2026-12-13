package agy

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Rogue324/AntigravityOnFnOs/backend/internal/config"
)

const OfficialInstallURL = "https://antigravity.google/cli/install.sh"
const OfficialManifestBaseURL = "https://antigravity-cli-auto-updater-974169037036.us-central1.run.app/manifests"

const defaultSystemPath = "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
const latestVersionCacheTTL = 10 * time.Minute

var semverPattern = regexp.MustCompile(`v?(\d+\.\d+(?:\.\d+)?)`)

type Status struct {
	Installed         bool     `json:"installed"`
	BinaryPath        string   `json:"binary_path"`
	Version           string   `json:"version"`
	LatestVersion     string   `json:"latest_version,omitempty"`
	UpdateAvailable   bool     `json:"update_available"`
	VersionCheckError string   `json:"version_check_error,omitempty"`
	Authenticated     bool     `json:"authenticated"`
	HomeDir           string   `json:"home_dir"`
	ProxyActive       bool     `json:"proxy_active"`
	WarmSessions      []string `json:"warm_sessions,omitempty"`
}

type ProxyTestResult struct {
	OK         bool   `json:"ok"`
	StatusCode int    `json:"status_code,omitempty"`
	LatencyMs  int64  `json:"latency_ms"`
	Error      string `json:"error,omitempty"`
	TargetURL  string `json:"target_url"`
}

type Manager struct {
	cfgStore     *config.Store
	pool         *workerPool
	acpPool      *acpPool
	rc           *remoteControlSupervisor
	permsMu      sync.Mutex
	pendingPerms map[string]*pendingPermission
	permSeq      atomic.Int64
	installMu    sync.Mutex
	installing   bool

	latestMu        sync.Mutex
	latestVersion   string
	latestErr       string
	latestCheckedAt time.Time
}

func NewManager(cfgStore *config.Store) *Manager {
	m := &Manager{
		cfgStore:     cfgStore,
		pool:         newWorkerPool(),
		acpPool:      newACPPool(),
		pendingPerms: make(map[string]*pendingPermission),
	}
	m.rc = newRemoteControlSupervisor(m)
	return m
}

// StartBackgroundServices starts persistent background features configured by the user.
func (m *Manager) StartBackgroundServices() {
	m.SyncRemoteControl()
}

// SyncRemoteControl ensures the managed remote-control daemon matches the persisted config.
func (m *Manager) SyncRemoteControl() {
	if m.rc == nil {
		return
	}
	if m.cfgStore.Get().RemoteControlEnabled {
		m.rc.Start()
	} else {
		m.rc.Stop()
	}
}

// RestartRemoteControl restarts the managed remote-control daemon if it is currently enabled.
func (m *Manager) RestartRemoteControl() bool {
	if m.rc == nil {
		return false
	}
	return m.rc.Restart()
}

// RemoteControlStatus returns the live runtime state and recent logs of the remote-control daemon.
func (m *Manager) RemoteControlStatus() RemoteControlStatus {
	if m.rc == nil {
		return RemoteControlStatus{State: "stopped", Logs: []string{}}
	}
	return m.rc.Status()
}

func (m *Manager) CloseSession(sessionID string) {
	if m.pool != nil {
		m.pool.closeSession(sessionID)
	}
	if m.acpPool != nil {
		m.acpPool.closeSession(sessionID)
	}
}

func (m *Manager) CloseChatPool() {
	if m.pool != nil {
		m.pool.closeAll()
	}
	if m.acpPool != nil {
		m.acpPool.closeAll()
	}
}

func (m *Manager) CloseAll() {
	m.CloseChatPool()
	if m.rc != nil {
		m.rc.Stop()
	}
}

// ResolveShell returns an absolute path to bash or sh without relying on daemon PATH.
func (m *Manager) ResolveShell() string {
	for _, candidate := range []string{
		"/bin/bash",
		"/usr/bin/bash",
		"/usr/local/bin/bash",
		"/bin/sh",
		"/usr/bin/sh",
	} {
		if st, err := os.Stat(candidate); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 {
			return candidate
		}
	}
	if p, err := exec.LookPath("bash"); err == nil {
		return p
	}
	if p, err := exec.LookPath("sh"); err == nil {
		return p
	}
	return "/bin/sh"
}

// ResolveBinary locates the agy executable across custom, app-local, and system paths.
func (m *Manager) ResolveBinary() string {
	cfg := m.cfgStore.Get()
	paths := m.cfgStore.Paths()

	candidates := []string{}
	if cfg.AgyBinaryPath != "" {
		candidates = append(candidates, cfg.AgyBinaryPath)
	}
	candidates = append(candidates,
		filepath.Join(paths.BinDir, "agy"),
		filepath.Join(paths.HomeDir, ".local", "bin", "agy"),
		filepath.Join(paths.HomeDir, ".antigravity", "bin", "agy"),
		"/usr/local/bin/agy",
		"/usr/bin/agy",
	)

	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 {
			return c
		}
	}

	if p, err := exec.LookPath("agy"); err == nil {
		return p
	}
	return ""
}

// BuildEnv constructs the isolated environment for agy child processes with proxy injection.
func (m *Manager) BuildEnv(extra ...string) []string {
	cfg := m.cfgStore.Get()
	paths := m.cfgStore.Paths()

	seenPath := make(map[string]bool)
	var pathParts []string
	addPath := func(p string) {
		p = strings.TrimSpace(p)
		if p == "" || seenPath[p] {
			return
		}
		seenPath[p] = true
		pathParts = append(pathParts, p)
	}

	addPath(paths.BinDir)
	addPath(filepath.Join(paths.HomeDir, ".local", "bin"))
	addPath(filepath.Join(paths.HomeDir, ".antigravity", "bin"))
	for _, p := range strings.Split(os.Getenv("PATH"), ":") {
		addPath(p)
	}
	for _, p := range strings.Split(defaultSystemPath, ":") {
		addPath(p)
	}

	envMap := make(map[string]string)
	for _, kv := range os.Environ() {
		if idx := strings.IndexByte(kv, '='); idx > 0 {
			envMap[kv[:idx]] = kv[idx+1:]
		}
	}

	envMap["HOME"] = paths.HomeDir
	envMap["XDG_CONFIG_HOME"] = filepath.Join(paths.HomeDir, ".config")
	envMap["XDG_DATA_HOME"] = filepath.Join(paths.HomeDir, ".local", "share")
	envMap["XDG_CACHE_HOME"] = filepath.Join(paths.HomeDir, ".cache")
	envMap["PATH"] = strings.Join(pathParts, ":")
	envMap["TERM"] = "xterm-256color"
	envMap["COLORTERM"] = "truecolor"
	envMap["LANG"] = "C.UTF-8"
	// Keep OAuth tokens in file storage under the isolated HOME so headless fnOS
	// daemons without a desktop D-Bus keyring share credentials reliably between
	// Web Terminal login and `agy acp`.
	envMap["AGY_CLI_FORCE_FILE_TOKEN_STORAGE"] = "1"
	envMap["AGY_ACP_FORCE_FILE_STORAGE"] = "1"

	// Inject proxy settings cleanly
	if cfg.HTTPProxy != "" {
		envMap["HTTP_PROXY"] = cfg.HTTPProxy
		envMap["http_proxy"] = cfg.HTTPProxy
	} else {
		delete(envMap, "HTTP_PROXY")
		delete(envMap, "http_proxy")
	}

	httpsProxy := cfg.HTTPSProxy
	if httpsProxy == "" {
		httpsProxy = cfg.HTTPProxy
	}
	if httpsProxy != "" {
		envMap["HTTPS_PROXY"] = httpsProxy
		envMap["https_proxy"] = httpsProxy
	} else {
		delete(envMap, "HTTPS_PROXY")
		delete(envMap, "https_proxy")
	}

	if cfg.NoProxy != "" {
		envMap["NO_PROXY"] = cfg.NoProxy
		envMap["no_proxy"] = cfg.NoProxy
	}

	for _, kv := range extra {
		if idx := strings.IndexByte(kv, '='); idx > 0 {
			envMap[kv[:idx]] = kv[idx+1:]
		}
	}

	out := make([]string, 0, len(envMap))
	for k, v := range envMap {
		out = append(out, k+"="+v)
	}
	return out
}

// GetStatus inspects agy installation, version, latest release version, and local auth credential presence.
func (m *Manager) GetStatus(ctx context.Context) Status {
	return m.GetStatusWithRefresh(ctx, false)
}

// GetStatusWithRefresh inspects agy status and optionally bypasses the cached latest release check.
func (m *Manager) GetStatusWithRefresh(ctx context.Context, forceRefresh bool) Status {
	cfg := m.cfgStore.Get()
	paths := m.cfgStore.Paths()
	bin := m.ResolveBinary()

	st := Status{
		Installed:     bin != "",
		BinaryPath:    bin,
		HomeDir:       paths.HomeDir,
		ProxyActive:   cfg.HTTPProxy != "" || cfg.HTTPSProxy != "",
		Authenticated: m.checkAuthenticated(ctx, bin, paths.HomeDir),
		WarmSessions:  m.acpPool.activeSessionIDs(),
	}

	if bin != "" {
		verCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
		defer cancel()
		cmd := exec.CommandContext(verCtx, bin, "--version")
		cmd.Env = m.BuildEnv()
		if out, err := cmd.CombinedOutput(); err == nil {
			st.Version = strings.TrimSpace(string(out))
		}
	}

	latest, checkErr := m.fetchLatestVersion(ctx, forceRefresh)
	st.LatestVersion = latest
	st.VersionCheckError = checkErr
	if st.Installed && latest != "" && st.Version != "" {
		st.UpdateAvailable = CompareVersions(st.Version, latest) < 0
	}

	return st
}

func (m *Manager) fetchLatestVersion(ctx context.Context, forceRefresh bool) (string, string) {
	m.latestMu.Lock()
	if !forceRefresh && !m.latestCheckedAt.IsZero() && time.Since(m.latestCheckedAt) < latestVersionCacheTTL {
		v, e := m.latestVersion, m.latestErr
		m.latestMu.Unlock()
		return v, e
	}
	m.latestMu.Unlock()

	cfg := m.cfgStore.Get()
	platform := detectManifestPlatform()
	manifestURL := fmt.Sprintf("%s/%s.json", OfficialManifestBaseURL, platform)

	checkCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()

	client, err := m.httpClientWithProxy(cfg.HTTPProxy, cfg.HTTPSProxy, 6*time.Second)
	if err != nil {
		return m.recordLatestVersion("", err.Error())
	}

	req, err := http.NewRequestWithContext(checkCtx, http.MethodGet, manifestURL, nil)
	if err != nil {
		return m.recordLatestVersion("", err.Error())
	}
	resp, err := client.Do(req)
	if err != nil {
		return m.recordLatestVersion("", "获取最新版本失败（请检查网络或代理）")
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return m.recordLatestVersion("", fmt.Sprintf("版本检测接口返回 HTTP %d", resp.StatusCode))
	}

	var manifest struct {
		Version string `json:"version"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 256*1024)).Decode(&manifest); err != nil {
		return m.recordLatestVersion("", "解析版本清单失败")
	}
	ver := strings.TrimSpace(manifest.Version)
	if ver == "" {
		return m.recordLatestVersion("", "版本清单缺少 version 字段")
	}
	return m.recordLatestVersion(ver, "")
}

func (m *Manager) recordLatestVersion(ver, errMsg string) (string, string) {
	m.latestMu.Lock()
	defer m.latestMu.Unlock()
	if ver != "" {
		m.latestVersion = ver
		m.latestErr = ""
		m.latestCheckedAt = time.Now()
		return m.latestVersion, ""
	}
	m.latestErr = errMsg
	m.latestCheckedAt = time.Now().Add(-latestVersionCacheTTL + 30*time.Second)
	return m.latestVersion, errMsg
}

func detectManifestPlatform() string {
	osName := runtime.GOOS
	if osName != "darwin" && osName != "linux" {
		osName = "linux"
	}
	arch := runtime.GOARCH
	if arch != "amd64" && arch != "arm64" {
		arch = "amd64"
	}
	return osName + "_" + arch
}

// ExtractSemver extracts the first dotted numeric version (e.g. "1.5.28") from a raw string.
func ExtractSemver(raw string) string {
	m := semverPattern.FindStringSubmatch(strings.TrimSpace(raw))
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

// CompareVersions compares two version strings numerically.
// Returns -1 if a < b, 0 if equal (or unparseable), 1 if a > b.
func CompareVersions(a, b string) int {
	va := ExtractSemver(a)
	vb := ExtractSemver(b)
	if va == "" || vb == "" {
		return 0
	}
	pa := strings.Split(va, ".")
	pb := strings.Split(vb, ".")
	maxLen := len(pa)
	if len(pb) > maxLen {
		maxLen = len(pb)
	}
	for i := 0; i < maxLen; i++ {
		var na, nb int
		if i < len(pa) {
			na, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			nb, _ = strconv.Atoi(pb[i])
		}
		if na < nb {
			return -1
		}
		if na > nb {
			return 1
		}
	}
	return 0
}

type ModelOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// ListModels runs `agy models` to fetch the available model slugs and human-readable names.
func (m *Manager) ListModels(ctx context.Context) ([]ModelOption, error) {
	bin := m.ResolveBinary()
	if bin == "" {
		return []ModelOption{}, nil
	}

	cmdCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cmdCtx, bin, "models")
	cmd.Env = m.BuildEnv("NO_COLOR=1")
	out, err := cmd.Output()
	if err != nil {
		return []ModelOption{}, err
	}

	var models []ModelOption
	seen := make(map[string]bool)
	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "-") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		id := fields[0]
		// Skip header lines like "MODEL" or "Available"
		lowerID := strings.ToLower(id)
		if lowerID == "model" || lowerID == "slug" || lowerID == "available" || strings.HasSuffix(id, ":") {
			continue
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		label := id
		if len(fields) > 1 {
			label = strings.TrimSpace(strings.TrimPrefix(line, id))
		}
		models = append(models, ModelOption{ID: id, Label: label})
	}
	return models, nil
}

func (m *Manager) checkAuthenticated(ctx context.Context, bin, homeDir string) bool {
	if bin != "" {
		checkCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
		defer cancel()
		cmd := exec.CommandContext(checkCtx, bin, "login", "--status")
		cmd.Env = m.BuildEnv("NO_COLOR=1")
		out, err := cmd.CombinedOutput()
		if err == nil {
			return true
		}
		// If the CLI supports `agy login --status`, exit code 1 means not signed in.
		// Older agy versions (< 1.5.28) return an unknown command/flag error, in which
		// case we fall back to inspecting known credential files.
		if checkCtx.Err() == nil {
			lower := strings.ToLower(string(out))
			unsupported := strings.Contains(lower, "unknown command") ||
				strings.Contains(lower, "unknown flag") ||
				strings.Contains(lower, "unrecognized") ||
				strings.Contains(lower, "invalid option") ||
				strings.Contains(lower, "flag provided but not defined")
			if !unsupported {
				var exitErr *exec.ExitError
				if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
					return false
				}
			}
		}
	}
	return m.hasCredentialFiles(homeDir)
}

func (m *Manager) hasCredentialFiles(homeDir string) bool {
	if strings.TrimSpace(os.Getenv("GEMINI_API_KEY")) != "" ||
		strings.TrimSpace(os.Getenv("GOOGLE_APPLICATION_CREDENTIALS")) != "" {
		return true
	}

	// Only treat actual OAuth / credential token files as authenticated; do not
	// match generic config/state files like settings.json or installation_id.
	tokenFiles := []string{
		filepath.Join(homeDir, ".gemini", "antigravity-cli", "antigravity-oauth-token"),
		filepath.Join(homeDir, ".gemini", "antigravity-cli", "acp_token.json"),
		filepath.Join(homeDir, ".gemini", "antigravity-cli", "oauth_creds.json"),
		filepath.Join(homeDir, ".gemini", "antigravity-cli", "credentials.json"),
		filepath.Join(homeDir, ".gemini", "oauth_creds.json"),
		filepath.Join(homeDir, ".gemini", "google_accounts.json"),
		filepath.Join(homeDir, ".config", "antigravity", "antigravity-oauth-token"),
		filepath.Join(homeDir, ".config", "antigravity", "oauth_creds.json"),
		filepath.Join(homeDir, ".config", "antigravity-cli", "antigravity-oauth-token"),
		filepath.Join(homeDir, ".local", "share", "antigravity", "antigravity-oauth-token"),
		filepath.Join(homeDir, ".local", "share", "antigravity-cli", "antigravity-oauth-token"),
	}
	for _, f := range tokenFiles {
		if info, err := os.Stat(f); err == nil && !info.IsDir() && info.Size() > 0 {
			return true
		}
	}
	return false
}

func (m *Manager) httpClientWithProxy(httpProxy, httpsProxy string, timeout time.Duration) (*http.Client, error) {
	proxyStr := strings.TrimSpace(httpsProxy)
	if proxyStr == "" {
		proxyStr = strings.TrimSpace(httpProxy)
	}
	transport := &http.Transport{}
	if proxyStr != "" {
		parsed, err := url.Parse(proxyStr)
		if err != nil {
			return nil, fmt.Errorf("代理地址格式无效: %w", err)
		}
		transport.Proxy = http.ProxyURL(parsed)
	}
	return &http.Client{
		Transport: transport,
		Timeout:   timeout,
	}, nil
}

// InstallOrUpgrade downloads the official agy install script via Go HTTP (respecting proxy)
// and executes it with an absolute shell path, streaming log lines.
func (m *Manager) InstallOrUpgrade(ctx context.Context, onLog func(line string)) error {
	m.installMu.Lock()
	if m.installing {
		m.installMu.Unlock()
		return errors.New("installation already in progress")
	}
	m.installing = true
	m.installMu.Unlock()

	defer func() {
		m.installMu.Lock()
		m.installing = false
		m.installMu.Unlock()
	}()

	cfg := m.cfgStore.Get()
	paths := m.cfgStore.Paths()
	if err := os.MkdirAll(paths.BinDir, 0o750); err != nil {
		return err
	}

	shellBin := m.ResolveShell()
	onLog(fmt.Sprintf("[info] Downloading installer from %s ...", OfficialInstallURL))
	onLog(fmt.Sprintf("[info] Target HOME=%s, BIN=%s, SHELL=%s", paths.HomeDir, paths.BinDir, shellBin))

	client, err := m.httpClientWithProxy(cfg.HTTPProxy, cfg.HTTPSProxy, 45*time.Second)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, OfficialInstallURL, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("下载安装脚本失败（请检查网络或代理配置）: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("下载安装脚本返回异常状态码: HTTP %d", resp.StatusCode)
	}

	scriptBytes, err := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if err != nil {
		return fmt.Errorf("读取安装脚本失败: %w", err)
	}

	scriptFile := filepath.Join(paths.DataDir, "install-agy.sh")
	if err := os.WriteFile(scriptFile, scriptBytes, 0o700); err != nil {
		return fmt.Errorf("写入临时安装脚本失败: %w", err)
	}
	defer os.Remove(scriptFile)

	// install.sh exits early if $HOME/.local/bin/agy already exists; move it aside with rollback on failure.
	defaultInstalledBin := filepath.Join(paths.HomeDir, ".local", "bin", "agy")
	backupBin := defaultInstalledBin + ".bak"
	hadExisting := false
	if _, statErr := os.Stat(defaultInstalledBin); statErr == nil {
		_ = os.Remove(backupBin)
		if renameErr := os.Rename(defaultInstalledBin, backupBin); renameErr == nil {
			hadExisting = true
			onLog("[info] Existing agy binary backed up for upgrade...")
		}
	}

	onLog("[info] Running installer script...")
	cmd := exec.CommandContext(ctx, shellBin, scriptFile)
	cmd.Env = m.BuildEnv("INSTALL_DIR=" + paths.BinDir)
	cmd.Dir = paths.HomeDir

	pr, pw := io.Pipe()
	cmd.Stdout = pw
	cmd.Stderr = pw

	if err := cmd.Start(); err != nil {
		_ = pr.Close()
		_ = pw.Close()
		if hadExisting {
			_ = os.Rename(backupBin, defaultInstalledBin)
		}
		return err
	}

	scanDone := make(chan struct{})
	go func() {
		defer close(scanDone)
		scanner := bufio.NewScanner(pr)
		scanner.Buffer(make([]byte, 0, 64*1024), 512*1024)
		for scanner.Scan() {
			onLog(scanner.Text())
		}
	}()

	waitErr := cmd.Wait()
	_ = pw.Close()
	<-scanDone
	_ = pr.Close()

	if waitErr != nil {
		if hadExisting {
			_ = os.Rename(backupBin, defaultInstalledBin)
		}
		return fmt.Errorf("installer failed: %w", waitErr)
	}
	if hadExisting {
		_ = os.Remove(backupBin)
	}

	// Ensure a symlink exists in ${TRIM_PKGVAR}/bin/agy if installed into ~/.local/bin or similar
	if resolved := m.ResolveBinary(); resolved != "" {
		targetLink := filepath.Join(paths.BinDir, "agy")
		if resolved != targetLink {
			_ = os.Remove(targetLink)
			_ = os.Symlink(resolved, targetLink)
		}
		onLog(fmt.Sprintf("[ok] agy installed at %s", resolved))
	} else {
		onLog("[warn] Installer exited 0, but agy binary was not detected in expected paths.")
	}

	m.latestMu.Lock()
	m.latestCheckedAt = time.Time{}
	m.latestMu.Unlock()

	return nil
}

// TestProxy checks outbound connectivity through the provided proxy URLs.
func (m *Manager) TestProxy(ctx context.Context, httpProxy, httpsProxy string) ProxyTestResult {
	target := "https://antigravity.google"
	start := time.Now()

	client, err := m.httpClientWithProxy(httpProxy, httpsProxy, 8*time.Second)
	if err != nil {
		return ProxyTestResult{
			OK:        false,
			LatencyMs: time.Since(start).Milliseconds(),
			Error:     err.Error(),
			TargetURL: target,
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, target, nil)
	if err != nil {
		return ProxyTestResult{
			OK:        false,
			LatencyMs: time.Since(start).Milliseconds(),
			Error:     err.Error(),
			TargetURL: target,
		}
	}

	resp, err := client.Do(req)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		return ProxyTestResult{
			OK:        false,
			LatencyMs: latency,
			Error:     err.Error(),
			TargetURL: target,
		}
	}
	defer resp.Body.Close()

	return ProxyTestResult{
		OK:         resp.StatusCode < 500,
		StatusCode: resp.StatusCode,
		LatencyMs:  latency,
		TargetURL:  target,
	}
}
