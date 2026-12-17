# Before a release: what to try on each platform

What was built and checked on Linux only, and needs trying by hand on macOS
and Windows before a release. Each line says what to do and what should
happen. Tick it per platform, with the build it was tried on.

| # | Try | Expect | Linux | macOS | Windows |
|---|-----|--------|-------|-------|---------|
| 1 | Breadboard, "T-Deck to a phone": accept the T-Deck download, press Play | The T-Deck card shows MeshCore's own boot screen, then its home screen, within a minute | yes | | |
| 2 | Breadboard: put a Heltec V3 node on its board, press Play | The OLED card shows the board's own display | | | |
| 3 | Breadboard: click the phone beside a companion | The phone app opens; Chats lists Public; a message sent from it appears on the other companion | | | |
| 4 | Phone app, Contacts: Advert (flood) on two companions, then a direct message from one to the other | The message reaches the other phone and is marked "delivered ✓" | | | |
| 5 | Field: Connect tab, "Phone, over Bluetooth" | Refused with a reason on macOS and Windows (the bridge needs BlueZ); a real phone sees MSIM-<name> on Linux | | | |
| 6 | Pull the network cable, start MeshBench, open Firmware | Board images listed from the last list kept on disk, not an empty library | | | |
| 7 | System > This machine: download QEMU and Renode where missing | Each downloads with a progress bar and its row turns ticked | yes | | |
| 8 | Breadboard pop-ups (instrument settings, templates): press Escape | Each closes | yes | | |
| 9 | File > Save on a Breadboard | Saves; opens again from New bench | yes | | |
| 10 | Windows beside the main one: pop out the inspector, then "Stay above" | The window stays above the main one; Escape closes pop-ups in it | | | |
| 11 | System > Firmware > Sources: Check every source | Each GitHub source lists its builds; "meshcore-native" offers only builds for this computer's system and processor | yes | | |
| 12 | Sources: + Add a source…, Choose a folder… holding a PlatformIO checkout with a build in `.pio/build` | The folder is added and its build is listed by device; the path reads correctly (backslashes on Windows) | | | |
| 13 | Sources: fetch a build that runs emulated, then quit and start MeshBench again | The source and the build are still there, marked "In the library" (the sources file sits in the platform's own settings folder) | | | |
| 14 | Breadboard, Devices > Every board: drag a board other than the three pictured onto the bench, press Play | It runs on that board, emulated; a board with a screen shows it | | | |
| 15 | Connect tab: Computer, plugged in over USB, then Plug it in | The system's password prompt; then the panel reads Plugged in and a new serial port appears (`/dev/ttyACM*` on Linux, a COM port on Windows with usbip-win2) | yes (via a USB/IP client in a container) | | |
| 16 | With it plugged in, open the port from Chrome's Web Serial (e.g. a MeshCore web app) | The port is listed as MeshBench and the companion answers | yes (Chromium, Web Serial) | | |
| 17 | macOS: Connect tab, plugged in over USB | Served, with the reason it cannot be plugged in here: macOS has no USB/IP client | | | |
| 18 | Unplug from the panel | The port disappears without a password prompt | yes | | |
| 19 | Firmware > Blank board: power up a blank Heltec V3, plug it in, flash it from flasher.meshcore.io in Chrome with Erase device ticked, then Keep it | The flasher writes the whole image from 0x0; Keep puts it in the library, byte-identical to MeshCore's published image. Needs a QEMU with the reserved S3 data-bus range mapped (fork branch fix/s3-reserved-dbus-reads): -17 and older panic the ROM when esptool-js reads 0x3FF5A00C | yes (Chromium, live flasher, local QEMU build) | | |
| 20 | Same, with Erase device left unticked | Not kept, saying only the application was written, with no bootloader | yes | | |
| 21 | Blank Heltec V3 (CP2102 bridge) plugged in on Windows | Windows binds the Silicon Labs CP210x driver and shows a COM port; the MeshCore web flasher flashes it, and its reset (DTR/RTS through the board's transistors) boots the new firmware | | | |
| 22 | Same on Linux | The kernel's cp210x driver gives /dev/ttyUSB*; flasher.meshcore.io writes the merged image, the board's reset button boots it, and ver answers over the same port | yes, 2026-12-17, this machine | | |
| 23 | Blank T-Beam (CH9102 bridge, original ESP32) on Windows, Linux and macOS | A COM port / ttyACM / cu.usbmodem through the CDC driver; flashes over UART0; reset boots it. The fork's esp32 machine takes the board wiring from release -18, with the T-Beam's AXP192 | | | |
| 24 | After a blank board's flash, the board runs as a node on the bench with its radio | It shows on the bench, adverts on the mesh, and its console is the same USB port | | | |
| 25 | Firmware > Blank board on macOS | Offered, with the reason it cannot be plugged in here (no USB/IP client) | | | |
| 26 | Breadboard: a RAK4631 on its board running a Bluetooth companion build (companion_radio_ble), press Play | It boots and stays up: no reboot loop in its console. Renode compiles the RTC, TIMER, PPI, radio and CCM replacements on each system (CCM uses .NET's AES, present on all three), and needs a tlib with the `mov.w r0, sp` fix | yes, 2026-12-17, this machine (local Renode build) | | |
| 27 | The same board, with the workbench as its Bluetooth central: connect, type the PIN from its screen, open the serial service | Pairing succeeds, the link encrypts, and CMD_APP_START answers SELF_INFO. Loopback TCP only, so nothing about the host's own Bluetooth is involved | yes, 2026-12-17, this machine (scratch central) | | |
| 28 | A RAK4631 running companion_radio_ble: bluetooth.connect with the PIN from its screen, then bench.serve tcp and connect the MeshCore app to it | bluetooth.state says open and paired; the app reaches the board through the served port and shows its name. Wait a minute before connecting: the board must not drop into its "CLI Rescue" console (Renode's GPIO fix, in the bundled build) | yes (2026-12-17, this machine, script) | | |
| 29 | A RAK4631 running a companion build: watch its console at boot | No "set name" or other repeater command typed into it; a repeater build on the same board still gets them | | | |
| 30 | A Heltec V3 running a MeshCore repeater: type `start ota`, then Connect > Network, **Open web page** | The card says Running its own network, MeshCore-OTA, and the update page opens in the system browser through a loopback port. QEMU's user-mode network is the same on every system, so no adapter or privilege is needed | yes, 2026-12-17, this machine (wifi.state + curl, page 200) | | |
| 31 | A T-Beam (original ESP32) running a MeshCore repeater: the same as row 30 | It boots to its command line with its AXP192 found and its button released, and serves the update page | yes, 2026-12-17, this machine (unverified wiring on) | | |
| 32 | A Heltec V3 running companion_radio_wifi built for a protected network | wifi.state goes joining, then joined; an app at the companion address gets SELF_INFO for CMD_APP_START | yes, 2026-12-17, this machine (scratch client) | | |
| 33 | A Heltec V3 running MeshCore's published companion_radio_ble, press Play, then Connect > Bluetooth with the PIN from its screen | It pairs, the link encrypts, and an app on the companion address gets SELF_INFO for CMD_APP_START. The controller is found in the image by signature, so no build of our own is needed. QEMU's esp32-vhci device talks over a unix socket, which Windows 10 and later carry (AF_UNIX) | yes, 2026-12-17, this machine (published v1.19.0, scratch client) | | |
| 34 | A T-Beam (original ESP32) running the published companion_radio_ble: the same as row 33 | It reaches LE (the host reads feature page 1 first), advertises, pairs and answers SELF_INFO | yes, 2026-12-17, this machine (unverified wiring on) | | |
| 35 | Rows 30 and 32 again, checking the emulator's command line | The update page is on the board's own network (192.168.4.0/24, ap-netdev) and the companion on a /24 drawn from 198.18.0.0/15 that differs from run to run and overlaps none of this computer's networks | yes, 2026-12-17, this machine (198.19.103.0/24, then 198.18.229.0/24) | | |
