// leaf is the last part of a path, whichever way its system writes one:
// Windows separates folders with a backslash and also accepts a slash.
export const leaf = (p: string) => p.split(/[\\/]/).filter(Boolean).pop() ?? p;
