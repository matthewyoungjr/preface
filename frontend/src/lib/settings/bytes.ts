const units = ["bytes", "KB", "MB", "GB", "TB"];

/** Writes a size as Finder does, where 1 KB is 1000 bytes. */
export function formatBytes(bytes: number): string {
  let size = bytes;
  let unit = 0;
  while (Math.round(size) >= 1000 && unit < units.length - 1) {
    size /= 1000;
    unit++;
  }
  const digits = unit > 1 && size < 100 ? 1 : 0;
  return `${size.toLocaleString("en", { maximumFractionDigits: digits })} ${units[unit]}`;
}
