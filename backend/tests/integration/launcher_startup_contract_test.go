package integrationtest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/coachpo/prism/backend/tests/testsupport/containername"
)

const (
	launcherBackendPort  = 8000
	launcherDatabasePort = 15432
	launcherDatabaseURL  = "postgres://prism:prism@localhost:15432/prism?sslmode=disable"
)

func TestStartShHeadlessSeedsMissingBootstrap(t *testing.T) {
	preflightStartShLauncher(t)

	configPath := filepath.Join(t.TempDir(), "config.json")
	run := startShLauncher(t, "headless", configPath, 120*time.Second)

	waitForStartShReadiness(t, run)
	assertLauncherOutputLine(t, run, fmt.Sprintf("Backend:  http://localhost:%d", launcherBackendPort))
	assertLauncherOutputLine(t, run, "Config:   "+configPath)
	assertLauncherBootstrapConfig(t, configPath)
}

func TestStartShHeadlessPreservesExistingBootstrap(t *testing.T) {
	preflightStartShLauncher(t)

	configPath := filepath.Join(t.TempDir(), "config.json")
	runBackendPrintEffectiveStartupSettings(t, configPath, launcherDatabaseURL)
	before := setStartupBootstrapFileModTime(t, configPath, time.Date(2026, 5, 25, 17, 0, 0, 0, time.UTC))

	run := startShLauncher(t, "headless", configPath, 120*time.Second)

	waitForStartShReadiness(t, run)
	assertLauncherOutputLine(t, run, fmt.Sprintf("Backend:  http://localhost:%d", launcherBackendPort))
	assertLauncherOutputLine(t, run, "Config:   "+configPath)
	assertStartupBootstrapFileStatePreserved(t, configPath, before)
}

func TestStartShEnvironment(t *testing.T) {
	for _, mode := range []string{"headless", "full"} {
		t.Run(mode, func(t *testing.T) {
			cmd := isolatedLauncherCommand(t, mode)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("launcher: %v: %s", err, out)
			}
			for _, marker := range []string{"database-matches", "config-matches"} {
				if !strings.Contains(string(out), marker) {
					t.Errorf("missing %s", marker)
				}
			}
			ports, err := os.ReadFile(filepath.Join(cmd.Dir, "ports"))
			if err != nil || !bytes.Contains(ports, []byte("-tiTCP:25432")) || bytes.Contains(ports, []byte("-tiTCP:15432")) {
				t.Errorf("port checks: %s, err=%v", ports, err)
			}
			if mode == "full" && (!bytes.Contains(out, []byte("frontend: pnpm install")) || !bytes.Contains(out, []byte("frontend: pnpm exec vite"))) {
				t.Errorf("Corepack did not run install and Vite from frontend/")
			}
		})
	}
	t.Run("database name keeps its leading slash in pgx", func(t *testing.T) {
		cmd := isolatedLauncherCommand(t, "headless")
		cmd.Env = append(cmd.Env, "POSTGRES_DB=/postgres", "CHECK_DB_NAME=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("launcher: %v", err)
		}
		_, rest, found := strings.Cut(string(out), "database-location=")
		if !found {
			t.Fatal("missing database location")
		}
		location, _, _ := strings.Cut(rest, "\n")
		cfg, err := pgxpool.ParseConfig("postgres://fixture:fixture@" + location)
		if err != nil {
			t.Fatal("pgx rejected local database location")
		}
		if cfg.ConnConfig.Database != "/postgres" {
			t.Errorf("pgx selected %q instead of /postgres", cfg.ConnConfig.Database)
		}
	})
	t.Run("diagnostic settings stay private to preflight", func(t *testing.T) {
		cmd := isolatedLauncherCommand(t, "headless")
		cmd.Env = append(cmd.Env, "PRISM_PRINT_EFFECTIVE_STARTUP_SETTINGS=1")
		out, err := cmd.CombinedOutput()
		if err != nil || bytes.Contains(out, []byte("postgres://")) || !bytes.Contains(out, []byte("database-matches")) {
			t.Fatalf("backend ran in print-settings mode or exposed a URL: %v", err)
		}
	})
	t.Run("literal UTF-8 and quoted environment values", func(t *testing.T) {
		cmd := isolatedLauncherCommand(t, "headless")
		env := "PRISM_CONFIG_PATH='~/O\\'Neil/config.json'\nPOSTGRES_DB=\"dir\\\\next\"\n"
		if err := os.WriteFile(filepath.Join(cmd.Dir, ".env"), []byte(env), 0o600); err != nil {
			t.Fatal(err)
		}
		cmd.Env = append(cmd.Env, "POSTGRES_USER=用户", "POSTGRES_PASSWORD=fixture", "CHECK_ESCAPES=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("launcher: %v", err)
		}
		for _, marker := range []string{"utf8-matches", "backslash-matches", "apostrophe-matches"} {
			if !bytes.Contains(out, []byte(marker)) {
				t.Errorf("missing %s", marker)
			}
		}
	})
	for _, test := range []struct{ mode, port string }{{"headless", "8000"}, {"full", "5173"}} {
		t.Run("port conflict "+test.mode, func(t *testing.T) {
			cmd := isolatedLauncherCommand(t, test.mode)
			cmd.Env = append(cmd.Env, "PRISM_DATABASE_PORT="+test.port)
			out, err := cmd.CombinedOutput()
			if err == nil || !bytes.Contains(out, []byte("PRISM_DATABASE_PORT")) {
				t.Fatalf("launcher did not reject a port collision: %v", err)
			}
			if _, err := os.Stat(filepath.Join(cmd.Dir, "down")); !os.IsNotExist(err) {
				t.Fatal("port conflict took down Compose")
			}
		})
	}
	t.Run("bootstrap mismatch does not take down Compose", func(t *testing.T) {
		cmd := isolatedLauncherCommand(t, "headless")
		cmd.Env = append(cmd.Env, "PRISM_DATABASE_PORT=15433", "BOOTSTRAP_MISMATCH=1")
		out, err := cmd.CombinedOutput()
		if bytes.Contains(out, []byte("postgres://")) {
			t.Fatal("database mismatch diagnostic exposed a connection URL")
		}
		if err == nil || !bytes.Contains(out, []byte("database.url")) {
			t.Fatalf("expected a database mismatch diagnostic, got %v: %s", err, out)
		}
		if _, err := os.Stat(filepath.Join(cmd.Dir, "down")); !os.IsNotExist(err) {
			t.Fatal("launcher ran compose down on failed preflight")
		}
	})
}

// Run the actual launcher with an isolated PATH: the backend CI job need not
// install Node, and the fixture never uses a developer's Compose project.
func isolatedLauncherCommand(t *testing.T, mode string) *exec.Cmd {
	t.Helper()
	root, bin := t.TempDir(), t.TempDir()
	link := func(source, target string) {
		t.Helper()
		if err := os.Symlink(source, target); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path, contents string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(contents), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	link(filepath.Join(launcherRepoRoot(t), "start.sh"), filepath.Join(root, "start.sh"))
	for _, name := range []string{"bash", "dirname", "env", "cat", "rm", "sleep", "pgrep"} {
		path, err := exec.LookPath(name)
		if err != nil {
			t.Fatal(err)
		}
		link(path, filepath.Join(bin, name))
	}
	for _, dir := range []string{"backend", "frontend"} {
		if err := os.Mkdir(filepath.Join(root, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	env := "PRISM_CONFIG_PATH='~/Prism test/config.json' # local\nPRISM_DATABASE_PORT=\"25432\"  \nPOSTGRES_USER=ignored\nPOSTGRES_PASSWORD='p@ss:/#%'\nPOSTGRES_DB=local-db\n"
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte(env), 0o600); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(bin, "go"), "#!/bin/sh\nexit 0\n")
	write(filepath.Join(bin, "lsof"), "#!/bin/sh\necho \"$1\" >> ports\n")
	write(filepath.Join(bin, "docker"), `#!/bin/sh
case "$*" in
  *"ps -q postgres") echo fixture ;;
  *" down "*) : > down ;;
  inspect*) echo healthy ;;
esac
`)
	write(filepath.Join(root, "backend/prism-backend"), `#!/bin/sh
if [ "$PRISM_PRINT_EFFECTIVE_STARTUP_SETTINGS" = 1 ]; then
    if [ -n "$BOOTSTRAP_MISMATCH" ]; then DATABASE_URL="mismatch"; fi
    printf 'PRISM_CONFIG_PATH=%s\nSERVER_HOST=localhost\nSERVER_PORT=8000\nDATABASE_URL=%s\n' "$PRISM_CONFIG_PATH" "$DATABASE_URL"
elif [ "$CHECK_DB_NAME" = 1 ]; then
    printf 'database-location=%s\n' "${DATABASE_URL#*@}"
elif [ "$CHECK_ESCAPES" = 1 ]; then
    case "$DATABASE_URL" in postgres://%E7%94%A8%E6%88%B7:*) echo utf8-matches ;; esac
    case "$DATABASE_URL" in */dir%5Cnext\?*) echo backslash-matches ;; esac
    [ "$PRISM_CONFIG_PATH" = "$HOME/O'Neil/config.json" ] && echo apostrophe-matches
    exit 0
else
    [ "$DATABASE_URL" = 'postgres://operator:p%40ss%3A%2F%23%25@localhost:25432/local-db?sslmode=disable' ] && echo database-matches
    [ "$PRISM_CONFIG_PATH" = "$HOME/Prism test/config.json" ] && echo config-matches
fi
`)
	write(filepath.Join(bin, "corepack"), `#!/bin/sh
case "$PWD" in */frontend) echo "frontend: $*" ;; esac
`)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, "./start.sh", mode)
	cmd.Dir = root
	cmd.Env = []string{"PATH=" + bin, "PRISM_DATABASE_COMPOSE_PROJECT=isolated", "POSTGRES_USER=operator"}
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "HOME=") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	return cmd
}

type startShLauncherRun struct {
	ctx            context.Context
	cancel         context.CancelFunc
	command        *exec.Cmd
	output         *lockedLauncherOutput
	done           chan struct{}
	waitErr        error
	waitErrMu      sync.Mutex
	repoRoot       string
	composeProject string
	configPath     string
	launcherLock   *launcherFileLock
}

type launcherFileLock struct {
	file *os.File
	path string
}

type lockedLauncherOutput struct {
	mu     sync.Mutex
	buffer bytes.Buffer
}

func (o *lockedLauncherOutput) Write(data []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.buffer.Write(data)
}

func (o *lockedLauncherOutput) String() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.buffer.String()
}

func preflightStartShLauncher(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skipf("start.sh launcher tests require Unix process-group cleanup, got runtime.GOOS=%s", runtime.GOOS)
	}

	repoRoot := launcherRepoRoot(t)
	startShPath := filepath.Join(repoRoot, "start.sh")
	info, err := os.Stat(startShPath)
	if err != nil {
		t.Skipf("start.sh launcher preflight cannot stat %s: %v", startShPath, err)
	}
	if info.Mode()&0o111 == 0 {
		t.Skipf("start.sh launcher preflight requires executable %s", startShPath)
	}

	preflightLauncherCommand(t, "bash")
	preflightLauncherCommand(t, "go")
	preflightLauncherCommand(t, "docker")
	preflightDockerDaemon(t)
	preflightDockerCompose(t)
	// headless starts no Vite and must not touch the frontend port, so it does
	// not require one to be free either.
	for _, port := range []int{launcherBackendPort, launcherDatabasePort} {
		preflightLauncherPort(t, port)
	}
}

func preflightLauncherCommand(t *testing.T, name string) {
	t.Helper()
	if _, err := exec.LookPath(name); err != nil {
		t.Skipf("start.sh launcher preflight missing %q: %v", name, err)
	}
}

func preflightDockerDaemon(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	command := exec.CommandContext(ctx, "docker", "info", "--format", "{{.ServerVersion}}")
	output, err := command.CombinedOutput()
	if ctx.Err() != nil {
		t.Skipf("start.sh launcher preflight timed out checking docker daemon: %v", ctx.Err())
	}
	if err != nil {
		t.Skipf("start.sh launcher preflight cannot reach docker daemon: %v: %s", err, strings.TrimSpace(string(output)))
	}
}

func preflightDockerCompose(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	command := exec.CommandContext(ctx, "docker", "compose", "version")
	output, err := command.CombinedOutput()
	if ctx.Err() != nil {
		t.Skipf("start.sh launcher preflight timed out checking docker compose: %v", ctx.Err())
	}
	if err != nil {
		t.Skipf("start.sh launcher preflight cannot run docker compose: %v: %s", err, strings.TrimSpace(string(output)))
	}
}

func preflightLauncherPort(t *testing.T, port int) {
	t.Helper()
	// start.sh refuses any listener on the port. On macOS a wildcard bind still
	// succeeds beside a listener bound only to loopback, so check both.
	for _, address := range []string{fmt.Sprintf(":%d", port), fmt.Sprintf("127.0.0.1:%d", port)} {
		listener, err := net.Listen("tcp4", address)
		if err != nil {
			t.Skipf("start.sh launcher preflight requires local port %d to be available: %v", port, err)
		}
		if err := listener.Close(); err != nil {
			t.Skipf("start.sh launcher preflight could not release local port %d: %v", port, err)
		}
	}
}

func startShLauncher(t *testing.T, mode, configPath string, timeout time.Duration) *startShLauncherRun {
	t.Helper()

	repoRoot := launcherRepoRoot(t)
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	output := &lockedLauncherOutput{}
	command := exec.CommandContext(ctx, "./start.sh", mode)
	command.Dir = repoRoot
	command.Stdout = output
	command.Stderr = output
	configureTestChildProcess(command)
	command.WaitDelay = 10 * time.Second
	command.Cancel = func() error {
		return signalLauncherProcess(command, syscall.SIGTERM)
	}

	run := &startShLauncherRun{
		ctx:            ctx,
		cancel:         cancel,
		command:        command,
		output:         output,
		done:           make(chan struct{}),
		repoRoot:       repoRoot,
		composeProject: launcherComposeProjectName(t),
		configPath:     configPath,
	}
	run.launcherLock = acquireLauncherFileLock(t)
	command.Env = append(os.Environ(),
		"PRISM_CONFIG_PATH="+configPath,
		"PRISM_DATABASE_COMPOSE_PROJECT="+run.composeProject,
		fmt.Sprintf("PRISM_DATABASE_PORT=%d", launcherDatabasePort),
		"POSTGRES_USER=prism", "POSTGRES_PASSWORD=prism", "POSTGRES_DB=prism",
	)
	if err := command.Start(); err != nil {
		cancel()
		run.launcherLock.release(t)
		t.Fatalf("start ./start.sh %s: %v\n%s", mode, err, output.String())
	}

	go func() {
		err := command.Wait()
		run.waitErrMu.Lock()
		run.waitErr = err
		run.waitErrMu.Unlock()
		close(run.done)
	}()

	t.Cleanup(func() {
		run.cleanup(t)
	})

	return run
}

func (r *startShLauncherRun) cleanup(t *testing.T) {
	t.Helper()
	if r.command.Process != nil {
		if exited, _ := r.exited(); !exited {
			if err := signalLauncherProcess(r.command, syscall.SIGTERM); err != nil && !errors.Is(err, os.ErrProcessDone) {
				t.Logf("send SIGTERM to start.sh process: %v", err)
			}
			if !r.waitForExit(5 * time.Second) {
				if err := signalLauncherProcess(r.command, syscall.SIGKILL); err != nil && !errors.Is(err, os.ErrProcessDone) {
					t.Logf("send SIGKILL to start.sh process: %v", err)
				}
				if !r.waitForExit(10 * time.Second) {
					t.Logf("start.sh process did not exit after SIGKILL")
				}
			}
		}
	}
	r.cancel()
	r.composeDown(t)
	if r.launcherLock != nil {
		r.launcherLock.release(t)
	}
}

func (r *startShLauncherRun) composeDown(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	command := exec.CommandContext(ctx, "docker", "compose", "--project-name", r.composeProject, "down", "--remove-orphans", "--volumes")
	command.Dir = r.repoRoot
	output, err := command.CombinedOutput()
	if err != nil {
		t.Logf("docker compose cleanup for project %s failed: %v\n%s", r.composeProject, err, strings.TrimSpace(string(output)))
	}
}

func acquireLauncherFileLock(t *testing.T) *launcherFileLock {
	t.Helper()
	path := filepath.Join(os.TempDir(), "prism-start-sh-launcher.lock")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatalf("open start.sh launcher lock %s: %v", path, err)
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX); err != nil {
		_ = file.Close()
		t.Fatalf("acquire exclusive start.sh launcher lock %s: %v", path, err)
	}
	return &launcherFileLock{file: file, path: path}
}

func (l *launcherFileLock) release(t *testing.T) {
	t.Helper()
	if err := syscall.Flock(int(l.file.Fd()), syscall.LOCK_UN); err != nil {
		t.Logf("release start.sh launcher lock %s: %v", l.path, err)
	}
	if err := l.file.Close(); err != nil {
		t.Logf("close start.sh launcher lock %s: %v", l.path, err)
	}
}

func (r *startShLauncherRun) waitForExit(timeout time.Duration) bool {
	select {
	case <-r.done:
		return true
	case <-time.After(timeout):
		return false
	}
}

func (r *startShLauncherRun) exited() (bool, error) {
	select {
	case <-r.done:
		r.waitErrMu.Lock()
		defer r.waitErrMu.Unlock()
		return true, r.waitErr
	default:
		return false, nil
	}
}

func signalLauncherProcess(command *exec.Cmd, signal syscall.Signal) error {
	return signalTestChildProcess(command, signal)
}

func waitForStartShReadiness(t *testing.T, run *startShLauncherRun) {
	t.Helper()
	client := &http.Client{Timeout: 2 * time.Second}
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	var backendHealthDetail string
	for {
		if exited, err := run.exited(); exited {
			t.Fatalf("./start.sh exited before readiness: %v\n%s", err, run.output.String())
		}

		output := run.output.String()
		backendOutputReady := strings.Contains(output, fmt.Sprintf("Backend:  http://localhost:%d\n", launcherBackendPort))
		configOutputReady := strings.Contains(output, "Config:   "+run.configPath+"\n")
		configFileReady := launcherFileExists(run.configPath)
		backendHealthReady, detail := launcherHealthOK(client, fmt.Sprintf("http://127.0.0.1:%d/health", launcherBackendPort))
		backendHealthDetail = detail

		if backendOutputReady && configOutputReady && configFileReady && backendHealthReady {
			return
		}

		select {
		case <-run.ctx.Done():
			t.Fatalf(
				"./start.sh did not become ready: %v\nbackend health: %s\noutput:\n%s",
				run.ctx.Err(),
				backendHealthDetail,
				output,
			)
		case <-ticker.C:
		}
	}
}

func launcherHealthOK(client *http.Client, url string) (bool, string) {
	response, err := client.Get(url)
	if err != nil {
		return false, err.Error()
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return false, response.Status
	}

	var payload struct {
		Status    string `json:"status"`
		Liveness  string `json:"liveness"`
		Readiness string `json:"readiness"`
		Startup   string `json:"startup"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return false, err.Error()
	}
	if payload.Status != "ok" || payload.Liveness != "ok" || payload.Readiness != "ready" || payload.Startup != "complete" {
		return false, fmt.Sprintf("unexpected health payload %+v", payload)
	}
	return true, "ok"
}

func launcherFileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func assertLauncherOutputLine(t *testing.T, run *startShLauncherRun, line string) {
	t.Helper()
	output := run.output.String()
	if !strings.Contains(output, line+"\n") {
		t.Fatalf("expected launcher output line %q, got:\n%s", line, output)
	}
}

func assertLauncherBootstrapConfig(t *testing.T, configPath string) {
	t.Helper()
	raw, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read launcher bootstrap config %q: %v", configPath, err)
	}
	var payload struct {
		Server struct {
			Host string `json:"host"`
			Port int    `json:"port"`
		} `json:"server"`
		Database struct {
			URL string `json:"url"`
		} `json:"database"`
		Runtime struct {
			SideEffects struct {
				AttemptTimeout string `json:"attemptTimeout"`
			} `json:"sideEffects"`
		} `json:"runtime"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("decode launcher bootstrap config %q: %v", configPath, err)
	}
	if payload.Server.Host != "0.0.0.0" || payload.Server.Port != launcherBackendPort {
		t.Fatalf("expected launcher bootstrap server 0.0.0.0:%d, got %+v", launcherBackendPort, payload.Server)
	}
	if payload.Database.URL != launcherDatabaseURL {
		t.Fatal("launcher bootstrap database URL differs from the disposable Compose database")
	}
	if strings.Contains(string(raw), `"transport"`) {
		t.Fatal("expected launcher bootstrap to omit the removed runtime.transport section")
	}
	if payload.Runtime.SideEffects.AttemptTimeout == "" {
		t.Fatal("expected launcher bootstrap to include sideEffects.attemptTimeout")
	}
}

func launcherRepoRoot(t *testing.T) string {
	t.Helper()
	packageDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("resolve integration package directory: %v", err)
	}
	return filepath.Clean(filepath.Join(packageDir, "..", "..", ".."))
}

func launcherComposeProjectName(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("%s-launcher-%d-%s", containername.Prefix(), os.Getpid(), sanitizeLauncherProjectPart(t.Name()))
}

func sanitizeLauncherProjectPart(name string) string {
	var builder strings.Builder
	lastUnderscore := false
	for _, character := range strings.ToLower(name) {
		if character >= 'a' && character <= 'z' || character >= '0' && character <= '9' {
			builder.WriteRune(character)
			lastUnderscore = false
			continue
		}
		if !lastUnderscore {
			builder.WriteByte('_')
			lastUnderscore = true
		}
	}

	part := strings.Trim(builder.String(), "_")
	if part == "" {
		return "test"
	}
	return part
}
