"""Data models and schemas for MCP Smart Controller."""

from dataclasses import dataclass, field
import datetime
from typing import Any, Dict, List, Optional
import uuid


@dataclass
class ProtocolTrace:
    trace_id: str
    timestamp: str
    direction: str  # inbound | outbound
    method: str
    server_id: str
    params: Dict[str, Any] = field(default_factory=dict)
    result: Optional[Dict[str, Any]] = None
    error: Optional[Dict[str, Any]] = None
    latency_ms: float = 0.0

    @classmethod
    def create(cls, method: str, server_id: str, direction: str = "inbound", params: Optional[Dict[str, Any]] = None) -> "ProtocolTrace":
        return cls(
            trace_id=f"tr-{uuid.uuid4().hex[:12]}",
            timestamp=datetime.datetime.now(datetime.timezone.utc).isoformat(),
            direction=direction,
            method=method,
            server_id=server_id,
            params=params or {},
        )


@dataclass
class UpstreamServer:
    server_id: str
    transport: str  # stdio | sse | http
    command: Optional[str] = None
    url: Optional[str] = None
    env: Dict[str, str] = field(default_factory=dict)
    capabilities: List[str] = field(default_factory=list)
    is_active: bool = True
