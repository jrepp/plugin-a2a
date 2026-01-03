package a2ahost

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// RegistryHandler exposes agent registry endpoints.
func RegistryHandler(registry *Registry) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/agents", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		query := parseSearchQuery(r)
		agents := registry.Search(query)
		cards := make([]any, 0, len(agents))
		for _, agent := range agents {
			cards = append(cards, agent.Card)
		}
		writeJSON(w, cards)
	})

	mux.HandleFunc("/agents/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		id := strings.TrimPrefix(r.URL.Path, "/agents/")
		id = strings.Trim(id, "/")
		if id == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		agent, err := registry.Get(id)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		writeJSON(w, agent.Card)
	})

	return mux
}

func parseSearchQuery(r *http.Request) SearchQuery {
	q := r.URL.Query()

	streaming, hasStreaming := parseBoolParam(q.Get("capability.streaming"))
	push, hasPush := parseBoolParam(q.Get("capability.push_notifications"))

	result := SearchQuery{
		Query:      q.Get("q"),
		Tag:        q.Get("tag"),
		Skill:      q.Get("skill"),
		Provider:   q.Get("provider"),
		InputMode:  q.Get("input_mode"),
		OutputMode: q.Get("output_mode"),
	}
	if hasStreaming {
		result.Streaming = &streaming
	}
	if hasPush {
		result.Push = &push
	}

	return result
}

func parseBoolParam(value string) (bool, bool) {
	if value == "" {
		return false, false
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, false
	}
	return parsed, true
}

func writeJSON(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(payload)
}
