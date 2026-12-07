export const MAX_CREATIVE_BYTES = 512 * 1024;
const SIGNATURE = [137, 80, 78, 71, 13, 10, 26, 10];

function crc32(bytes) {
  let crc = 0xffffffff;
  for (const byte of bytes) {
    crc ^= byte;
    for (let bit = 0; bit < 8; bit++) crc = (crc >>> 1) ^ (0xedb88320 & -(crc & 1));
  }
  return (crc ^ 0xffffffff) >>> 0;
}

// Restrict creative to static, non-interlaced RGB/RGBA PNG with no ancillary data.
export function validateCreativePng(bytes) {
  const reject = () => { throw new Error('Unsupported creative PNG'); };
  if (!(bytes instanceof Uint8Array) || bytes.length > MAX_CREATIVE_BYTES ||
      !SIGNATURE.every((byte, i) => bytes[i] === byte)) reject();
  const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
  let offset = 8;
  let hasImageData = false;
  while (offset + 12 <= bytes.length) {
    const length = view.getUint32(offset);
    const start = offset + 8;
    const end = start + length;
    if (end + 4 > bytes.length) reject();
    const type = String.fromCharCode(...bytes.subarray(offset + 4, start));
    if (view.getUint32(end) !== crc32(bytes.subarray(offset + 4, end))) reject();
    if (offset === 8) {
      if (type !== 'IHDR' || length !== 13) reject();
      const width = view.getUint32(start), height = view.getUint32(start + 4);
      if (!width || !height || width > 1024 || height > 1024 ||
          bytes[start + 8] !== 8 || ![2, 6].includes(bytes[start + 9]) ||
          bytes[start + 10] || bytes[start + 11] || bytes[start + 12]) reject();
    } else if (type === 'IDAT') {
      hasImageData ||= length > 0;
    } else if (type === 'IEND') {
      if (length !== 0 || end + 4 !== bytes.length || !hasImageData) reject();
      return;
    } else {
      reject();
    }
    offset = end + 4;
  }
  reject();
}
