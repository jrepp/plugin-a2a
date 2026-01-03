package a2ahost

import (
	"errors"
	"sort"
	"strings"
	"sync"

	"github.com/a2aproject/a2a-go/a2a"
	"github.com/a2aproject/a2a-go/a2aclient"
)

var ErrAgentNotFound = errors.New("agent not found")

type Registry struct {
	mu     sync.RWMutex
	agents map[string]*Agent
}

type Agent struct {
	ID       string
	Card     *a2a.AgentCard
	Client   *a2aclient.Client
	Process  *PluginProcess
	Endpoint string
}

func NewRegistry() *Registry {
	return &Registry{agents: map[string]*Agent{}}
}

func (r *Registry) Register(agent *Agent) error {
	if agent == nil || agent.ID == "" {
		return errors.New("invalid agent")
	}
	if agent.Card == nil {
		return errors.New("missing agent card")
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.agents[agent.ID] = agent
	return nil
}

func (r *Registry) Get(id string) (*Agent, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	agent, ok := r.agents[id]
	if !ok {
		return nil, ErrAgentNotFound
	}
	return agent, nil
}

func (r *Registry) List() []*Agent {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]*Agent, 0, len(r.agents))
	for _, agent := range r.agents {
		result = append(result, agent)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

type SearchQuery struct {
	Query      string
	Tag        string
	Skill      string
	Provider   string
	InputMode  string
	OutputMode string
	Streaming  *bool
	Push       *bool
}

func (r *Registry) Search(query SearchQuery) []*Agent {
	agents := r.List()
	result := make([]*Agent, 0, len(agents))
	for _, agent := range agents {
		if !matches(agent.Card, query) {
			continue
		}
		result = append(result, agent)
	}
	return result
}

func matches(card *a2a.AgentCard, query SearchQuery) bool {
	if card == nil {
		return false
	}

	if query.Query != "" {
		q := strings.ToLower(query.Query)
		if !strings.Contains(strings.ToLower(card.Name), q) && !strings.Contains(strings.ToLower(card.Description), q) {
			return false
		}
	}

	if query.Provider != "" {
		provider := strings.ToLower(query.Provider)
		if card.Provider == nil || !strings.Contains(strings.ToLower(card.Provider.Org), provider) {
			return false
		}
	}

	if query.Tag != "" || query.Skill != "" {
		matched := false
		for _, skill := range card.Skills {
			if query.Skill != "" && !strings.Contains(strings.ToLower(skill.Name), strings.ToLower(query.Skill)) {
				continue
			}
			if query.Tag != "" {
				found := false
				for _, tag := range skill.Tags {
					if strings.EqualFold(tag, query.Tag) {
						found = true
						break
					}
				}
				if !found {
					continue
				}
			}
			matched = true
			break
		}
		if !matched {
			return false
		}
	}

	if query.InputMode != "" && !containsInsensitive(card.DefaultInputModes, query.InputMode) {
		return false
	}

	if query.OutputMode != "" && !containsInsensitive(card.DefaultOutputModes, query.OutputMode) {
		return false
	}

	if query.Streaming != nil && card.Capabilities.Streaming != *query.Streaming {
		return false
	}

	if query.Push != nil && card.Capabilities.PushNotifications != *query.Push {
		return false
	}

	return true
}

func containsInsensitive(values []string, needle string) bool {
	for _, value := range values {
		if strings.EqualFold(value, needle) {
			return true
		}
	}
	return false
}
