// Minimal MySQL protocol fixture for driver handshake and COM_PING only.
import { createServer } from "node:net";

function packet(sequence, payload) {
  const header = Buffer.alloc(4);
  header.writeUIntLE(payload.length, 0, 3);
  header[3] = sequence;
  return Buffer.concat([header, payload]);
}
const greeting = Buffer.concat([
  Buffer.from([10]), Buffer.from("8.0.0-fixture\0"), Buffer.from([1, 0, 0, 0]),
  Buffer.from("12345678\0"), Buffer.from([0x09, 0xa2, 0x2d, 2, 0, 0x0a, 0, 21]),
  Buffer.alloc(10), Buffer.from("abcdefghijkl\0"), Buffer.from("mysql_native_password\0"),
]);
const ok = Buffer.from([0, 0, 0, 2, 0, 0, 0]);
createServer(socket => {
  socket.write(packet(0, greeting));
  let buffer = Buffer.alloc(0), authenticated = false;
  socket.on("data", chunk => {
    buffer = Buffer.concat([buffer, chunk]);
    while (buffer.length >= 4) {
      const length = buffer.readUIntLE(0, 3);
      if (buffer.length < length + 4) return;
      const payload = buffer.subarray(4, length + 4);
      buffer = buffer.subarray(length + 4);
      if (!authenticated) { authenticated = true; socket.write(packet(2, ok)); }
      else if (payload[0] === 0x0e) socket.write(packet(1, ok));
      else if (payload[0] === 0x01) socket.end();
      else socket.destroy();
    }
  });
}).listen(8801, "127.0.0.1", () => console.log("MySQL fixture listening on 8801"));
