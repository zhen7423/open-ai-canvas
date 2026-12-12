// 打包插件：等价于 build-packages.sh 的 --protocol 分支（本机没有 bash / zip）。
// 用法：node plugin-packages/pack-protocol.mjs cangyuan-seedance-te
import { readFile, readdir, stat, writeFile, unlink } from "node:fs/promises";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { deflateRawSync } from "node:zlib";

const root = dirname(fileURLToPath(import.meta.url));
const packageId = (process.argv[2] || "").trim();
if (!/^[a-z0-9-]+$/.test(packageId)) throw new Error("usage: node pack-protocol.mjs <package-id>");

const allowed = new Set(["manifest.json", "README.md", "docs", "assets", "web", "backend", "LICENSE"]);

async function walk(dir, prefix) {
  const entries = await readdir(dir, { withFileTypes: true });
  const files = [];
  for (const entry of entries) {
    const relative = prefix ? `${prefix}/${entry.name}` : entry.name;
    if (!prefix && !allowed.has(entry.name)) continue;
    if (entry.isDirectory()) files.push(...(await walk(join(dir, entry.name), relative)));
    else if (entry.isFile()) files.push(relative);
  }
  return files;
}

const crcTable = new Uint32Array(256);
for (let i = 0; i < 256; i += 1) {
  let value = i;
  for (let bit = 0; bit < 8; bit += 1) value = value & 1 ? 0xedb88320 ^ (value >>> 1) : value >>> 1;
  crcTable[i] = value >>> 0;
}
function crc32(buffer) {
  let value = 0xffffffff;
  for (const byte of buffer) value = crcTable[(value ^ byte) & 0xff] ^ (value >>> 8);
  return (value ^ 0xffffffff) >>> 0;
}

const dosTime = 0;
const dosDate = (0 << 9) | (1 << 5) | 1; // 2000-01-01 与 build-packages.sh 的 touch 时间一致

const packageDir = join(root, packageId);
const files = (await walk(packageDir, "")).sort((a, b) => (a < b ? -1 : a > b ? 1 : 0));
const localParts = [];
const centralParts = [];
let offset = 0;
for (const name of files) {
  const nameBytes = Buffer.from(name, "utf8");
  const data = await readFile(join(packageDir, name));
  const compressed = deflateRawSync(data, { level: 9 });
  const crc = crc32(data);
  const local = Buffer.alloc(30);
  local.writeUInt32LE(0x04034b50, 0);
  local.writeUInt16LE(20, 4);
  local.writeUInt16LE(0, 6);
  local.writeUInt16LE(8, 8);
  local.writeUInt16LE(dosTime, 10);
  local.writeUInt16LE(dosDate, 12);
  local.writeUInt32LE(crc, 14);
  local.writeUInt32LE(compressed.length, 18);
  local.writeUInt32LE(data.length, 22);
  local.writeUInt16LE(nameBytes.length, 26);
  local.writeUInt16LE(0, 28);
  localParts.push(local, nameBytes, compressed);

  const central = Buffer.alloc(46);
  central.writeUInt32LE(0x02014b50, 0);
  central.writeUInt16LE(20, 4);
  central.writeUInt16LE(20, 6);
  central.writeUInt16LE(0, 8);
  central.writeUInt16LE(8, 10);
  central.writeUInt16LE(dosTime, 12);
  central.writeUInt16LE(dosDate, 14);
  central.writeUInt32LE(crc, 16);
  central.writeUInt32LE(compressed.length, 20);
  central.writeUInt32LE(data.length, 24);
  central.writeUInt16LE(nameBytes.length, 28);
  central.writeUInt16LE(0, 30);
  central.writeUInt16LE(0, 32);
  central.writeUInt16LE(0, 34);
  central.writeUInt16LE(0, 36);
  central.writeUInt32LE(0, 38);
  central.writeUInt32LE(offset, 42);
  centralParts.push(central, nameBytes);
  offset += local.length + nameBytes.length + compressed.length;
}

const centralSize = centralParts.reduce((total, part) => total + part.length, 0);
const end = Buffer.alloc(22);
end.writeUInt32LE(0x06054b50, 0);
end.writeUInt16LE(files.length, 8);
end.writeUInt16LE(files.length, 10);
end.writeUInt32LE(centralSize, 12);
end.writeUInt32LE(offset, 16);

const output = join(root, `${packageId}.yingce-plugin`);
const temporary = join(root, `.${packageId}.yingce-plugin.tmp`);
try {
  await unlink(temporary);
} catch (error) {
  if (error.code !== "ENOENT") throw error;
}
await writeFile(temporary, Buffer.concat([...localParts, ...centralParts, end]));
const { rename } = await import("node:fs/promises");
await rename(temporary, output);
const size = (await stat(output)).size;
console.log(`${packageId}.yingce-plugin (${files.length} files, ${size} bytes)`);
console.log(files.join("\n"));
