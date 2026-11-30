"""Chronicle Ledger: Immutable history recorder and replay engine for MCP."""

import json
from pathlib import Path
import threading
from typing import List, Optional
from mcp_smart_controller.schemas import ProtocolTrace


class ChronicleLedger:
    def __init__(self, storage_path: Optional[Path] = None):
        self.storage_path = storage_path
        self._traces: List[ProtocolTrace] = []
        self._lock = threading.Lock()

    def record(self, trace: ProtocolTrace) -> None:
        with self._lock:
            self._traces.append(trace)
            if self.storage_path:
                self._append_to_file(trace)

    def _append_to_file(self, trace: ProtocolTrace) -> None:
        if not self.storage_path:
            return
        self.storage_path.parent.mkdir(parents=True, exist_ok=True)
        data = {
            "trace_id": trace.trace_id,
            "timestamp": trace.timestamp,
            "direction": trace.direction,
            "method": trace.method,
            "server_id": trace.server_id,
            "params": trace.params,
            "result": trace.result,
            "error": trace.error,
            "latency_ms": trace.latency_ms,
        }
        with open(self.storage_path, "a", encoding="utf-8") as f:
            f.write(json.dumps(data, ensure_ascii=False) + "\n")

    def query(self, server_id: Optional[str] = None, method: Optional[str] = None, limit: int = 100) -> List[ProtocolTrace]:
        with self._lock:
            results = self._traces
            if server_id:
                results = [t for t in results if t.server_id == server_id]
            if method:
                results = [t for t in results if t.method == method]
            return results[-limit:]

    def clear(self) -> None:
        with self._lock:
            self._traces.clear()
            if self.storage_path and self.storage_path.exists():
                self.storage_path.unlink()
