package server

import (
	"fmt"
	"strings"
	"sync"

	"github.com/include9it/Smart-MCP/internal/bridge"
	"github.com/include9it/Smart-MCP/internal/chronicle"
	"github.com/include9it/Smart-MCP/internal/store"
)

// MCPController coordinates the Smart Tool Store, per-agent ToolBaskets, legacy Bridges, and Chronicle.
type MCPController struct {
	mu      sync.RWMutex
	Store   *store.SmartToolStore
	Ledger  *chronicle.Ledger
	bridges map[string]*bridge.StdioBridge
	baskets map[string]*store.ToolBasket
}

func NewController(ledger *chronicle.Ledger) *MCPController {
	if ledger == nil {
		ledger = chronicle.NewLedger("")
	}
	return &MCPController{
		Store:   store.NewSmartToolStore(),
		Ledger:  ledger,
		bridges: make(map[string]*bridge.StdioBridge),
		baskets: make(map[string]*store.ToolBasket),
	}
}

func (c *MCPController) RegisterStdioServer(serverID, command string, tools []store.ToolDescriptor) {
	c.mu.Lock()
	c.bridges[serverID] = bridge.NewStdioBridge(serverID, command, c.Ledger)
	c.mu.Unlock()

	for _, t := range tools {
		if t.ServerID == "" {
			t.ServerID = serverID
		}
		c.Store.Register(t)
	}
}

func (c *MCPController) ServerIDs() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	ids := make([]string, 0, len(c.bridges))
	for id := range c.bridges {
		ids = append(ids, id)
	}
	return ids
}

func (c *MCPController) GetBasket(agentID string) *store.ToolBasket {
	if agentID == "" {
		agentID = "default"
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	b, ok := c.baskets[agentID]
	if !ok {
		b = store.NewToolBasket(agentID)
		c.baskets[agentID] = b
	}
	return b
}

func (c *MCPController) ActiveBasketsCount() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.baskets)
}

func (c *MCPController) BrowseStore(query, domain string, limit int) []store.ToolDescriptor {
	return c.Store.Discover(query, domain, limit)
}

func (c *MCPController) PickIntoBasket(agentID string, toolNames []string) []store.ToolDescriptor {
	basket := c.GetBasket(agentID)
	added := make([]store.ToolDescriptor, 0, len(toolNames))
	for _, name := range toolNames {
		if tool, ok := c.Store.Get(name); ok {
			basket.Add(tool)
			added = append(added, tool)
		}
	}
	return added
}

func (c *MCPController) CallFromBasket(agentID, toolName string, arguments map[string]any) map[string]any {
	basket := c.GetBasket(agentID)
	if !basket.Has(toolName) {
		return map[string]any{
			"error": map[string]any{
				"code":    -32001,
				"message": fmt.Sprintf("Tool '%s' is not in agent '%s' basket. Browse Smart Store and add it first.", toolName, agentID),
			},
		}
	}

	serverID := ""
	bareName := toolName
	if idx := strings.Index(toolName, "__"); idx != -1 {
		serverID = toolName[:idx]
		bareName = toolName[idx+2:]
	}

	c.mu.RLock()
	br, ok := c.bridges[serverID]
	c.mu.RUnlock()
	if !ok {
		return map[string]any{
			"error": map[string]any{
				"code":    -32601,
				"message": fmt.Sprintf("Upstream server '%s' not found", serverID),
			},
		}
	}

	req := map[string]any{
		"jsonrpc": "2.0",
		"id":      "call-" + bareName,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      bareName,
			"arguments": arguments,
		},
	}
	resp, err := br.SendRPC(req)
	if err != nil {
		return map[string]any{
			"error": map[string]any{
				"code":    -32000,
				"message": err.Error(),
			},
		}
	}
	return resp
}

func (c *MCPController) Shutdown() {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, br := range c.bridges {
		br.Stop()
	}
}
