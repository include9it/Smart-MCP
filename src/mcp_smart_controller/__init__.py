"""MCP Smart Controller: Universal Model Context Protocol Hub & Historical Bridge."""

from mcp_smart_controller.schemas import ProtocolTrace, UpstreamServer
from mcp_smart_controller.chronicle import ChronicleLedger
from mcp_smart_controller.bridge import StdioBridge
from mcp_smart_controller.controller import MCPController

__version__ = "0.1.0"
__all__ = [
    "ProtocolTrace",
    "UpstreamServer",
    "ChronicleLedger",
    "StdioBridge",
    "MCPController",
]
