import { connect } from "cloudflare:sockets";

// Plain TCP transport. TLS must be negotiated by the Go protocol implementation.
globalThis.robloxkitSocketFactory = (host, port) => {
  const socket = connect({ hostname: host, port: Number(port) });
  const reader = socket.readable.getReader();
  const writer = socket.writable.getWriter();
  // Observe the terminal promise even when the caller has already closed.
  void socket.closed.catch(() => {});
  return {
    opened: socket.opened,
    async read() { const { value, done } = await reader.read(); return done ? null : value; },
    async write(bytes) { await writer.write(bytes); },
    close() { void socket.close().catch(() => {}); },
  };
};
