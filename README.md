# Lem-in

A Go backend solves a lem-in map and streams ant movements over WebSocket. A Next.js frontend displays the map and plays back the simulation. Each connection runs one independent simulation.

## Run

Start the Go backend:

```sh
go run ./backend/cmd
```

In a second terminal, install the frontend dependencies and start Next.js:

```sh
cd frontend
npm ci
npm run dev
```

Open [http://localhost:3000](http://localhost:3000). The frontend connects to `ws://127.0.0.1:8080/ws` by default. To use another backend address, set `NEXT_PUBLIC_WS_URL` before starting or building the frontend, for example `NEXT_PUBLIC_WS_URL=ws://localhost:8080/ws npm run dev`. Use a `wss://` URL when the frontend is served over HTTPS.

The server listens on `127.0.0.1:8080` by default. Set `LEMIN_ADDR` to change the listening address, for example `LEMIN_ADDR=:8080 go run ./backend/cmd`.

## Backend structure

```text
backend/
├── cmd/                  # application entry point
├── Dependencies/         # existing lem-in parser, graph, paths and simulation
└── internal/
    ├── config/            # environment configuration
    ├── domin/             # map validation and simulation orchestration
    ├── repository/        # reserved for storage, currently unused
    └── transport/         # HTTP routing and WebSocket simulation handler
        └── ws/            # WebSocket framing and upgrade
```

The transport depends on `domin` values; only `domin` accesses the existing `Dependencies` solver. The domain returns an independent map snapshot so clients cannot change the running simulation. The `repository` directory is reserved for future persistence.

## WebSocket protocol

Connect to `ws://127.0.0.1:8080/ws` and send **one JSON text message** with the complete lem-in map as a string:

```json
{"map":"2\n##start\nstart 0 0\n##end\nend 2 0\na 1 0\nstart-a\na-end\n","algorithm":"bfs"}
```

The optional `algorithm` field accepts `optimal` (the default when omitted), `bfs`, or `dfs`. The frontend labels the `optimal` option **SPFA**: it uses successive shortest paths with SPFA to select a combination of paths that reduces the number of turns. BFS selects one shortest route; DFS selects one depth-first route, which is not necessarily shortest.

The server sends the following JSON text messages in order:

1. The initial map. Room coordinates allow the frontend to draw the graph; each undirected link appears once.

   ```json
   {"type":"initial","ants":2,"start":"start","end":"end","rooms":[{"name":"a","x":1,"y":0},{"name":"end","x":2,"y":0},{"name":"start","x":0,"y":0}],"links":[{"from":"a","to":"end"},{"from":"a","to":"start"}]}
   ```

2. One event per turn. All moves in the same event occur simultaneously. Ant IDs start at 1, and `from` and `to` identify the connected rooms.

   ```json
   {"type":"turn","turn":1,"moves":[{"ant":1,"from":"start","to":"a"}]}
   {"type":"turn","turn":2,"moves":[{"ant":1,"from":"a","to":"end"},{"ant":2,"from":"start","to":"a"}]}
   {"type":"turn","turn":3,"moves":[{"ant":2,"from":"a","to":"end"}]}
   ```

3. A completion event, followed by the connection closing:

   ```json
   {"type":"complete","turns":3}
   ```

Invalid requests, invalid maps and maps without a path produce `{"type":"error","message":"..."}` and the connection closes. No initial or turn event is sent for these errors. If a generated event exceeds the WebSocket message limit, the server sends an error event and closes the connection; earlier events may already have been sent. The client should buffer the turn events and choose its own animation speed: the server sends them as they are computed, without animation delays.

The server accepts maps of up to 256 KiB, 5,000 lines, 1,000 rooms and 10,000 ants, with up to 32 concurrent connections. The WebSocket accepts messages up to 1 MiB. It does not authenticate clients or restrict browser origins, so the default loopback binding is intended for local development; protect access if exposing it on a network.

## Test

```sh
go test ./...
go test -race ./...
cd frontend
npm run typecheck
npm run build
```
