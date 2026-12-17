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
