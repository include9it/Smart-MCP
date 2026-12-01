package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/include9it/Smart-MCP/internal/chronicle"
	"github.com/include9it/Smart-MCP/internal/server"
	"github.com/include9it/Smart-MCP/internal/store"
)

const version = "0.2.0"

func seedDemoCatalog(ctrl *server.MCPController) {
	ctrl.RegisterStdioServer("dev", "python3 -m dev", []store.ToolDescriptor{
		{
			Name:        "dev__git_status",
			ServerID:    "dev",
			Description: "Inspect git repository working tree status",
			Domains:     []string{"programming", "vcs"},
			Tags:        []string{"git", "code", "status"},
		},
		{
			Name:        "dev__run_tests",
			ServerID:    "dev",
			Description: "Execute unit tests for the current workspace",
			Domains:     []string{"programming", "testing"},
			Tags:        []string{"test", "go", "code"},
		},
	})
	ctrl.RegisterStdioServer("sci", "python3 -m sci", []store.ToolDescriptor{
		{
			Name:        "sci__gravity_sim",
			ServerID:    "sci",
			Description: "Simulate orbital mechanics and gravitational fields",
			Domains:     []string{"physics", "space"},
			Tags:        []string{"physics", "orbit", "gravity"},
		},
	})
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "version", "--version", "-v":
		fmt.Printf("smart-mcp v%s\n", version)

	case "browse":
		fs := flag.NewFlagSet("browse", flag.ExitOnError)
		domain := fs.String("domain", "", "Target domain filter (e.g. programming)")
		query := fs.String("query", "", "Intent keywords")
		limit := fs.Int("limit", 10, "Maximum tools to return")
		_ = fs.Parse(os.Args[2:])

		ctrl := server.NewController(nil)
		seedDemoCatalog(ctrl)
		tools := ctrl.BrowseStore(*query, *domain, *limit)
		fmt.Printf("🛒 Smart MCP Store results (%d):\n", len(tools))
		for _, t := range tools {
			fmt.Printf("  • %-22s [%s] — %s\n", t.Name, strings.Join(t.Domains, ", "), t.Description)
		}

	case "serve":
		fs := flag.NewFlagSet("serve", flag.ExitOnError)
		addr := fs.String("addr", "127.0.0.1:8765", "HTTP listen address")
		chroniclePath := fs.String("chronicle", "", "Optional JSONL file path for Chronicle Ledger")
		stdioCmd := fs.String("stdio", "", "Optional legacy stdio MCP server launch command")
		demo := fs.Bool("demo", false, "Preload demo programming & physics tools")
		_ = fs.Parse(os.Args[2:])

		ledger := chronicle.NewLedger(*chroniclePath)
		ctrl := server.NewController(ledger)
		defer ctrl.Shutdown()

		if *demo {
			seedDemoCatalog(ctrl)
		}
		if *stdioCmd != "" {
			ctrl.RegisterStdioServer("legacy-stdio", *stdioCmd, nil)
		}

		fmt.Printf("🛒 Smart MCP v%s listening on http://%s\n", version, *addr)
		fmt.Println("   • GET  /health")
		fmt.Println("   • GET  /store/browse?domain=programming&q=git")
		fmt.Println("   • POST /basket/add")
		fmt.Println("   • GET  /basket?agent_id=default")
		fmt.Println("   • POST /basket/call")
		fmt.Println("   • GET  /chronicle")

		if err := http.ListenAndServe(*addr, server.NewHTTPHandler(ctrl)); err != nil {
			log.Fatalf("server error: %v", err)
		}

	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Smart MCP — Noise-Free Tool Store, Agent Basket & Legacy MCP Bridge")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  smart-mcp serve [--addr 127.0.0.1:8765] [--demo] [--stdio \"cmd\"] [--chronicle traces.jsonl]")
	fmt.Println("  smart-mcp browse [--domain programming] [--query git]")
	fmt.Println("  smart-mcp version")
}
