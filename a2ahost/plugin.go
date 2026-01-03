package a2ahost

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	// EnvReattachFile is where plugins write their reattach config.
	EnvReattachFile = "A2A_REATTACH_FILE"
	// EnvAgentID provides a hint to the plugin about its preferred ID.
	EnvAgentID = "A2A_AGENT_ID"
)

type ReattachConfig struct {
	// Protocol is the transport protocol used by the plugin (grpc by default).
	Protocol string       `json:"protocol"`
	Pid      int          `json:"pid"`
	AgentID  string       `json:"agent_id"`
	Addr     ReattachAddr `json:"addr"`
}

type ReattachAddr struct {
	Network string `json:"network"`
	String  string `json:"string"`
}

type PluginProcess struct {
	Cmd       *exec.Cmd
	Reattach  ReattachConfig
	StartedAt time.Time
}

func StartPlugin(ctx context.Context, path string, args []string, env []string, agentID string, timeout time.Duration) (*PluginProcess, error) {
	relativePath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	tempDir, err := os.MkdirTemp("", "a2a-reattach-")
	if err != nil {
		return nil, err
	}

	reattachFile := filepath.Join(tempDir, "reattach.json")

	cmd := exec.CommandContext(ctx, relativePath, args...)
	cmd.Env = append(os.Environ(), env...)
	cmd.Env = append(cmd.Env, EnvReattachFile+"="+reattachFile)
	if agentID != "" {
		cmd.Env = append(cmd.Env, EnvAgentID+"="+agentID)
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	reattach, err := waitForReattach(ctx, reattachFile, timeout)
	if err != nil {
		return nil, err
	}

	if reattach.AgentID == "" {
		reattach.AgentID = agentID
	}

	return &PluginProcess{
		Cmd:       cmd,
		Reattach:  reattach,
		StartedAt: time.Now(),
	}, nil
}

func waitForReattach(ctx context.Context, path string, timeout time.Duration) (ReattachConfig, error) {
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ReattachConfig{}, ctx.Err()
		case <-deadline.C:
			return ReattachConfig{}, fmt.Errorf("reattach timeout after %s", timeout)
		case <-ticker.C:
			bytes, err := os.ReadFile(path)
			if err != nil {
				if errors.Is(err, os.ErrNotExist) {
					continue
				}
				return ReattachConfig{}, err
			}
			var cfg ReattachConfig
			if err := json.Unmarshal(bytes, &cfg); err != nil {
				return ReattachConfig{}, err
			}
			return cfg, nil
		}
	}
}

func (c ReattachConfig) GRPCEndpoint() (string, error) {
	switch strings.ToLower(c.Protocol) {
	case "grpc", "":
		return endpointFromAddr(c.Addr), nil
	default:
		return "", fmt.Errorf("unsupported protocol %q", c.Protocol)
	}
}

func endpointFromAddr(addr ReattachAddr) string {
	if strings.ToLower(addr.Network) == "unix" {
		return "unix:///" + strings.TrimPrefix(addr.String, "/")
	}
	return addr.String
}
