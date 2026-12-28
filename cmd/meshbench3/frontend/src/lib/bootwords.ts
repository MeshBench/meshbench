// The words for a board's bootloader, which is three different things: part of
// an ESP32's image, a file from an nRF52 board's maker, or, where no maker
// publishes one, nothing.
export type Usual = 'image' | 'maker' | 'none';

const USUAL: Record<Usual, { said: string; back: string; again: string }> = {
  image: { said: 'The one in its image', back: "Use the image's", again: 'the bootloader in its image' },
  maker: { said: "The maker's bootloader", back: "Use the maker's", again: "the maker's bootloader" },
  none: { said: 'None: it starts on its own', back: 'Use none', again: 'no bootloader' },
};
export const usualBoot = (u: Usual) => USUAL[u];

export const bootFile = (u: Usual) => (u === 'image'
  ? { title: 'Bootloader (bootloader.bin)', kinds: '*.bin', what: 'The bootloader.bin an ESP32 build makes, for the same chip.' }
  : { title: 'Bootloader (.zip or .hex)', kinds: '*.zip;*.hex', what: 'A .zip update package or a .hex, with the SoftDevice in it.' });
