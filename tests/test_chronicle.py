"""Unit tests for Chronicle Ledger and MCP Controller."""

import pytest
from pathlib import Path
from mcp_smart_controller.chronicle import ChronicleLedger
from mcp_smart_controller.schemas import ProtocolTrace, UpstreamServer
from mcp_smart_controller.controller import MCPController


def test_chronicle_recording(tmp_path: Path):
    log_file = tmp_path / "test_traces.jsonl"
    chronicle = ChronicleLedger(storage_path=log_file)

    trace1 = ProtocolTrace.create(method="tools/list", server_id="fs-server")
    trace2 = ProtocolTrace.create(method="tools/call", server_id="git-server", params={"name": "status"})

    chronicle.record(trace1)
    chronicle.record(trace2)

    assert len(chronicle.query()) == 2
    assert len(chronicle.query(server_id="fs-server")) == 1
    assert chronicle.query(method="tools/call")[0].server_id == "git-server"

    assert log_file.exists()
    lines = log_file.read_text(encoding="utf-8").strip().split("\n")
    assert len(lines) == 2


def test_controller_registration():
    controller = MCPController()
    server = UpstreamServer(
        server_id="test-srv",
        transport="stdio",
        command="python3 -m test",
    )
    controller.register_server(server)

    assert "test-srv" in controller.servers
    assert "test-srv" in controller.bridges
