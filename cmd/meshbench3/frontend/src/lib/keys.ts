// The key that goes with a shortcut's letter, as this computer's own keyboard names it. Both are listened for everywhere.
const mac = /mac/i.test(navigator.platform);

export const chord = (key: string, shift = false) =>
  mac ? `${shift ? '⇧' : ''}⌘${key}` : `Ctrl ${shift ? 'Shift ' : ''}${key}`;
