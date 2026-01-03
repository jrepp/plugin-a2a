package main

import "testing"

func TestBuildAgents(t *testing.T) {
	agents := buildAgents()

	if len(agents) != 3 {
		t.Fatalf("expected 3 agents, got %d", len(agents))
	}

	names := map[string]bool{}
	for _, agent := range agents {
		if agent.Card.Name == "" {
			t.Fatal("agent card name must be set")
		}
		names[agent.Card.Name] = true
	}

	wanted := []string{"Recipe Agent", "Travel Planner", "Log Analyzer"}
	for _, name := range wanted {
		if !names[name] {
			t.Fatalf("missing agent card: %s", name)
		}
	}
}
