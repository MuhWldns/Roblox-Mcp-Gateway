import { createServer } from "node:net";

createServer(socket => socket.pipe(socket)).listen(8800, "127.0.0.1", () => console.log("Local echo listening on 8800"));
