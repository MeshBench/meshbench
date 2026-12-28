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
        """Add a GitHub owner/name, a web page or a folder; returns its id."""
        return (
            self._wb.call("firmware.source.add", {"where": where, "name": name}) or {}
        ).get("id", "")

    def edit_source(self, source: str, **changes: str | bool) -> None:
        """Change a source: where, name, note or pre (its pre-releases).
        What is left out stays. reset=True puts a listed one back."""
        self._wb.call("firmware.source.edit", {"source": source, **changes})

    def source_names(self, source: str) -> list[dict]:
        """Every name a source publishes under, and the board each is."""
        got = self._wb.call("firmware.source.names", {"source": source}) or {}
        return list(got.get("names") or [])

    def match_boards(self, source: str, matches: list[dict]) -> None:
        """Say which board each name is: [{"name": "t-deck", "device":
        "LilyGo_TDeck"}]. Takes the place of the whole list."""
        self._wb.call("firmware.source.edit", {"source": source, "matches": matches})

    def source_needs(self, source: str, name: str, **needs: str | bool) -> None:
        """Say what a source's builds for a board need: role and variant
        pick the program, then device, bootloader or card_required."""
        self._wb.call(
            "firmware.source.needs", {"source": source, "name": name, **needs}
        )

    def remove_source(self, source: str) -> None:
        """Take away a source that was added. A listed one stays."""
        self._wb.call("firmware.source.remove", {"source": source})

    def source_builds(
        self, device: str = "", role: str = "", flash_only: bool = False
    ) -> list[dict]:
        """The builds the sources offer for a device and role. Builds only
        real hardware can run are left out unless flash_only."""
        got = (
            self._wb.call(
                "firmware.builds",
                {"device": device, "role": role, "flash_only": flash_only},
            )
            or {}
        )
        return list(got.get("builds") or [])

    def fetch(self, source: str, file: str, version: str = "") -> None:
        """Put one source's build in the library. Returns once it has
        started: wait on the job. version says which release, where several
        have a file of that name; left out, it is the newest."""
        self._wb.call(
            "firmware.source.fetch",
            {"source": source, "file": file, "version": version},
        )

    def devices(
        self, source: str = "", role: str = "", variant: str = "", on_disk: bool = False
    ) -> list[dict]:
        """Every device a build exists for, this computer first. The filters
        are shelf's."""
        got = (
            self._wb.call(
                "firmware.devices",
                {
                    "source": source,
                    "role": role,
                    "variant": variant,
                    "on_disk": on_disk,
                },
            )
            or {}
        )
        return list(got.get("devices") or [])

    def shelf(
        self,
        device: str = "",
        source: str = "",
        role: str = "",
        variant: str = "",
        on_disk: bool = False,
    ) -> list[dict]:
        """The builds for a device, a line per publisher and program, newest
        first, published and downloaded together. Filter by source, role,
        variant ("ble", "usb") or what is on disk; device "this computer" is
        the builds that run on it."""
        p = {
            "device": device,
            "source": source,
            "role": role,
            "variant": variant,
            "on_disk": on_disk,
        }
        return list((self._wb.call("firmware.shelf", p) or {}).get("lines") or [])

    def fleet(self) -> list[dict]:
        """What the network's nodes run, a group per build, with the newer
        release where there is one."""
        return list((self._wb.call("firmware.fleet") or {}).get("groups") or [])

    def blank_boards(self) -> list[str]:
        """The boards that can be powered up blank for a flasher."""
        return list((self._wb.call("usb.blank.boards") or {}).get("boards") or [])

    def blank(self, board: str) -> str:
        """Power a board up empty, in its bootloader, as a USB device a
        flasher can write. Returns the device's name: wb.node(name).plug()."""
        return (self._wb.call("usb.blank", {"board": board}) or {}).get("name", "")

    def blank_state(self) -> dict:
        """Whether a blank board is powered up, and which."""
        return self._wb.call("usb.blank.state") or {}

    def keep_blank(self, role: str = "", version: str = "") -> dict:
        """Power the blank board off and put what was flashed in the library."""
        return (
            self._wb.call("usb.blank.finish", {"role": role, "version": version}) or {}
        )
