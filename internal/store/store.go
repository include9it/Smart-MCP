package store

import (
	"regexp"
	"sort"
	"strings"
	"sync"
)

// ToolDescriptor represents a single MCP tool indexed on the Smart Warehouse shelf.
type ToolDescriptor struct {
	Name        string         `json:"name"`
	ServerID    string         `json:"server_id"`
	Description string         `json:"description"`
	Domains     []string       `json:"domains,omitempty"`
	Tags        []string       `json:"tags,omitempty"`
	InputSchema map[string]any `json:"inputSchema,omitempty"`
}

// MCPSchema returns the clean MCP-compatible schema payload for LLM tool definitions.
func (t ToolDescriptor) MCPSchema() map[string]any {
	schema := t.InputSchema
	if len(schema) == 0 {
		schema = map[string]any{"type": "object", "properties": map[string]any{}}
	}
	return map[string]any{
		"name":        t.Name,
		"description": t.Description,
		"inputSchema": schema,
	}
}

// ToolBasket is an isolated per-agent working basket of pinned tools.
type ToolBasket struct {
	mu      sync.RWMutex
	AgentID string
	items   map[string]ToolDescriptor
}

func NewToolBasket(agentID string) *ToolBasket {
	return &ToolBasket{
		AgentID: agentID,
		items:   make(map[string]ToolDescriptor),
	}
}

func (b *ToolBasket) Add(tool ToolDescriptor) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.items[tool.Name] = tool
}

func (b *ToolBasket) Remove(name string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.items[name]; ok {
		delete(b.items, name)
		return true
	}
	return false
}

func (b *ToolBasket) Has(name string) bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	_, ok := b.items[name]
	return ok
}

func (b *ToolBasket) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.items = make(map[string]ToolDescriptor)
}

func (b *ToolBasket) Len() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.items)
}

func (b *ToolBasket) ActiveSchemas() []map[string]any {
	b.mu.RLock()
	defer b.mu.RUnlock()

	names := make([]string, 0, len(b.items))
	for name := range b.items {
		names = append(names, name)
	}
	sort.Strings(names)

	out := make([]map[string]any, 0, len(names))
	for _, n := range names {
		out = append(out, b.items[n].MCPSchema())
	}
	return out
}

// SmartToolStore filters warehouse tools strictly by domain and task intent to eliminate context noise.
type SmartToolStore struct {
	mu      sync.RWMutex
	catalog map[string]ToolDescriptor
}

var tokenRegex = regexp.MustCompile(`[\p{L}\p{N}_-]+`)

func NewSmartToolStore() *SmartToolStore {
	return &SmartToolStore{
		catalog: make(map[string]ToolDescriptor),
	}
}

func (s *SmartToolStore) Register(tool ToolDescriptor) {
	s.mu.Lock()
	defer s.mu.Unlock()

	normalized := tool
	normalized.Domains = normalizeSlice(tool.Domains)
	normalized.Tags = normalizeSlice(tool.Tags)
	s.catalog[tool.Name] = normalized
}

func (s *SmartToolStore) Get(name string) (ToolDescriptor, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.catalog[name]
	return t, ok
}

func (s *SmartToolStore) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.catalog)
}

func (s *SmartToolStore) Domains() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	seen := make(map[string]struct{})
	for _, t := range s.catalog {
		for _, d := range t.Domains {
			seen[d] = struct{}{}
		}
	}
	out := make([]string, 0, len(seen))
	for d := range seen {
		out = append(out, d)
	}
	sort.Strings(out)
	return out
}

// Discover returns only tools matching the target domain and/or query intent keywords.
func (s *SmartToolStore) Discover(query, domain string, limit int) []ToolDescriptor {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if limit <= 0 {
		limit = 10
	}
	targetDomain := strings.ToLower(strings.TrimSpace(domain))
	rawTokens := tokenRegex.FindAllString(strings.ToLower(query), -1)
	tokens := make([]string, 0, len(rawTokens))
	for _, tok := range rawTokens {
		if len([]rune(tok)) >= 2 {
			tokens = append(tokens, tok)
		}
	}

	type scoredTool struct {
		score int
		tool  ToolDescriptor
	}
	matches := make([]scoredTool, 0, len(s.catalog))

	for _, tool := range s.catalog {
		if targetDomain != "" && !contains(tool.Domains, targetDomain) {
			continue
		}
		if len(tokens) == 0 {
			matches = append(matches, scoredTool{score: 1, tool: tool})
			continue
		}

		score := 0
		nameLower := strings.ToLower(tool.Name)
		descLower := strings.ToLower(tool.Description)
		tagsJoined := strings.Join(append(append([]string{}, tool.Tags...), tool.Domains...), " ")

		for _, tok := range tokens {
			if contains(tool.Domains, tok) || contains(tool.Tags, tok) {
				score += 5
			}
			if strings.Contains(nameLower, tok) {
				score += 3
			}
			if strings.Contains(descLower, tok) || strings.Contains(tagsJoined, tok) {
				score += 2
			}
		}
		if score > 0 {
			matches = append(matches, scoredTool{score: score, tool: tool})
		}
	}

	sort.Slice(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score > matches[j].score
		}
		return matches[i].tool.Name < matches[j].tool.Name
	})

	if len(matches) > limit {
		matches = matches[:limit]
	}
	out := make([]ToolDescriptor, 0, len(matches))
	for _, m := range matches {
		out = append(out, m.tool)
	}
	return out
}

func normalizeSlice(in []string) []string {
	out := make([]string, 0, len(in))
	for _, v := range in {
		clean := strings.ToLower(strings.TrimSpace(v))
		if clean != "" {
			out = append(out, clean)
		}
	}
	return out
}

func contains(slice []string, target string) bool {
	for _, v := range slice {
		if v == target {
			return true
		}
	}
	return false
}
