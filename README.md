# 🛒 Smart MCP

[![License: MIT](https://img.shields.io/badge/License-MIT-amber.svg)](https://opensource.org/licenses/MIT)
[![Go 1.22+](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Zero Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen.svg)](#)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](#)
[![Support on Ko-fi](https://img.shields.io/badge/Support_me_on-Ko--fi-ff5f5f.svg?logo=ko-fi&logoColor=white)](https://ko-fi.com/includecursor)

> **Single-binary, zero-dependency Go gateway: Noise-Free Tool Store, Agent Basket, Historical Chronicle & Backward-Compatibility Bridge for Model Context Protocol (MCP).**

---

## 💡 Why Smart MCP?

Classic MCP setups often connect an AI agent to dozens of servers at once, dumping **100+ tool schemas** into every single prompt — burning tokens and degrading tool-calling accuracy.

**Smart MCP** works like a **smart warehouse + personal tool basket** on top of your existing MCP servers:

```mermaid
flowchart LR
    Agent["AI Agent"] -->|"1. Browse by domain\n(e.g. programming)"| Store["Smart Tool Store\n(Zero-Noise Catalog)"]
    Store -->|"2. Pin needed tools"| Basket["Agent Tool Basket\n(Session Context)"]
    Basket -->|"3. Call directly"| Bridge["Legacy MCP Bridge\n(stdio goroutine pool)"]
    Bridge --> Chronicle["Chronicle Ledger\n(JSONL Flight Recorder)"]
```

- **🛒 Smart Tool Store:** Ask for tools by domain or intent (`programming`, `testing`, `vcs`) and receive **only** relevant tools — zero noise from unrelated domains (like physics or finance).
- **🧺 Agent Tool Basket:** Pin only the tools you need into your session basket and reuse them directly without re-scanning the warehouse.
- **🔌 100% Backward Compatibility:** Wraps existing legacy `stdio` MCP servers without modifying a single line of their code.
- **📜 Chronicle Ledger:** Thread-safe flight recorder capturing call traces, parameters, and latency in JSONL.
- **⚡ Pure Go, Single Binary, Zero External Dependencies:** Compiles in seconds, uses ~10 MB RAM, no `venv` or runtime headaches.

---

## 🚀 Quickstart

### 1. Build from source
```bash
git clone git@github.com:include9it/Smart-MCP.git
cd Smart-MCP
go build -o smart-mcp ./cmd/smart-mcp
```

### 2. Browse tools without noise (CLI)
```bash
./smart-mcp browse --domain programming --query git
```

### 3. Launch the Smart MCP HTTP Gateway
```bash
# Demo mode (preloaded programming & physics tools)
./smart-mcp serve --demo --addr 127.0.0.1:8765

# Wrap your own legacy stdio MCP server + record Chronicle history
./smart-mcp serve --stdio "python3 -m my_legacy_mcp_server" --chronicle traces.jsonl
```

### 4. Interact via HTTP API
```bash
# 1. Browse only programming tools (zero noise)
curl "http://127.0.0.1:8765/store/browse?domain=programming"

# 2. Put selected tools into the agent's basket
curl -X POST http://127.0.0.1:8765/basket/add \
  -H "Content-Type: application/json" \
  -d '{"agent_id": "coder-1", "tools": ["dev__git_status"]}'

# 3. Inspect active basket schemas
curl "http://127.0.0.1:8765/basket?agent_id=coder-1"

# 4. View execution history
curl "http://127.0.0.1:8765/chronicle"
```

---

## 🧪 Running Tests
```bash
go test -v -race ./...
```

---

## 🤝 Acknowledgements & Ecosystem Friends

Special thanks to my friend **[Eduards Čemis (@n1ghter)](https://github.com/n1ghter)** and his open-source **[Cognitive Memory MCP Server](https://github.com/n1ghter/cognitive-memory)** (`@cemised/cognitive-memory`) — a vendor-neutral, local-first MCP memory engine that inspired much of this work.

**Smart MCP** pairs naturally with **Cognitive Memory**: while Cognitive Memory gives your agents a portable, Markdown-first long-term memory layer, Smart MCP keeps their active tool context clean and noise-free.

---

## ☕ Support Independent Open Source
If **Smart MCP** saves you tokens, time, or headaches, consider buying me a coffee on Ko-fi:

[![ko-fi](https://img.shields.io/badge/Buy%20Me%20a%20Coffee-ko--fi.com%2Fincludecursor-FF5E5B?style=for-the-badge&logo=ko-fi&logoColor=white)](https://ko-fi.com/includecursor)

---

## 📜 License
Released under the **MIT License**.
