"""Where firmware comes from: MeshCore's releases, forks, a folder of builds.

GitHub is asked only by check_sources."""
from __future__ import annotations

from typing import Any


class FirmwareSources:
    """Mixed into Firmware, so these read as ``wb.firmware.sources()``."""

    _wb: Any

    def sources(self) -> list[dict]:
        """Every source and what was last read from each."""
        return list((self._wb.call("firmware.sources") or {}).get("sources") or [])

    def check_sources(self, source: str = "") -> None:
        """Ask GitHub what each source (or the one named) has published."""
        self._wb.call("firmware.sources.check", {"source": source} if source else {})

    def add_source(self, where: str, name: str = "") -> str:
        """Add a GitHub owner/name or a folder; returns its id."""
        return (self._wb.call("firmware.source.add", {"where": where, "name": name}) or {}).get("id", "")

    def remove_source(self, source: str) -> None:
        """Take away a source that was added. A listed one stays."""
        self._wb.call("firmware.source.remove", {"source": source})

    def source_builds(self, device: str = "", role: str = "", flash_only: bool = False) -> list[dict]:
        """The builds the sources offer for a device and role. Builds only
        real hardware can run are left out unless flash_only."""
        got = self._wb.call("firmware.builds", {"device": device, "role": role, "flash_only": flash_only}) or {}
        return list(got.get("builds") or [])

    def fetch(self, source: str, file: str) -> None:
        """Put one source's build in the library. Returns once it has
        started: wait on the job."""
        self._wb.call("firmware.source.fetch", {"source": source, "file": file})
