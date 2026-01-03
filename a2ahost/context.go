package a2ahost

import "context"

type contextKey string

const agentIDContextKey contextKey = "a2a-agent-id"

// WithAgentID stores the selected agent ID on the context.
func WithAgentID(ctx context.Context, agentID string) context.Context {
	if agentID == "" {
		return ctx
	}
	return context.WithValue(ctx, agentIDContextKey, agentID)
}

// AgentIDFromContext returns the selected agent ID, if any.
func AgentIDFromContext(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	value := ctx.Value(agentIDContextKey)
	if value == nil {
		return "", false
	}
	agentID, ok := value.(string)
	return agentID, ok && agentID != ""
}
