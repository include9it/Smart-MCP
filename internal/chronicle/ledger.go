package chronicle

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// TraceEvent captures a single MCP protocol call for historical auditing and replay.
type TraceEvent struct {
	TraceID   string         `json:"trace_id"`
	Timestamp string         `json:"timestamp"`
	Direction string         `json:"direction"`
	ServerID  string         `json:"server_id"`
	Method    string         `json:"method"`
	Params    map[string]any `json:"params,omitempty"`
	Result    any            `json:"result,omitempty"`
	Error     any            `json:"error,omitempty"`
	LatencyMS float64        `json:"latency_ms"`
}

// NewTrace creates a new timestamped trace event with a random ID.
func NewTrace(serverID, method, direction string, params map[string]any) TraceEvent {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return TraceEvent{
		TraceID:   "tr-" + hex.EncodeToString(b),
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Direction: direction,
		ServerID:  serverID,
		Method:    method,
		Params:    params,
	}
}

// Ledger is a thread-safe flight recorder with optional JSONL persistence.
type Ledger struct {
	mu          sync.RWMutex
	storagePath string
	traces      []TraceEvent
}

// NewLedger initializes a Chronicle Ledger. If storagePath is non-empty, events are appended as JSONL.
func NewLedger(storagePath string) *Ledger {
	return &Ledger{
		storagePath: storagePath,
		traces:      make([]TraceEvent, 0, 128),
	}
}

// Record stores an event in memory and appends it to JSONL if configured.
func (l *Ledger) Record(ev TraceEvent) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.traces = append(l.traces, ev)
	if l.storagePath != "" {
		_ = l.appendFile(ev)
	}
}

func (l *Ledger) appendFile(ev TraceEvent) error {
	if err := os.MkdirAll(filepath.Dir(l.storagePath), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(l.storagePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	raw, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	_, err = f.Write(append(raw, '\n'))
	return err
}

// Query returns up to limit recent trace events filtered by optional serverID and method.
func (l *Ledger) Query(serverID, method string, limit int) []TraceEvent {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if limit <= 0 {
		limit = 50
	}
	out := make([]TraceEvent, 0, len(l.traces))
	for _, t := range l.traces {
		if serverID != "" && t.ServerID != serverID {
			continue
		}
		if method != "" && t.Method != method {
			continue
		}
		out = append(out, t)
	}
	if len(out) > limit {
		return out[len(out)-limit:]
	}
	return out
}
