package a2ahost

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/a2aproject/a2a-go/a2a"
	"github.com/a2aproject/a2a-go/a2aclient"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	DefaultDiscoveryTimeout = 10 * time.Second
	DefaultPluginPattern    = "a2a-agent-"
)

type DiscoverConfig struct {
	Dirs           []string
	PatternPrefix  string
	Timeout        time.Duration
	DefaultAgentID string
}

func DiscoverAndStart(ctx context.Context, registry *Registry, config DiscoverConfig) error {
	if registry == nil {
		return errors.New("registry is nil")
	}

	pattern := config.PatternPrefix
	if pattern == "" {
		pattern = DefaultPluginPattern
	}

	timeout := config.Timeout
	if timeout == 0 {
		timeout = DefaultDiscoveryTimeout
	}

	dirs := config.Dirs
	if len(dirs) == 0 {
		dirs = defaultPluginDirs()
	}

	for _, dir := range dirs {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				return nil
			}
			name := d.Name()
			if !strings.HasPrefix(name, pattern) {
				return nil
			}
			if !isExecutable(path) {
				return nil
			}
			agentID := strings.TrimPrefix(name, pattern)
			if agentID == "" {
				agentID = config.DefaultAgentID
			}
			return startAndRegister(ctx, registry, path, agentID, timeout)
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func startAndRegister(ctx context.Context, registry *Registry, path string, agentID string, timeout time.Duration) error {
	proc, err := StartPlugin(ctx, path, nil, nil, agentID, timeout)
	if err != nil {
		return fmt.Errorf("failed to start plugin %s: %w", path, err)
	}

	endpoint, err := proc.Reattach.GRPCEndpoint()
	if err != nil {
		return err
	}

	client, err := a2aclient.NewFromEndpoints(ctx, []a2a.AgentInterface{
		{URL: endpoint, Transport: a2a.TransportProtocolGRPC},
	}, a2aclient.WithGRPCTransport(grpc.WithTransportCredentials(insecure.NewCredentials())))
	if err != nil {
		return fmt.Errorf("failed to connect to plugin %s: %w", path, err)
	}

	card, err := client.GetAgentCard(ctx)
	if err != nil {
		return fmt.Errorf("failed to load agent card from %s: %w", path, err)
	}

	resolvedID := proc.Reattach.AgentID
	if resolvedID == "" {
		resolvedID = agentID
	}
	if resolvedID == "" {
		resolvedID = card.Name
	}

	agent := &Agent{
		ID:       resolvedID,
		Card:     card,
		Client:   client,
		Process:  proc,
		Endpoint: endpoint,
	}

	return registry.Register(agent)
}

func defaultPluginDirs() []string {
	cwd, err := os.Getwd()
	if err != nil {
		return []string{"./plugins"}
	}
	return []string{
		filepath.Join(cwd, "plugins"),
		filepath.Join(os.Getenv("HOME"), ".config", "a2a", "plugins"),
		"/usr/local/lib/a2a/plugins",
	}
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	mode := info.Mode()
	return mode.IsRegular() && mode&0o111 != 0
}
