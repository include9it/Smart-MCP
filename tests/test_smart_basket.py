"""Unit tests for Smart Tool Store & Agent Basket (Zero-Noise MCP Discovery)."""

import asyncio
from mcp_smart_controller import MCPController, ToolDescriptor, UpstreamServer


def _seed_controller() -> MCPController:
    ctrl = MCPController()
    ctrl.register_server(
        UpstreamServer(server_id="dev", transport="stdio", command="python3 -m dev"),
        tools=[
            ToolDescriptor(
                name="dev__git_diff",
                server_id="dev",
                description="Show git diff for programming repository",
                domains=["programming", "vcs"],
                tags=["git", "code", "diff"],
            ),
            ToolDescriptor(
                name="dev__pytest_run",
                server_id="dev",
                description="Run Python unit tests",
                domains=["programming", "testing"],
                tags=["python", "test", "code"],
            ),
        ],
    )
    ctrl.register_server(
        UpstreamServer(server_id="sci", transport="stdio", command="python3 -m sci"),
        tools=[
            ToolDescriptor(
                name="sci__orbital_mechanics",
                server_id="sci",
                description="Simulate orbital trajectory and gravity",
                domains=["physics", "space"],
                tags=["gravity", "orbit", "mechanics"],
            ),
        ],
    )
    return ctrl


def test_smart_store_filters_without_noise():
    ctrl = _seed_controller()

    # Ask specifically for programming tools -> physics tool MUST NOT appear
    prog_tools = ctrl.browse_store(query="code git", domain="programming")
    names = [t.name for t in prog_tools]
    assert "dev__git_diff" in names
    assert "dev__pytest_run" in names
    assert "sci__orbital_mechanics" not in names

    # Ask specifically for physics -> programming tools MUST NOT appear
    phys_tools = ctrl.browse_store(domain="physics")
    assert [t.name for t in phys_tools] == ["sci__orbital_mechanics"]


def test_agent_basket_pinning_and_isolation():
    ctrl = _seed_controller()

    # Agent browses store and puts only 1 tool into its basket
    picked = ctrl.pick_into_basket("agent-coder", ["dev__git_diff"])
    assert len(picked) == 1

    # Agent's active tool list returns ONLY its basket (zero warehouse bloat)
    active = asyncio.run(ctrl.list_tools(agent_id="agent-coder"))
    assert [t["name"] for t in active] == ["dev__git_diff"]

    # Calling a tool NOT in the basket returns a clear error instead of hitting warehouse blindly
    err = asyncio.run(ctrl.call_from_basket("agent-coder", "sci__orbital_mechanics", {}))
    assert "error" in err
    assert err["error"]["code"] == -32001

    # Clearing basket works cleanly
    ctrl.get_basket("agent-coder").clear()
    assert len(ctrl.get_basket("agent-coder")) == 0


if __name__ == "__main__":
    test_smart_store_filters_without_noise()
    test_agent_basket_pinning_and_isolation()
    print("✅ ALL SMART MCP STORE & BASKET TESTS PASSED!")
