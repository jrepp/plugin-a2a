package main

import (
	"encoding/json"
	"fmt"
)

type AgentCard struct {
	ProtocolVersion string            `json:"protocol_version,omitempty"`
	Name            string            `json:"name"`
	Description     string            `json:"description"`
	Provider        AgentProvider      `json:"provider"`
	Version         string            `json:"version"`
	Documentation   string            `json:"documentation_url,omitempty"`
	Capabilities    AgentCapabilities `json:"capabilities"`
	DefaultInputs   []string          `json:"default_input_modes"`
	DefaultOutputs  []string          `json:"default_output_modes"`
	Skills          []AgentSkill      `json:"skills"`
	IconURL         string            `json:"icon_url,omitempty"`
}

type AgentProvider struct {
	URL          string `json:"url"`
	Organization string `json:"organization"`
}

type AgentCapabilities struct {
	Streaming              bool `json:"streaming,omitempty"`
	PushNotifications      bool `json:"push_notifications,omitempty"`
	StateTransitionHistory bool `json:"state_transition_history,omitempty"`
}

type AgentSkill struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
	Examples    []string `json:"examples,omitempty"`
	InputModes  []string `json:"input_modes,omitempty"`
	OutputModes []string `json:"output_modes,omitempty"`
}

type Agent struct {
	Card AgentCard
}

func main() {
	agents := buildAgents()

	fmt.Printf("Running %d in-process A2A demo agents...\n\n", len(agents))

	for i, agent := range agents {
		data, err := json.MarshalIndent(agent.Card, "", "  ")
		if err != nil {
			panic(err)
		}

		fmt.Printf("Agent %d card:\n%s\n\n", i+1, data)
	}
}

func buildAgents() []Agent {
	return []Agent{
		{Card: recipeAgentCard()},
		{Card: travelAgentCard()},
		{Card: logAgentCard()},
	}
}

func recipeAgentCard() AgentCard {
	return AgentCard{
		ProtocolVersion: "1.0",
		Name:            "Recipe Agent",
		Description:     "Suggests recipes and adjusts them to dietary needs.",
		Provider: AgentProvider{
			URL:          "https://example.com/food-lab",
			Organization: "Food Lab",
		},
		Version:       "0.1.0",
		Documentation: "https://example.com/food-lab/recipe-agent",
		Capabilities: AgentCapabilities{
			Streaming:              true,
			PushNotifications:      false,
			StateTransitionHistory: true,
		},
		DefaultInputs:  []string{"text/plain"},
		DefaultOutputs: []string{"text/plain", "application/json"},
		Skills: []AgentSkill{
			{
				ID:          "meal-planning",
				Name:        "Meal planning",
				Description: "Builds a weekly plan with grocery list.",
				Tags:        []string{"recipes", "planning", "nutrition"},
				Examples:    []string{"Plan 5 dinners under 30 minutes."},
			},
			{
				ID:          "dietary-swap",
				Name:        "Dietary swaps",
				Description: "Adapts recipes for allergies and preferences.",
				Tags:        []string{"substitutions", "allergies"},
			},
		},
		IconURL: "https://example.com/food-lab/icons/recipe-agent.png",
	}
}

func travelAgentCard() AgentCard {
	return AgentCard{
		ProtocolVersion: "1.0",
		Name:            "Travel Planner",
		Description:     "Builds multi-city itineraries with budgets.",
		Provider: AgentProvider{
			URL:          "https://example.com/atlas",
			Organization: "Atlas Labs",
		},
		Version:       "0.1.0",
		Documentation: "https://example.com/atlas/travel-planner",
		Capabilities: AgentCapabilities{
			Streaming:              true,
			PushNotifications:      true,
			StateTransitionHistory: false,
		},
		DefaultInputs:  []string{"text/plain"},
		DefaultOutputs: []string{"text/plain", "application/json"},
		Skills: []AgentSkill{
			{
				ID:          "itinerary-builder",
				Name:        "Itinerary builder",
				Description: "Creates day-by-day plans with transit options.",
				Tags:        []string{"travel", "itinerary", "budget"},
				Examples:    []string{"Plan 3 days in Kyoto under $500."},
			},
			{
				ID:          "packing-list",
				Name:        "Packing list",
				Description: "Generates packing lists per destination and season.",
				Tags:        []string{"travel", "packing"},
			},
		},
		IconURL: "https://example.com/atlas/icons/travel-planner.png",
	}
}

func logAgentCard() AgentCard {
	return AgentCard{
		ProtocolVersion: "1.0",
		Name:            "Log Analyzer",
		Description:     "Summarizes logs and flags anomalies.",
		Provider: AgentProvider{
			URL:          "https://example.com/ops",
			Organization: "Ops Forge",
		},
		Version:       "0.1.0",
		Documentation: "https://example.com/ops/log-analyzer",
		Capabilities: AgentCapabilities{
			Streaming:              false,
			PushNotifications:      false,
			StateTransitionHistory: true,
		},
		DefaultInputs:  []string{"text/plain", "application/json"},
		DefaultOutputs: []string{"text/plain"},
		Skills: []AgentSkill{
			{
				ID:          "anomaly-detection",
				Name:        "Anomaly detection",
				Description: "Flags outliers and error spikes.",
				Tags:        []string{"logs", "anomaly", "ops"},
				Examples:    []string{"Find error bursts in this log batch."},
			},
			{
				ID:          "root-cause-hints",
				Name:        "Root cause hints",
				Description: "Suggests likely causes from known patterns.",
				Tags:        []string{"debugging", "triage"},
			},
		},
		IconURL: "https://example.com/ops/icons/log-analyzer.png",
	}
}
