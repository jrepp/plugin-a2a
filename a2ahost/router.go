package a2ahost

import (
	"net"
	"net/http"
	"strings"
)

const (
	// HeaderAgentID allows callers to select an agent explicitly.
	HeaderAgentID = "x-a2a-agent-id"
	// PathPrefix is the base path used for agent-specific routing.
	PathPrefix = "/agents/"
)

// AgentRouter extracts agent IDs from path, subdomain, or headers and injects them into context.
type AgentRouter struct {
	DefaultAgent string
	Next         http.Handler
	BaseDomain   string
}

// ServeHTTP routes the request and forwards it to the underlying handler.
func (r *AgentRouter) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	agentID, newPath := r.selectAgent(req)
	if agentID != "" {
		req = req.WithContext(WithAgentID(req.Context(), agentID))
	}
	if newPath != "" {
		req.URL.Path = newPath
	}

	if r.Next != nil {
		r.Next.ServeHTTP(w, req)
		return
	}

	w.WriteHeader(http.StatusNotFound)
}

func (r *AgentRouter) selectAgent(req *http.Request) (string, string) {
	if req == nil {
		return r.DefaultAgent, ""
	}

	if headerID := strings.TrimSpace(req.Header.Get(HeaderAgentID)); headerID != "" {
		return headerID, ""
	}

	if strings.HasPrefix(req.URL.Path, PathPrefix) {
		remainder := strings.TrimPrefix(req.URL.Path, PathPrefix)
		parts := strings.SplitN(remainder, "/", 2)
		if len(parts) > 0 && parts[0] != "" {
			agentID := parts[0]
			if len(parts) == 1 {
				return agentID, "/"
			}
			return agentID, "/" + parts[1]
		}
	}

	if hostID := r.subdomainAgent(req); hostID != "" {
		return hostID, ""
	}

	return r.DefaultAgent, ""
}

func (r *AgentRouter) subdomainAgent(req *http.Request) string {
	host := req.Host
	if host == "" {
		return ""
	}

	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}

	host = strings.TrimSuffix(host, ".")
	if r.BaseDomain == "" {
		parts := strings.Split(host, ".")
		if len(parts) < 3 {
			return ""
		}
		return parts[0]
	}

	if strings.HasSuffix(host, r.BaseDomain) {
		prefix := strings.TrimSuffix(host, r.BaseDomain)
		prefix = strings.TrimSuffix(prefix, ".")
		if prefix == "" || strings.Contains(prefix, ".") {
			return ""
		}
		return prefix
	}

	return ""
}
