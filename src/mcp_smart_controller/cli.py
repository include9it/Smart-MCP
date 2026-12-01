#!/usr/bin/env python3
"""CLI entrypoint for Smart MCP Controller (`smart-mcp` / `mcp-controller`)."""

import argparse
from pathlib import Path
from typing import List

from mcp_smart_controller import (
    ChronicleLedger,
    MCPController,
    ToolDescriptor,
    UpstreamServer,
    __version__,
)
from mcp_smart_controller.http_server import SmartMCPHTTPServer


def _seed_demo_catalog(ctrl: MCPController) -> None:
    """Populate a clean sample catalog when launched with --demo."""
    ctrl.register_server(
        UpstreamServer(server_id="dev", transport="stdio", command="python3 -m dev"),
        tools=[
            ToolDescriptor(
                name="dev__git_status",
                server_id="dev",
                description="Inspect git repository working tree status",
                domains=["programming", "vcs"],
                tags=["git", "code", "status"],
            ),
            ToolDescriptor(
                name="dev__run_tests",
                server_id="dev",
                description="Execute unit tests for the current workspace",
                domains=["programming", "testing"],
                tags=["test", "python", "code"],
            ),
        ],
    )
    ctrl.register_server(
        UpstreamServer(server_id="sci", transport="stdio", command="python3 -m sci"),
        tools=[
            ToolDescriptor(
                name="sci__gravity_sim",
                server_id="sci",
                description="Simulate orbital mechanics and gravitational fields",
                domains=["physics", "space"],
                tags=["physics", "orbit", "gravity"],
            ),
        ],
    )


def main(argv: List[str] | None = None) -> None:
    parser = argparse.ArgumentParser(
        prog="smart-mcp",
        description="Smart MCP Controller — Noise-Free Tool Store, Agent Basket & Legacy MCP Bridge",
    )
    parser.add_argument("--version", action="version", version=f"smart-mcp {__version__}")
    sub = parser.add_subparsers(dest="command", required=True)

    serve_p = sub.add_parser("serve", help="Start Smart MCP HTTP gateway")
    serve_p.add_argument("--host", default="127.0.0.1", help="Bind host (default: 127.0.0.1)")
    serve_p.add_argument("--port", type=int, default=8765, help="Bind port (default: 8765)")
    serve_p.add_argument("--stdio", action="append", default=[], help="Register legacy stdio MCP server command")
    serve_p.add_argument("--chronicle", default="", help="Optional JSONL file path for Chronicle Ledger")
    serve_p.add_argument("--demo", action="store_true", help="Preload demo programming & physics tools")

    browse_p = sub.add_parser("browse", help="Preview Smart Store filtering on demo catalog")
    browse_p.add_argument("--domain", default=None, help="Target domain filter (e.g. programming)")
    browse_p.add_argument("--query", default="", help="Intent keywords")

    args = parser.parse_args(argv)

    chronicle = ChronicleLedger(Path(args.chronicle)) if getattr(args, "chronicle", "") else ChronicleLedger()
    ctrl = MCPController(chronicle=chronicle)

    if args.command == "serve":
        if args.demo:
            _seed_demo_catalog(ctrl)
        for idx, cmd in enumerate(args.stdio, 1):
            ctrl.register_server(UpstreamServer(server_id=f"stdio-{idx}", transport="stdio", command=cmd))
        server = SmartMCPHTTPServer(ctrl, host=args.host, port=args.port)
        server.serve_forever()
    elif args.command == "browse":
        _seed_demo_catalog(ctrl)
        results = ctrl.browse_store(query=args.query, domain=args.domain)
        print(f"🛒 Smart MCP Store results ({len(results)}):")
        for t in results:
            print(f"  • {t.name:<22} [{', '.join(t.domains)}] — {t.description}")


if __name__ == "__main__":
    main()
