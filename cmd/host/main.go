package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/a2aproject/a2a-go/a2agrpc"
	"github.com/a2aproject/a2a-go/a2asrv"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"

	"plugin-a2a/a2ahost"
)

type stringSlice []string

func (s *stringSlice) String() string {
	return strings.Join(*s, ",")
}

func (s *stringSlice) Set(value string) error {
	*s = append(*s, value)
	return nil
}

func main() {
	var (
		httpAddr     = flag.String("http", ":8080", "HTTP listen address")
		grpcAddr     = flag.String("grpc", ":8081", "gRPC listen address")
		defaultAgent = flag.String("default-agent", "", "default agent id")
		baseDomain   = flag.String("base-domain", "", "base domain for subdomain routing")
		startupWait  = flag.Duration("startup-timeout", 10*time.Second, "plugin startup timeout")
	)
	var pluginDirs stringSlice
	flag.Var(&pluginDirs, "plugin-dir", "plugin discovery directory (repeatable)")
	flag.Parse()

	ctx := context.Background()
	registry := a2ahost.NewRegistry()

	err := a2ahost.DiscoverAndStart(ctx, registry, a2ahost.DiscoverConfig{
		Dirs:           pluginDirs,
		Timeout:        *startupWait,
		DefaultAgentID: *defaultAgent,
	})
	if err != nil {
		log.Fatalf("plugin discovery failed: %v", err)
	}

	handler := &a2ahost.MultiAgentHandler{Registry: registry, DefaultAgent: *defaultAgent}
	grpcHandler := a2agrpc.NewHandler(handler)

	httpMux := http.NewServeMux()
	registryHandler := a2ahost.RegistryHandler(registry)
	httpMux.HandleFunc("/.well-known/agent-card.json", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if *defaultAgent == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		agent, err := registry.Get(*defaultAgent)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(agent.Card)
	})

	jsonrpcHandler := a2asrv.NewJSONRPCHandler(handler)
	router := &a2ahost.AgentRouter{
		DefaultAgent: *defaultAgent,
		BaseDomain:   *baseDomain,
		Next:         jsonrpcHandler,
	}
	httpMux.Handle("/agents", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			registryHandler.ServeHTTP(w, r)
			return
		}
		router.ServeHTTP(w, r)
	}))
	httpMux.Handle("/agents/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			path := strings.TrimPrefix(r.URL.Path, "/agents/")
			if path == "" || !strings.Contains(path, "/") {
				registryHandler.ServeHTTP(w, r)
				return
			}
		}
		router.ServeHTTP(w, r)
	}))
	// Fallback for any paths not handled by registry.
	httpMux.Handle("/", router)

	server := &http.Server{Addr: *httpAddr, Handler: httpMux}
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(a2ahost.UnaryAgentRoutingInterceptor(*defaultAgent)),
		grpc.StreamInterceptor(a2ahost.StreamAgentRoutingInterceptor(*defaultAgent)),
	)
	grpcHandler.RegisterWith(grpcServer)

	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error {
		log.Printf("HTTP server listening on %s", *httpAddr)
		return server.ListenAndServe()
	})
	group.Go(func() error {
		lis, err := net.Listen("tcp", *grpcAddr)
		if err != nil {
			return err
		}
		log.Printf("gRPC server listening on %s", *grpcAddr)
		return grpcServer.Serve(lis)
	})
	group.Go(func() error {
		<-ctx.Done()
		grpcServer.GracefulStop()
		return server.Shutdown(context.Background())
	})

	if err := group.Wait(); err != nil && !isServerClosed(err) {
		log.Printf("server exited: %v", err)
		os.Exit(1)
	}
}

func isServerClosed(err error) bool {
	return err == http.ErrServerClosed
}
