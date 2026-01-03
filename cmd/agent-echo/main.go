package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/a2aproject/a2a-go/a2a"
	"github.com/a2aproject/a2a-go/a2agrpc"
	"github.com/a2aproject/a2a-go/a2asrv"
	"github.com/a2aproject/a2a-go/a2asrv/eventqueue"
	"google.golang.org/grpc"
)

const (
	envReattachFile = "A2A_REATTACH_FILE"
	envAgentID      = "A2A_AGENT_ID"
)

type echoExecutor struct{}

func (e *echoExecutor) Execute(ctx context.Context, reqCtx *a2asrv.RequestContext, queue eventqueue.Queue) error {
	if reqCtx == nil || reqCtx.Message == nil {
		return fmt.Errorf("missing request message")
	}

	if reqCtx.StoredTask == nil {
		event := a2a.NewStatusUpdateEvent(reqCtx, a2a.TaskStateSubmitted, nil)
		if err := queue.Write(ctx, event); err != nil {
			return err
		}
	}

	if err := queue.Write(ctx, a2a.NewStatusUpdateEvent(reqCtx, a2a.TaskStateWorking, nil)); err != nil {
		return err
	}

	text := "Echo: "
	if len(reqCtx.Message.Parts) > 0 {
		if part, ok := reqCtx.Message.Parts[0].(a2a.TextPart); ok {
			text += part.Text
		} else {
			text += "(non-text input)"
		}
	}

	artifact := a2a.NewArtifactEvent(reqCtx, a2a.TextPart{Text: text})
	artifact.LastChunk = true
	if err := queue.Write(ctx, artifact); err != nil {
		return err
	}

	final := a2a.NewStatusUpdateEvent(reqCtx, a2a.TaskStateCompleted, nil)
	final.Final = true
	return queue.Write(ctx, final)
}

func (e *echoExecutor) Cancel(ctx context.Context, reqCtx *a2asrv.RequestContext, queue eventqueue.Queue) error {
	final := a2a.NewStatusUpdateEvent(reqCtx, a2a.TaskStateCanceled, nil)
	final.Final = true
	return queue.Write(ctx, final)
}

func main() {
	name := flag.String("name", "Echo Agent", "agent display name")
	flag.Parse()

	agentID := os.Getenv(envAgentID)
	if agentID == "" {
		agentID = "echo"
	}

	reattachFile := os.Getenv(envReattachFile)
	if reattachFile == "" {
		log.Fatalf("%s is not set", envReattachFile)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	addr := listener.Addr().String()
	card := &a2a.AgentCard{
		Name:               *name,
		Description:        "Echoes back a short response.",
		URL:                addr,
		PreferredTransport: a2a.TransportProtocolGRPC,
		ProtocolVersion:    "1.0",
		Version:            "0.1.0",
		Provider: &a2a.AgentProvider{
			Org: "Plugin A2A",
			URL: "https://example.com/plugin-a2a",
		},
		Capabilities:       a2a.AgentCapabilities{Streaming: true},
		DefaultInputModes:  []string{"text/plain"},
		DefaultOutputModes: []string{"text/plain"},
		Skills: []a2a.AgentSkill{
			{
				ID:          "echo",
				Name:        "Echo",
				Description: "Returns a short echo response.",
				Tags:        []string{"echo", "demo"},
				Examples:    []string{"Hello"},
			},
		},
	}

	handler := a2asrv.NewHandler(&echoExecutor{}, a2asrv.WithExtendedAgentCard(card))
	grpcHandler := a2agrpc.NewHandler(handler)
	server := grpc.NewServer()
	grpcHandler.RegisterWith(server)

	if err := writeReattachFile(reattachFile, agentID, addr); err != nil {
		log.Fatalf("failed to write reattach config: %v", err)
	}

	go func() {
		if err := server.Serve(listener); err != nil {
			log.Fatalf("gRPC server failed: %v", err)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	server.GracefulStop()
}

func writeReattachFile(path, agentID, addr string) error {
	payload := map[string]any{
		"protocol": "grpc",
		"pid":      os.Getpid(),
		"agent_id": agentID,
		"addr": map[string]string{
			"network": "tcp",
			"string":  addr,
		},
	}

	bytes, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, bytes, 0o644)
}
