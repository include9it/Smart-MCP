# 🛒 Smart MCP Controller

[![License: MIT](https://img.shields.io/badge/License-MIT-amber.svg)](https://opensource.org/licenses/MIT)
[![Python 3.10+](https://img.shields.io/badge/python-3.10%2B-blue.svg)](https://www.python.org/downloads/)
[![Support on Ko-fi](https://img.shields.io/badge/Ko--fi-Support%20this%20project-FF5E5B?logo=ko-fi&logoColor=white)](https://ko-fi.com/includecursor)

> **Noise-Free Tool Store, Agent Basket, Historical Chronicle & Backward-Compatibility Bridge for Model Context Protocol (MCP).**

---

## 💡 Why Smart MCP?

Classic MCP setups often connect an AI agent to dozens of servers at once, dumping **100+ tool schemas** into every single prompt — burning tokens and degrading tool-calling accuracy.

**Smart MCP** acts as an intelligent warehouse + personal tool basket on top of your existing MCP servers:

```mermaid
flowchart LR
    Agent["AI Agent"] -->|"1. Browse by domain\n(e.g. programming)"| Store["Smart Tool Store\n(Zero-Noise Catalog)"]
    Store -->|"2. Pin needed tools"| Basket["Agent Tool Basket\n(Session Context)"]
    Basket -->|"3. Call directly"| Bridge["Legacy MCP Bridge\n(stdio / HTTP)"]
    Bridge --> Chronicle["Chronicle Ledger\n(JSONL Trace History)"]
```

- **🛒 Smart Tool Store:** Ask for tools by domain or intent (`programming`, `testing`, `vcs`) and receive **only** relevant tools — zero noise from unrelated domains.
- **🧺 Agent Tool Basket:** Pin the tools you need into your session basket and reuse them directly without re-scanning the warehouse.
- **🔌 100% Backward Compatibility:** Wraps existing legacy `stdio` MCP servers (`StdioBridge`) without modifying a single line of their code.
- **📜 Chronicle Ledger:** Lightweight flight recorder capturing call traces, parameters, and latency in JSONL.
- **🪶 Zero Bloat:** Built on Python 3.10+ stdlib HTTP gateway & clean modular architecture.

---

## 🚀 Quickstart

### 1. Install locally
```bash
git clone git@github.com:include9it/Smart-MCP.git
cd Smart-MCP
pip install -e .
```

### 2. Browse tools without noise (CLI)
```bash
smart-mcp browse --domain programming --query git
```

### 3. Launch the Smart MCP HTTP Gateway
```bash
# Demo mode (preloaded programming & physics tools)
smart-mcp serve --demo --port 8765

# Wrap your own legacy stdio MCP server
smart-mcp serve --stdio "python3 -m my_legacy_mcp_server" --chronicle traces.jsonl --port 8765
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
PYTHONPATH=src python3 tests/test_smart_basket.py
```

---

## ☕ Support Independent Open Source
If **Smart MCP** saves you tokens, time, or headaches, consider buying me a coffee on Ko-fi:

[![ko-fi](https://img.shields.io/badge/Buy%20Me%20a%20Coffee-ko--fi.com%2Fincludecursor-FF5E5B?style=for-the-badge&logo=ko-fi&logoColor=white)](https://ko-fi.com/includecursor)

---

## 📜 License
Released under the **MIT License**.
