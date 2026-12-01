package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/include9it/Smart-MCP/internal/store"
)

func TestHTTPGatewayStoreAndBasketFlow(t *testing.T) {
	ctrl := NewController(nil)
	ctrl.RegisterStdioServer("dev", "echo ok", []store.ToolDescriptor{
		{
			Name:        "dev__git_status",
			Description: "Inspect git status",
			Domains:     []string{"programming"},
			Tags:        []string{"git", "code"},
		},
	})
	ctrl.RegisterStdioServer("sci", "echo ok", []store.ToolDescriptor{
		{
			Name:        "sci__gravity_sim",
			Description: "Gravity simulator",
			Domains:     []string{"physics"},
			Tags:        []string{"physics"},
		},
	})

	ts := httptest.NewServer(NewHTTPHandler(ctrl))
	defer ts.Close()

	// 1. Health check
	resp, err := http.Get(ts.URL + "/health")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("health check failed: %v", err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["catalog_tools"].(float64) != 2 {
		t.Fatalf("expected 2 catalog tools, got %v", health["catalog_tools"])
	}

	// 2. Browse programming only -> zero physics noise
	resp, err = http.Get(ts.URL + "/store/browse?domain=programming")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("browse failed: %v", err)
	}
	var browse map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&browse)
	resp.Body.Close()
	if browse["count"].(float64) != 1 {
		t.Fatalf("expected 1 programming tool, got %v", browse["count"])
	}

	// 3. Add tool to agent basket
	addPayload := []byte(`{"agent_id":"coder-1","tools":["dev__git_status"]}`)
	resp, err = http.Post(ts.URL+"/basket/add", "application/json", bytes.NewReader(addPayload))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("basket add failed: %v", err)
	}
	var added map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&added)
	resp.Body.Close()
	if added["basket_size"].(float64) != 1 {
		t.Fatalf("expected basket_size 1, got %v", added["basket_size"])
	}

	// 4. Calling unpinned tool is safely rejected
	callPayload := []byte(`{"agent_id":"coder-1","tool":"sci__gravity_sim","arguments":{}}`)
	resp, err = http.Post(ts.URL+"/basket/call", "application/json", bytes.NewReader(callPayload))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("basket call request failed: %v", err)
	}
	var callResp map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&callResp)
	resp.Body.Close()
	resultMap := callResp["result"].(map[string]any)
	errMap := resultMap["error"].(map[string]any)
	if errMap["code"].(float64) != -32001 {
		t.Fatalf("expected -32001 unpinned error, got %v", errMap["code"])
	}
}
