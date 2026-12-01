package server

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// NewHTTPHandler builds the Smart MCP HTTP API mux using Go standard library only.
func NewHTTPHandler(ctrl *MCPController) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status":         "ok",
			"service":        "smart-mcp",
			"servers":        ctrl.ServerIDs(),
			"catalog_tools":  ctrl.Store.Len(),
			"active_baskets": ctrl.ActiveBasketsCount(),
		})
	})

	mux.HandleFunc("/store/browse", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		domain := r.URL.Query().Get("domain")
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit <= 0 {
			limit = 10
		}
		tools := ctrl.BrowseStore(q, domain, limit)
		writeJSON(w, http.StatusOK, map[string]any{
			"status":  "ok",
			"count":   len(tools),
			"domains": ctrl.Store.Domains(),
			"tools":   tools,
		})
	})

	mux.HandleFunc("/basket", func(w http.ResponseWriter, r *http.Request) {
		agentID := r.URL.Query().Get("agent_id")
		if agentID == "" {
			agentID = "default"
		}
		basket := ctrl.GetBasket(agentID)
		writeJSON(w, http.StatusOK, map[string]any{
			"status":   "ok",
			"agent_id": agentID,
			"count":    basket.Len(),
			"tools":    basket.ActiveSchemas(),
		})
	})

	mux.HandleFunc("/basket/add", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST required"})
			return
		}
		var body struct {
			AgentID string   `json:"agent_id"`
			Tools   []string `json:"tools"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid JSON"})
			return
		}
		if body.AgentID == "" {
			body.AgentID = "default"
		}
		added := ctrl.PickIntoBasket(body.AgentID, body.Tools)
		names := make([]string, 0, len(added))
		for _, t := range added {
			names = append(names, t.Name)
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"status":      "ok",
			"agent_id":    body.AgentID,
			"added":       names,
			"basket_size": ctrl.GetBasket(body.AgentID).Len(),
		})
	})

	mux.HandleFunc("/basket/clear", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST required"})
			return
		}
		var body struct {
			AgentID string `json:"agent_id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.AgentID == "" {
			body.AgentID = "default"
		}
		ctrl.GetBasket(body.AgentID).Clear()
		writeJSON(w, http.StatusOK, map[string]any{
			"status":      "ok",
			"agent_id":    body.AgentID,
			"basket_size": 0,
		})
	})

	mux.HandleFunc("/basket/call", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST required"})
			return
		}
		var body struct {
			AgentID   string         `json:"agent_id"`
			Tool      string         `json:"tool"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid JSON"})
			return
		}
		if body.AgentID == "" {
			body.AgentID = "default"
		}
		res := ctrl.CallFromBasket(body.AgentID, body.Tool, body.Arguments)
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "ok",
			"result": res,
		})
	})

	mux.HandleFunc("/chronicle", func(w http.ResponseWriter, r *http.Request) {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		traces := ctrl.Ledger.Query(r.URL.Query().Get("server_id"), r.URL.Query().Get("method"), limit)
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "ok",
			"count":  len(traces),
			"traces": traces,
		})
	})

	return mux
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(payload)
}
