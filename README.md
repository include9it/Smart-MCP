# 🌐 MCP Smart Controller

> **Universal Open-Source Model Context Protocol Hub, Historical Chronicle & Backward-Compatibility Gateway.**

---

## 🌟 Overview
**MCP Smart Controller** acts as an intelligent proxy, flight recorder, and backward-compatibility adapter for tools operating under Anthropic's **Model Context Protocol (MCP)**:

- **Historical Chronicle (Flight Recorder):** Captures complete execution traces, latencies, schemas, and parameters for all tool calls and resource accesses.
- **Backward Compatibility:** Seamlessly bridges legacy `stdio` MCP servers to modern SSE/HTTP streaming clients without code alterations.
- **Multi-Server Federation:** Aggregates multiple independent MCP servers under a unified, namespaced endpoint.

---

## 🚀 Quickstart

```python
from mcp_smart_controller import MCPController, UpstreamServer, ChronicleLedger

# Initialize chronicle and controller
chronicle = ChronicleLedger()
controller = MCPController(chronicle=chronicle)

# Register legacy stdio server
controller.register_server(UpstreamServer(
    server_id="filesystem",
    transport="stdio",
    command="npx -y @modelcontextprotocol/server-filesystem /tmp",
))
```

---

## 📜 License
Released under the [MIT License](LICENSE).
