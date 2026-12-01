"""Smart MCP Controller: Central routing hub, Smart Tool Store, and Agent Basket."""

from typing import Any, Dict, List, Optional
from mcp_smart_controller.bridge import StdioBridge
from mcp_smart_controller.chronicle import ChronicleLedger
from mcp_smart_controller.schemas import UpstreamServer
from mcp_smart_controller.store import SmartToolStore, ToolBasket, ToolDescriptor


class MCPController:
    def __init__(self, chronicle: Optional[ChronicleLedger] = None):
        self.chronicle = chronicle or ChronicleLedger()
        self.servers: Dict[str, UpstreamServer] = {}
        self.bridges: Dict[str, StdioBridge] = {}
        self.store = SmartToolStore()
        self.baskets: Dict[str, ToolBasket] = {}

    def register_server(
        self,
        server: UpstreamServer,
        domains: Optional[List[str]] = None,
        tools: Optional[List[ToolDescriptor]] = None,
    ) -> None:
        self.servers[server.server_id] = server
        if server.transport == "stdio":
            self.bridges[server.server_id] = StdioBridge(server, self.chronicle)
        if tools:
            for t in tools:
                if domains and not t.domains:
                    t.domains = [d.lower() for d in domains]
                self.store.register_tool(t)

    def get_basket(self, agent_id: str) -> ToolBasket:
        if agent_id not in self.baskets:
            self.baskets[agent_id] = ToolBasket(agent_id=agent_id)
        return self.baskets[agent_id]

    def browse_store(
        self,
        query: str = "",
        domain: Optional[str] = None,
        limit: int = 10,
    ) -> List[ToolDescriptor]:
        """Search the Smart Warehouse for tools relevant to a specific task/domain without noise."""
        return self.store.discover(query=query, domain=domain, limit=limit)

    def pick_into_basket(self, agent_id: str, tool_names: List[str]) -> List[ToolDescriptor]:
        """Place selected tools from the Smart Store into the agent's local working basket."""
        basket = self.get_basket(agent_id)
        added: List[ToolDescriptor] = []
        for name in tool_names:
            tool = self.store.get_tool(name)
            if tool:
                basket.add(tool)
                added.append(tool)
        return added

    async def sync_server_catalog(self, server_id: str, default_domains: Optional[List[str]] = None) -> int:
        """Query a legacy stdio MCP server for tools/list and index them into the Smart Store."""
        bridge = self.bridges.get(server_id)
        if not bridge:
            return 0
        req = {"jsonrpc": "2.0", "id": f"sync-{server_id}", "method": "tools/list", "params": {}}
        resp = await bridge.send_rpc(req)
        raw_tools = resp.get("result", {}).get("tools", [])
        return self.store.register_raw_mcp_tools(server_id, raw_tools, default_domains=default_domains)

    async def list_tools(self, agent_id: Optional[str] = None) -> List[Dict[str, Any]]:
        """If agent_id is provided and has a basket, return ONLY basket tools; otherwise fall back to legacy federation."""
        if agent_id and agent_id in self.baskets and len(self.baskets[agent_id]) > 0:
            return self.baskets[agent_id].get_active_schemas()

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

    async def call_from_basket(
        self,
        agent_id: str,
        tool_name: str,
        arguments: Dict[str, Any],
    ) -> Dict[str, Any]:
        """Execute a tool directly from the agent's pinned basket (avoids re-scanning the warehouse)."""
        basket = self.get_basket(agent_id)
        if not basket.has(tool_name):
            return {
                "error": {
                    "code": -32001,
                    "message": f"Tool '{tool_name}' is not in agent '{agent_id}' basket. Browse Smart Store and add it first.",
                }
            }
        return await self.call_tool(tool_name, arguments)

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
