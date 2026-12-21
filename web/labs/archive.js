// ZIP "store" mode for small UTF-8 text files. No compression or external libraries.
export function archive(files) {
  const encode = (text) => new TextEncoder().encode(text);
  const u16 = (n) => [n & 255, (n >>> 8) & 255];
  const u32 = (n) => [...u16(n), ...u16(n >>> 16)];
  const data = [],
    directory = [];
  let offset = 0,
    size = 0;
  for (const [path, text] of Object.entries(files)) {
    const name = encode(path),
      bytes = encode(text);
    let crc = -1;
    for (const b of bytes) {
      crc ^= b;
      for (let i = 0; i < 8; i++)
        crc = (crc >>> 1) ^ (crc & 1 ? 0xedb88320 : 0);
    }
    const fields = [
      ...u16(20),
      ...u16(2048),
      0,
      0,
      0,
      0,
      33,
      0,
      ...u32(~crc),
      ...u32(bytes.length),
      ...u32(bytes.length),
      ...u16(name.length),
      0,
      0,
    ];
    const local = new Uint8Array([80, 75, 3, 4, ...fields, ...name]);
    const central = new Uint8Array([
      80,
      75,
      1,
      2,
      20,
      0,
      ...fields,
      ...Array(10).fill(0),
      ...u32(offset),
      ...name,
    ]);
    data.push(local, bytes);
    directory.push(central);
    offset += local.length + bytes.length;
    size += central.length;
  }
  const count = u16(directory.length);
  const end = new Uint8Array([
    80,
    75,
    5,
    6,
    0,
    0,
    0,
    0,
    ...count,
    ...count,
    ...u32(size),
    ...u32(offset),
    0,
    0,
  ]);
  return new Blob([...data, ...directory, end], { type: "application/zip" });
}
