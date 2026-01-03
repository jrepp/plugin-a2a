package a2ahost

import (
	"context"
	"fmt"
	"iter"

	"github.com/a2aproject/a2a-go/a2a"
	"github.com/a2aproject/a2a-go/a2aclient"
	"github.com/a2aproject/a2a-go/a2asrv"
)

// MultiAgentHandler forwards A2A requests to a selected agent client.
type MultiAgentHandler struct {
	Registry     *Registry
	DefaultAgent string
}

var _ a2asrv.RequestHandler = (*MultiAgentHandler)(nil)

func (h *MultiAgentHandler) OnGetTask(ctx context.Context, query *a2a.TaskQueryParams) (*a2a.Task, error) {
	client, err := h.clientForContext(ctx)
	if err != nil {
		return nil, err
	}
	return client.GetTask(ctx, query)
}

func (h *MultiAgentHandler) OnCancelTask(ctx context.Context, id *a2a.TaskIDParams) (*a2a.Task, error) {
	client, err := h.clientForContext(ctx)
	if err != nil {
		return nil, err
	}
	return client.CancelTask(ctx, id)
}

func (h *MultiAgentHandler) OnSendMessage(ctx context.Context, message *a2a.MessageSendParams) (a2a.SendMessageResult, error) {
	client, err := h.clientForContext(ctx)
	if err != nil {
		return nil, err
	}
	return client.SendMessage(ctx, message)
}

func (h *MultiAgentHandler) OnResubscribeToTask(ctx context.Context, id *a2a.TaskIDParams) iter.Seq2[a2a.Event, error] {
	return func(yield func(a2a.Event, error) bool) {
		client, err := h.clientForContext(ctx)
		if err != nil {
			yield(nil, err)
			return
		}
		for event, err := range client.ResubscribeToTask(ctx, id) {
			if !yield(event, err) {
				return
			}
		}
	}
}

func (h *MultiAgentHandler) OnSendMessageStream(ctx context.Context, message *a2a.MessageSendParams) iter.Seq2[a2a.Event, error] {
	return func(yield func(a2a.Event, error) bool) {
		client, err := h.clientForContext(ctx)
		if err != nil {
			yield(nil, err)
			return
		}
		for event, err := range client.SendStreamingMessage(ctx, message) {
			if !yield(event, err) {
				return
			}
		}
	}
}

func (h *MultiAgentHandler) OnGetTaskPushConfig(ctx context.Context, params *a2a.GetTaskPushConfigParams) (*a2a.TaskPushConfig, error) {
	client, err := h.clientForContext(ctx)
	if err != nil {
		return nil, err
	}
	return client.GetTaskPushConfig(ctx, params)
}

func (h *MultiAgentHandler) OnListTaskPushConfig(ctx context.Context, params *a2a.ListTaskPushConfigParams) ([]*a2a.TaskPushConfig, error) {
	client, err := h.clientForContext(ctx)
	if err != nil {
		return nil, err
	}
	return client.ListTaskPushConfig(ctx, params)
}

func (h *MultiAgentHandler) OnSetTaskPushConfig(ctx context.Context, params *a2a.TaskPushConfig) (*a2a.TaskPushConfig, error) {
	client, err := h.clientForContext(ctx)
	if err != nil {
		return nil, err
	}
	return client.SetTaskPushConfig(ctx, params)
}

func (h *MultiAgentHandler) OnDeleteTaskPushConfig(ctx context.Context, params *a2a.DeleteTaskPushConfigParams) error {
	client, err := h.clientForContext(ctx)
	if err != nil {
		return err
	}
	return client.DeleteTaskPushConfig(ctx, params)
}

func (h *MultiAgentHandler) OnGetExtendedAgentCard(ctx context.Context) (*a2a.AgentCard, error) {
	client, err := h.clientForContext(ctx)
	if err != nil {
		return nil, err
	}
	return client.GetAgentCard(ctx)
}

func (h *MultiAgentHandler) clientForContext(ctx context.Context) (*a2aclient.Client, error) {
	if h.Registry == nil {
		return nil, fmt.Errorf("missing registry")
	}

	agentID, ok := AgentIDFromContext(ctx)
	if !ok || agentID == "" {
		agentID = h.DefaultAgent
	}

	if agentID == "" {
		return nil, fmt.Errorf("agent id not provided")
	}

	agent, err := h.Registry.Get(agentID)
	if err != nil {
		return nil, err
	}
	if agent.Client == nil {
		return nil, fmt.Errorf("agent client unavailable")
	}
	return agent.Client, nil
}
