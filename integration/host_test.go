package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestMultiAgentRoutingRoundTrip(t *testing.T) {
	requireDocker(t)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	t.Cleanup(cancel)

	workDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get cwd: %v", err)
	}

	binDir := t.TempDir()
	hostBin := filepath.Join(binDir, "a2a-host")
	pluginDir := filepath.Join(binDir, "plugins")
	pluginEcho := filepath.Join(pluginDir, "a2a-agent-echo")
	pluginEchoTwo := filepath.Join(pluginDir, "a2a-agent-echo2")

	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatalf("failed to create plugin dir: %v", err)
	}

	buildBinary(t, workDir, hostBin, "./cmd/host")
	buildBinary(t, workDir, pluginEcho, "./cmd/agent-echo")
	if err := copyFile(pluginEcho, pluginEchoTwo); err != nil {
		t.Fatalf("failed to copy second plugin: %v", err)
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "alpine:3.20",
			ExposedPorts: []string{"8080/tcp"},
			Cmd: []string{
				"/app/a2a-host",
				"-http", ":8080",
				"-grpc", ":8081",
				"-default-agent", "echo",
			},
			WorkingDir: "/app",
			Mounts: testcontainers.Mounts(
				testcontainers.BindMount(binDir, "/app"),
			),
			WaitingFor: wait.ForHTTP("/agents").WithPort("8080/tcp"),
		},
		Started: true,
	})
	if err != nil {
		t.Fatalf("failed to start container: %v", err)
	}
	defer func() {
		_ = container.Terminate(context.Background())
	}()

	host, err := container.Host(ctx)
	if err != nil {
		t.Fatalf("failed to get host: %v", err)
	}
	port, err := container.MappedPort(ctx, "8080")
	if err != nil {
		t.Fatalf("failed to get port: %v", err)
	}
	baseURL := "http://" + host + ":" + port.Port()

	assertEchoResponse(t, baseURL+"/agents/echo", "hello from echo")
	assertEchoResponse(t, baseURL+"/", "hello from echo2", func(r *http.Request) {
		r.Header.Set("x-a2a-agent-id", "echo2")
	})

	resp, err := http.Get(baseURL + "/agents")
	if err != nil {
		t.Fatalf("failed to fetch registry: %v", err)
	}
	defer resp.Body.Close()

	var cards []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&cards); err != nil {
		t.Fatalf("failed to decode registry: %v", err)
	}
	if len(cards) < 2 {
		t.Fatalf("expected at least 2 agent cards, got %d", len(cards))
	}
}

func requireDocker(t *testing.T) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	defer func() {
		if r := recover(); r != nil {
			t.Skipf("docker not available: %v", r)
		}
	}()

	_, err := testcontainers.NewDockerClientWithOpts(ctx)
	if err != nil {
		t.Skipf("docker not available: %v", err)
	}
}

func buildBinary(t *testing.T, workDir, output, pkg string) {
	t.Helper()

	cmd := exec.Command("go", "build", "-o", output, pkg)
	cmd.Dir = workDir
	cmd.Env = append(os.Environ(),
		"CGO_ENABLED=0",
		"GOOS=linux",
		"GOARCH="+runtime.GOARCH,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to build %s: %v\n%s", pkg, err, out)
	}
}

func copyFile(src, dst string) error {
	bytes, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, bytes, 0o755)
}

func assertEchoResponse(t *testing.T, url, message string, opts ...func(*http.Request)) {
	t.Helper()

	payload := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "message/send",
		"params": map[string]any{
			"message": map[string]any{
				"messageId": "msg-1",
				"role":      "user",
				"parts": []map[string]any{
					{"kind": "text", "text": message},
				},
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("failed to marshal payload: %v", err)
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("failed to build request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for _, opt := range opts {
		opt(req)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("failed to call %s: %v", url, err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read response body: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(respBytes, &decoded); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !strings.Contains(string(respBytes), message) {
		t.Fatalf("expected response to contain %q, got %s", message, string(respBytes))
	}
}
