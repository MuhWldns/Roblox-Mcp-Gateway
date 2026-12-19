// Buffered transport only. WebSocket upgrades and SSE require dedicated handling.
export async function dispatch(request, runGo) {
  const maxBytes = 1024 * 1024;
  const length = request.headers.get("content-length");
  if (length !== null && Number(length) > maxBytes) return new Response("Payload too large", { status: 413 });
  const reader = request.body?.getReader();
  const chunks = [];
  let size = 0;
  if (reader) {
    for (;;) {
      const { value, done } = await reader.read();
      if (done) break;
      size += value.byteLength;
      if (size > maxBytes) { await reader.cancel(); return new Response("Payload too large", { status: 413 }); }
      chunks.push(value);
    }
  }
  const body = new Uint8Array(size);
  let offset = 0;
  for (const chunk of chunks) { body.set(chunk, offset); offset += chunk.byteLength; }
  const reply = await runGo({ method: request.method, url: request.url, headers: [...request.headers], body });
  const noBody = request.method === "HEAD" || [204, 205, 304].includes(reply.status);
  return new Response(noBody ? null : reply.body, { status: reply.status, headers: reply.headers });
}
