"""Smart Tool Store & Agent Basket: Noise-free tool discovery and session pinning for MCP.

Solves classic MCP context bloat:
1. Agents query the Smart Store by intent/domain (e.g. 'programming' vs 'physics') and receive only relevant tools.
2. Selected tools are placed into the agent's local ToolBasket and reused without re-querying the warehouse.
"""

from dataclasses import dataclass, field
import re
from typing import Any, Dict, List, Optional, Set


@dataclass
class ToolDescriptor:
    name: str  # Namespaced tool name, e.g. 'git__status'
    server_id: str
    description: str
    domains: List[str] = field(default_factory=list)
    tags: List[str] = field(default_factory=list)
    input_schema: Dict[str, Any] = field(default_factory=dict)

    def to_mcp_schema(self) -> Dict[str, Any]:
        return {
            "name": self.name,
            "description": self.description,
            "inputSchema": self.input_schema or {"type": "object", "properties": {}},
        }


class ToolBasket:
    """Per-agent working basket of pinned tools (zero warehouse noise during active work)."""

    def __init__(self, agent_id: str):
        self.agent_id = agent_id
        self._items: Dict[str, ToolDescriptor] = {}

    def add(self, tool: ToolDescriptor) -> None:
        self._items[tool.name] = tool

    def remove(self, tool_name: str) -> bool:
        return self._items.pop(tool_name, None) is not None

    def has(self, tool_name: str) -> bool:
        return tool_name in self._items

    def get(self, tool_name: str) -> Optional[ToolDescriptor]:
        return self._items.get(tool_name)

    def list_tools(self) -> List[ToolDescriptor]:
        return list(self._items.values())

    def get_active_schemas(self) -> List[Dict[str, Any]]:
        """Return only the MCP schemas currently pinned in this agent's basket."""
        return [t.to_mcp_schema() for t in self._items.values()]

    def clear(self) -> None:
        self._items.clear()

    def __len__(self) -> int:
        return len(self._items)


class SmartToolStore:
    """Smart Warehouse catalog that filters tools strictly by domain and task intent."""

    def __init__(self):
        self._catalog: Dict[str, ToolDescriptor] = {}

    def register_tool(self, tool: ToolDescriptor) -> None:
        self._catalog[tool.name] = tool

    def register_raw_mcp_tools(
        self,
        server_id: str,
        raw_tools: List[Dict[str, Any]],
        default_domains: Optional[List[str]] = None,
    ) -> int:
        count = 0
        for raw in raw_tools:
            bare_name = raw.get("name", "tool")
            full_name = bare_name if "__" in bare_name else f"{server_id}__{bare_name}"
            desc = raw.get("description", "")
            domains = list(default_domains or [])
            tags = list(raw.get("tags", []))
            self._catalog[full_name] = ToolDescriptor(
                name=full_name,
                server_id=server_id,
                description=desc,
                domains=[d.lower() for d in domains],
                tags=[t.lower() for t in tags],
                input_schema=raw.get("inputSchema", {}),
            )
            count += 1
        return count

    def get_tool(self, tool_name: str) -> Optional[ToolDescriptor]:
        return self._catalog.get(tool_name)

    def list_domains(self) -> List[str]:
        domains: Set[str] = set()
        for t in self._catalog.values():
            domains.update(t.domains)
        return sorted(domains)

    def discover(
        self,
        query: str = "",
        domain: Optional[str] = None,
        limit: int = 10,
    ) -> List[ToolDescriptor]:
        """Return only tools matching the requested domain and/or intent keywords."""
        target_domain = domain.strip().lower() if domain else None
        query_tokens = [
            tok for tok in re.findall(r"[\w\-]+", query.lower(), re.UNICODE) if len(tok) >= 2
        ]

        scored: List[tuple[int, ToolDescriptor]] = []
        for tool in self._catalog.values():
            # Strict domain filter if requested
            if target_domain and target_domain not in tool.domains:
                continue

            if not query_tokens:
                scored.append((1, tool))
                continue

            score = 0
            haystack_name = tool.name.lower()
            haystack_desc = tool.description.lower()
            haystack_tags = " ".join(tool.tags + tool.domains)

            for tok in query_tokens:
                if tok in tool.domains or tok in tool.tags:
                    score += 5
                if tok in haystack_name:
                    score += 3
                if tok in haystack_desc or tok in haystack_tags:
                    score += 2

            if score > 0:
                scored.append((score, tool))

        scored.sort(key=lambda pair: (-pair[0], pair[1].name))
        return [tool for _, tool in scored[:limit]]

    def __len__(self) -> int:
        return len(self._catalog)
