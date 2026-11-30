"""Smart MCP Controller: Central routing hub with backward compatibility."""

import asyncio
from typing import Any, Dict, List, Optional
from mcp_smart_controller.bridge import StdioBridge
from mcp_smart_controller.chronicle import ChronicleLedger
from mcp_smart_controller.schemas import ProtocolTrace, UpstreamServer


class MCPController:
    def __init__(self, chronicle: Optional[ChronicleLedger] = None):
        self.chronicle = chronicle or ChronicleLedger()
        self.servers: Dict[str, UpstreamServer] = {}
        self.bridges: Dict[str, StdioBridge] = {}

    def register_server(self, server: UpstreamServer) -> None:
        self.servers[server.server_id] = server
        if server.transport == "stdio":
            self.bridges[server.server_id] = StdioBridge(server, self.chronicle)

    async def list_tools(self) -> List[Dict[str, Any]]:
        aggregated: List[Dict[str, Any]] = []
        for s_id, bridge in self.bridges.items():
            req = {"jsonrpc": "2.0", "id": "list-tools-init", "method": "tools/list", "params": {}}
            try:
                resp = await bridge.send_rpc(req)
                tools = resp.get("result", {}).get("tools", [])
                for t in tools:
                    t_copy = dict(t)
                    t_copy["name"] = f"{s_id}__{t_copy.get('name', 'tool')}"
                    aggregated.append(t_copy)
            except Exception:
                continue
        return aggregated

    async def call_tool(self, tool_name: str, arguments: Dict[str, Any]) -> Dict[str, Any]:
        if "__" in tool_name:
            server_id, bare_name = tool_name.split("__", 1)
        else:
            server_id = next(iter(self.bridges.keys()), "")
            bare_name = tool_name

        bridge = self.bridges.get(server_id)
        if not bridge:
            return {"error": {"code": -32601, "message": f"Server {server_id} not found"}}

        req = {
            "jsonrpc": "2.0",
            "id": f"call-{bare_name}",
            "method": "tools/call",
            "params": {"name": bare_name, "arguments": arguments},
        }
        return await bridge.send_rpc(req)

    async def shutdown(self) -> None:
        for bridge in self.bridges.values():
            await bridge.stop()
