package bridge

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/include9it/Smart-MCP/internal/chronicle"
)

// StdioBridge wraps a legacy stdio MCP server process with thread-safe JSON-RPC framing and tracing.
type StdioBridge struct {
	mu       sync.Mutex
	ServerID string
	Command  string
	ledger   *chronicle.Ledger

	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Reader
}

func NewStdioBridge(serverID, command string, ledger *chronicle.Ledger) *StdioBridge {
	return &StdioBridge{
		ServerID: serverID,
		Command:  command,
		ledger:   ledger,
	}
}

func (b *StdioBridge) ensureStarted() error {
	if b.cmd != nil && b.cmd.Process != nil && b.cmd.ProcessState == nil {
		return nil
	}
	parts := strings.Fields(b.Command)
	if len(parts) == 0 {
		return errors.New("empty stdio launch command")
	}

	cmd := exec.Command(parts[0], parts[1:]...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start stdio server %s: %w", b.ServerID, err)
	}

	b.cmd = cmd
	b.stdin = stdin
	b.stdout = bufio.NewReader(stdout)
	return nil
}

// SendRPC dispatches a JSON-RPC request over stdio and records the trace in Chronicle.
func (b *StdioBridge) SendRPC(req map[string]any) (map[string]any, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if err := b.ensureStarted(); err != nil {
		return nil, err
	}

	method, _ := req["method"].(string)
	params, _ := req["params"].(map[string]any)
	trace := chronicle.NewTrace(b.ServerID, method, "outbound", params)
	start := time.Now()

	payload, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	if _, err := b.stdin.Write(append(payload, '\n')); err != nil {
		trace.LatencyMS = float64(time.Since(start).Microseconds()) / 1000.0
		trace.Error = err.Error()
		if b.ledger != nil {
			b.ledger.Record(trace)
		}
		return nil, err
	}

	line, err := b.stdout.ReadBytes('\n')
	trace.LatencyMS = float64(time.Since(start).Microseconds()) / 1000.0
	if err != nil {
		trace.Error = err.Error()
		if b.ledger != nil {
			b.ledger.Record(trace)
		}
		return nil, err
	}

	var resp map[string]any
	if err := json.Unmarshal(line, &resp); err != nil {
		trace.Error = err.Error()
		if b.ledger != nil {
			b.ledger.Record(trace)
		}
		return nil, err
	}

	trace.Result = resp["result"]
	trace.Error = resp["error"]
	if b.ledger != nil {
		b.ledger.Record(trace)
	}
	return resp, nil
}

// Stop cleanly terminates the child stdio process.
func (b *StdioBridge) Stop() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.cmd != nil && b.cmd.Process != nil {
		_ = b.cmd.Process.Kill()
		_, _ = b.cmd.Process.Wait()
	}
	b.cmd = nil
}
