"""Lightweight HTTP / JSON-RPC Gateway for Smart MCP Controller.

Zero external web-framework dependencies (stdlib http.server) so it works out of the box
on Python 3.10+ while exposing Smart Store discovery, Agent Basket management, and Chronicle logs.
"""

from __future__ import annotations

import asyncio
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
from typing import Any, Dict, Optional
from urllib.parse import parse_qs, urlparse

from mcp_smart_controller.controller import MCPController


class SmartMCPHTTPServer:
    """Runnable HTTP gateway wrapping MCPController."""

    def __init__(self, controller: MCPController, host: str = "127.0.0.1", port: int = 8765):
        self.controller = controller
        self.host = host
        self.port = port
        self._httpd: Optional[ThreadingHTTPServer] = None

    def _make_handler(self):
        ctrl = self.controller

        class Handler(BaseHTTPRequestHandler):
            def log_message(self, format: str, *args: Any) -> None:
                return  # keep stdout clean

            def _send_json(self, code: int, payload: Dict[str, Any]) -> None:
                body = json.dumps(payload, ensure_ascii=False, indent=2).encode("utf-8")
                self.send_response(code)
                self.send_header("Content-Type", "application/json; charset=utf-8")
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)

            def _read_json(self) -> Dict[str, Any]:
                length = int(self.headers.get("Content-Length", "0"))
                if length <= 0:
                    return {}
                raw = self.rfile.read(length).decode("utf-8")
                return json.loads(raw) if raw.strip() else {}

            def do_GET(self) -> None:
                parsed = urlparse(self.path)
                path = parsed.path
                qs = parse_qs(parsed.query)

                if path == "/health":
                    self._send_json(200, {
                        "status": "ok",
                        "service": "smart-mcp",
                        "servers": list(ctrl.servers.keys()),
                        "catalog_tools": len(ctrl.store),
                        "active_baskets": len(ctrl.baskets),
                    })
                elif path == "/store/browse":
                    query = (qs.get("q") or [""])[0]
                    domain = (qs.get("domain") or [None])[0]
                    limit = int((qs.get("limit") or ["10"])[0])
                    tools = ctrl.browse_store(query=query, domain=domain, limit=limit)
                    self._send_json(200, {
                        "status": "ok",
                        "count": len(tools),
                        "domains": ctrl.store.list_domains(),
                        "tools": [
                            {
                                "name": t.name,
                                "server_id": t.server_id,
                                "description": t.description,
                                "domains": t.domains,
                                "tags": t.tags,
                            }
                            for t in tools
                        ],
                    })
                elif path == "/basket":
                    agent_id = (qs.get("agent_id") or ["default"])[0]
                    basket = ctrl.get_basket(agent_id)
                    self._send_json(200, {
                        "status": "ok",
                        "agent_id": agent_id,
                        "count": len(basket),
                        "tools": basket.get_active_schemas(),
                    })
                elif path == "/chronicle":
                    limit = int((qs.get("limit") or ["50"])[0])
                    traces = ctrl.chronicle.query(limit=limit)
                    self._send_json(200, {
                        "status": "ok",
                        "count": len(traces),
                        "traces": [
                            {
                                "trace_id": t.trace_id,
                                "timestamp": t.timestamp,
                                "server_id": t.server_id,
                                "method": t.method,
                                "latency_ms": t.latency_ms,
                                "error": t.error,
                            }
                            for t in traces
                        ],
                    })
                else:
                    self._send_json(404, {"error": f"Unknown endpoint: {path}"})

            def do_POST(self) -> None:
                parsed = urlparse(self.path)
                path = parsed.path
                try:
                    data = self._read_json()
                except Exception as e:
                    self._send_json(400, {"error": f"Invalid JSON: {e}"})
                    return

                if path == "/basket/add":
                    agent_id = data.get("agent_id", "default")
                    tool_names = data.get("tools", [])
                    added = ctrl.pick_into_basket(agent_id, tool_names)
                    self._send_json(200, {
                        "status": "ok",
                        "agent_id": agent_id,
                        "added": [t.name for t in added],
                        "basket_size": len(ctrl.get_basket(agent_id)),
                    })
                elif path == "/basket/clear":
                    agent_id = data.get("agent_id", "default")
                    ctrl.get_basket(agent_id).clear()
                    self._send_json(200, {"status": "ok", "agent_id": agent_id, "basket_size": 0})
                elif path == "/basket/call":
                    agent_id = data.get("agent_id", "default")
                    tool_name = data.get("tool", "")
                    arguments = data.get("arguments", {})
                    result = asyncio.run(ctrl.call_from_basket(agent_id, tool_name, arguments))
                    self._send_json(200, {"status": "ok", "result": result})
                else:
                    self._send_json(404, {"error": f"Unknown endpoint: {path}"})

        return Handler

    def serve_forever(self) -> None:
        self._httpd = ThreadingHTTPServer((self.host, self.port), self._make_handler())
        print(f"🛒 Smart MCP Gateway listening on http://{self.host}:{self.port}")
        print(f"   • GET  /health")
        print(f"   • GET  /store/browse?domain=programming&q=git")
        print(f"   • POST /basket/add")
        print(f"   • GET  /basket?agent_id=default")
        print(f"   • POST /basket/call")
        print(f"   • GET  /chronicle")
        try:
            self._httpd.serve_forever()
        except KeyboardInterrupt:
            pass
        finally:
            self._httpd.server_close()

    def start_in_background(self):
        import threading
        self._httpd = ThreadingHTTPServer((self.host, self.port), self._make_handler())
        t = threading.Thread(target=self._httpd.serve_forever, daemon=True)
        t.start()
        return self._httpd
