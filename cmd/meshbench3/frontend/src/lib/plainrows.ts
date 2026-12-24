// What each thing on This computer is for, in a line a newcomer can act on. The
// session's own account, which names the parts and the folders, stays behind
// "More": this is wording, so it lives with the page.
type Plain = { title: string; line: string };

const PLAIN: Record<string, Plain> = {
  'this build': { title: 'MeshBench', line: 'The copy you are running.' },
  version: { title: 'Newer versions', line: 'Whether a newer MeshBench is out.' },
  'native builds': { title: 'Firmware for this computer', line: 'What a node runs unless you give it a particular board.' },
  'board images': { title: 'Firmware for real boards', line: 'The same files you would flash onto a board.' },
  'terrain heights': { title: 'Hills and valleys', line: 'The ground between nodes. Without it every link looks better than it is.' },
  'virtual-sx1262': { title: 'Radio chip', line: 'The radio inside every emulated board.' },
  'qemu-system-xtensa': { title: 'ESP32 boards', line: 'Runs Heltec, LilyGo and other ESP32 boards.' },
  'usbip-win2': { title: 'USB driver', line: 'Lets Windows see a virtual board as if it were plugged in.' },
  zig: { title: 'Build tools', line: 'Build a MeshCore branch or pull request to try it here. The first build downloads them.' },
  renode: { title: 'nRF52 boards', line: 'Runs RAK4631, T114 and other nRF52 boards.' },
  'qemu-system-x86_64': { title: 'Linux boards: the emulator', line: 'Only needed for firmware that runs on a Raspberry Pi or similar.' },
  'linux-vm': { title: 'Linux boards: the system', line: 'Only needed for firmware that runs on a Raspberry Pi or similar.' },
  'linux-preload': { title: 'Linux boards', line: 'Runs firmware made for a Raspberry Pi or similar.' },
};

export function plainRow(name: string): Plain {
  if (PLAIN[name]) return PLAIN[name];
  const boot = /^(.+) bootloader (.+)$/.exec(name);
  if (boot) return { title: `${boot[1].replace(/_/g, ' ')} bootloader`, line: 'Optional. Lets this board take an update over Bluetooth or USB.' };
  if (/SoftDevice/.test(name)) return { title: `Nordic radio software ${name.replace(/ SoftDevice$/, '')}`, line: 'nRF52 boards need it to start.' };
  return { title: name, line: '' };
}
