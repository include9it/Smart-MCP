"""Transport bridge module: stdio process management and protocol framing."""

import asyncio
import json
import logging
import shlex
import time
from typing import Any, Dict, Optional
from mcp_smart_controller.chronicle import ChronicleLedger
from mcp_smart_controller.schemas import ProtocolTrace, UpstreamServer

logger = logging.getLogger("mcp_bridge")


class StdioBridge:
    def __init__(self, server: UpstreamServer, chronicle: Optional[ChronicleLedger] = None):
        self.server = server
        self.chronicle = chronicle
        self.process: Optional[asyncio.subprocess.Process] = None
        self._lock = asyncio.Lock()

    async def start(self) -> None:
        if not self.server.command:
            raise ValueError(f"Server {self.server.server_id} has no launch command.")
        args = shlex.split(self.server.command)
        self.process = await asyncio.create_subprocess_exec(
            *args,
            stdin=asyncio.subprocess.PIPE,
            stdout=asyncio.subprocess.PIPE,
            stderr=asyncio.subprocess.PIPE,
            env=self.server.env or None,
        )
        logger.info(f"Started stdio process for {self.server.server_id} (PID: {self.process.pid})")

    async def send_rpc(self, request: Dict[str, Any], timeout: float = 15.0) -> Dict[str, Any]:
        async with self._lock:
            if not self.process or self.process.returncode is not None:
                await self.start()

            start_t = time.perf_counter()
            trace = ProtocolTrace.create(
                method=request.get("method", "unknown"),
                server_id=self.server.server_id,
                direction="outbound",
                params=request.get("params", {}),
            )

            raw_payload = (json.dumps(request) + "\n").encode("utf-8")
            assert self.process and self.process.stdin and self.process.stdout
            self.process.stdin.write(raw_payload)
            await self.process.stdin.drain()

            try:
                line = await asyncio.wait_for(self.process.stdout.readline(), timeout=timeout)
                elapsed = (time.perf_counter() - start_t) * 1000.0
                trace.latency_ms = round(elapsed, 2)

                if not line:
                    raise EOFError("Upstream server closed stdout unexpectedly.")
                
                response = json.loads(line.decode("utf-8").strip())
                trace.result = response.get("result")
                trace.error = response.get("error")
                if self.chronicle:
                    self.chronicle.record(trace)
                return response
            except Exception as e:
                trace.latency_ms = round((time.perf_counter() - start_t) * 1000.0, 2)
                trace.error = {"message": str(e)}
                if self.chronicle:
                    self.chronicle.record(trace)
                raise

    async def stop(self) -> None:
        if self.process and self.process.returncode is None:
            self.process.terminate()
            try:
                await asyncio.wait_for(self.process.wait(), timeout=3.0)
            except asyncio.TimeoutError:
                self.process.kill()
