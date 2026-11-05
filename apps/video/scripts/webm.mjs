// Minimal WebM (Matroska) writer for one Opus audio track, enough for ffmpeg to
// copy the stream into the final video without an audio encoder of its own.

const SAMPLE_RATE = 48000;
const PRE_SKIP = 312; // libopus lookahead at 48 kHz, used when the encoder gives no OpusHead.

function id(value) {
  const hex = value.toString(16);
  return Buffer.from(hex.length % 2 ? `0${hex}` : hex, 'hex');
}

function size(n) {
  const b = Buffer.alloc(8);
  b.writeBigUInt64BE(BigInt(n));
  b[0] = 0x01; // 8-byte length marker; n stays far below 2^56.
  return b;
}

function el(elementId, ...children) {
  const data = Buffer.concat(children);
  return Buffer.concat([id(elementId), size(data.length), data]);
}

function uint(elementId, n) {
  const hex = n.toString(16);
  return el(elementId, Buffer.from(hex.length % 2 ? `0${hex}` : hex, 'hex'));
}

function float(elementId, x) {
  const b = Buffer.alloc(8);
  b.writeDoubleBE(x);
  return el(elementId, b);
}

const str = (elementId, s) => el(elementId, Buffer.from(s, 'utf8'));

function opusHead(channels) {
  const b = Buffer.alloc(19);
  b.write('OpusHead', 0, 'ascii');
  b[8] = 1;
  b[9] = channels;
  b.writeUInt16LE(PRE_SKIP, 10);
  b.writeUInt32LE(SAMPLE_RATE, 12);
  return b;
}

// packets: [{ timestamp (µs), data (Buffer) }] in order.
export function opusWebm({ packets, codecPrivate, durationMs, channels = 2 }) {
  const head = codecPrivate ?? opusHead(channels);
  const preSkip = head.readUInt16LE(10);

  const clusters = [];
  let clusterMs = -Infinity;
  let blocks = [];
  const flush = () => {
    if (blocks.length) clusters.push(el(0x1f43b675, uint(0xe7, clusterMs), ...blocks));
    blocks = [];
  };
  for (const packet of packets) {
    const ms = Math.max(0, Math.round(packet.timestamp / 1000));
    if (ms - clusterMs >= 5000) {
      flush();
      clusterMs = ms;
    }
    const header = Buffer.alloc(4);
    header[0] = 0x81; // track 1
    header.writeInt16BE(ms - clusterMs, 1);
    header[3] = 0x80; // keyframe
    blocks.push(el(0xa3, header, packet.data));
  }
  flush();

  const ebml = el(0x1a45dfa3,
    uint(0x4286, 1), uint(0x42f7, 1), uint(0x42f2, 4), uint(0x42f3, 8),
    str(0x4282, 'webm'), uint(0x4287, 4), uint(0x4285, 2));
  const info = el(0x1549a966,
    uint(0x2ad7b1, 1_000_000), float(0x4489, durationMs),
    str(0x4d80, 'toa-video'), str(0x5741, 'toa-video'));
  const tracks = el(0x1654ae6b, el(0xae,
    uint(0xd7, 1), uint(0x73c5, 1), uint(0x83, 2), str(0x86, 'A_OPUS'),
    el(0x63a2, head),
    uint(0x56aa, Math.round((preSkip / SAMPLE_RATE) * 1e9)), uint(0x56bb, 80_000_000),
    el(0xe1, float(0xb5, SAMPLE_RATE), uint(0x9f, channels))));

  return Buffer.concat([ebml, el(0x18538067, info, tracks, ...clusters)]);
}
