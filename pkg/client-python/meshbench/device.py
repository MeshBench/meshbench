"""A running board, as something a script can look at and prod.

Read what the display is showing, capture it as an image, press the buttons,
type at the keyboard, touch the panel. All of it works headless - the display
is the framebuffer the controller holds, not a picture of anybody's desktop -
which is the point: a board test that needs a screen in front of it does not
run in CI.
"""

from __future__ import annotations

import time
from datetime import timedelta
from typing import TYPE_CHECKING

from .types import Screen, Shot

if TYPE_CHECKING:
    from .workbench import Workbench

#: How long to wait for the screen to change before giving up, when a caller
#: names no timeout of its own.
DEFAULT_SCREEN_WAIT = timedelta(seconds=30)


class Device:
    """One running node's board, as a device to drive.

    A handle, not a copy: it holds a name and asks."""

    def __init__(self, wb: Workbench, name: str) -> None:
        self._wb = wb
        self.name = name

    def __repr__(self) -> str:  # pragma: no cover - for a REPL
        return f"<Device {self.name!r}>"

    # ---- looking ---------------------------------------------------------

    def screen(self) -> Screen:
        """What the display is showing, as numbers. Works headless - it reads
        the framebuffer the controller holds, not the desktop."""
        return Screen.parse(self._wb.call("board.screen", {"node": self.name}) or {})

    def screenshot(self) -> Shot:
        """Write the display to a PNG and return where it landed. The frame is
        exactly what the controller holds, at the size it holds it."""
        return Shot.parse(self._wb.call("board.screenshot", {"node": self.name}) or {})

    def check(self) -> dict:
        """Compare what this node should be with what its firmware has done:
        `rows`, each with `expected`, `found`, a `verdict` and `why`, and a
        `summary` in a sentence. A `verdict` of "fault" cannot work as it is."""
        return self._wb.call("board.check", {"node": self.name}) or {}

    # ---- Bluetooth -------------------------------------------------------

    def connect_bluetooth(self, pin: str | None = None) -> dict:
        """Connect to the board's Bluetooth as a phone would, pairing with the
        PIN on its screen when one is given. Answers once the connection is
        started; bluetooth_state follows it to "open", after which the
        board's companion is reachable wherever the bench serves it."""
        params: dict = {"node": self.name}
        if pin is not None:
            params["pin"] = str(pin)
        return self._wb.call("bluetooth.connect", params) or {}

    def pair_bluetooth(self) -> dict:
        """Connect as connect_bluetooth does, for a board that draws a new PIN
        for each pairing: bluetooth_state's "state" becomes "pin" once the
        board shows it, and type_bluetooth_pin hands it over."""
        return (
            self._wb.call("bluetooth.connect", {"node": self.name, "ask": True}) or {}
        )

    def type_bluetooth_pin(self, pin: str) -> None:
        """Give a board that is waiting the PIN it shows."""
        self._wb.call("bluetooth.pin", {"node": self.name, "pin": str(pin)})

    def bluetooth_state(self) -> dict:
        """What the board's Bluetooth connection is doing: its "state" is
        connecting, pairing, pin, open, failed or closed, with "why" if it
        failed. Empty when it has none."""
        got = self._wb.call("bluetooth.state", {"node": self.name}) or {}
        conns = got.get("connections") or []
        return conns[0] if conns else {}

    def disconnect_bluetooth(self) -> None:
        """End the board's Bluetooth connection."""
        self._wb.call("bluetooth.disconnect", {"node": self.name})

    def update_over_bluetooth(self, path: str) -> dict:
        """Update an nRF52 board's MeshCore from an update package (the .zip
        published beside each nRF52 build), as a phone's DFU app does.
        Answers once the update is started; bluetooth_state follows "sent"
        of "total" to "updated", or "failed" with "why"."""
        return (
            self._wb.call("bluetooth.update", {"node": self.name, "path": str(path)})
            or {}
        )

    def wifi_state(self) -> dict:
        """What the board's own Wi-Fi is doing: its "state" is off,
        access_point (with "page", its web page on this computer), joining,
        joined (with "companion", the address an app connects to, and "web",
        its port 80) or refused (with "why"). "access" says whether its own
        connections go out, and "this_computer" is this computer's address
        from the board when they do. Empty when the board has none the
        workbench reaches."""
        got = self._wb.call("wifi.state", {"node": self.name}) or {}
        boards = got.get("boards") or []
        return boards[0] if boards else {}

    def set_wifi_access(self, on: bool) -> bool:
        """Let the board's own Wi-Fi connections out through this computer,
        or close them. A running board restarts to take the change, keeping
        its settings; returns whether it did."""
        got = self._wb.call("wifi.set", {"node": self.name, "access": on}) or {}
        return bool(got.get("restarted"))

    # ---- prodding --------------------------------------------------------

    def press(self, pin: int, down: bool = True) -> None:
        """Hold a button pin down, or release it. Held rather than clicked
        because the firmware cares: MeshCore wakes a sleeping display on a
        press and powers off on a long one, so time the release yourself - or
        use tap, which does not hold."""
        self._wb.call("board.press", {"node": self.name, "pin": pin, "down": down})

    def tap(self, pin: int) -> None:
        """Press a button and let go - the ordinary click."""
        self.press(pin, True)
        self.press(pin, False)

    def reset(self) -> None:
        """Restart the board, the way pressing its own reset button does.

        Torn down and built again from the same flash: whatever the firmware
        wrote survives and whatever it held in memory does not. It answers when
        the board is back up.
        """
        self._wb.call("board.reset", {"node": self.name})

    def type(self, text: str) -> None:
        """Enter text at the board's own keyboard, a character at a time -
        which is what the keyboard sends and what the firmware polls for."""
        self._wb.call("board.key", {"node": self.name, "text": text})

    def touch(self, x: int, y: int, down: bool = True) -> None:
        """Put a finger on the panel at a point, or lift it off."""
        self._wb.call("board.touch", {"node": self.name, "x": x, "y": y, "down": down})

    def tap_at(self, x: int, y: int) -> None:
        """Touch a point and lift off - a tap on the panel."""
        self.touch(x, y, True)
        self.touch(x, y, False)

    # ---- waiting ---------------------------------------------------------

    def wait_screen(self, timeout: timedelta = DEFAULT_SCREEN_WAIT) -> Screen:
        """Wait until the display changes from what it shows now, and return the
        new frame; raise with what it was still showing if the timeout runs out.

        This is the honest way to check an input. Half duplex eats stimuli - a
        board handed a packet while transmitting never hears it - so a tap
        followed by an immediate screen read will intermittently read the frame
        from before the tap landed. Change is by digest, so a redraw that keeps
        the same number of lit pixels still counts.
        """
        before = self.screen()
        deadline = time.monotonic() + timeout.total_seconds()
        while time.monotonic() < deadline:
            time.sleep(0.05)
            now = self.screen()
            if now.digest != before.digest:
                return now
        raise TimeoutError(
            f"board {self.name}: the screen did not change within {timeout}"
        )
