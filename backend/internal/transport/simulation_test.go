package transport_test

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"lem-in/backend/internal/transport"
)

// wsClient exercises the HTTP upgrade and WebSocket frames without depending on
// a second WebSocket implementation or a browser.
type wsClient struct {
	conn net.Conn
	in   *bufio.Reader
}

func dialWS(address string) (*wsClient, error) {
	u, err := url.Parse(address)
	if err != nil {
		return nil, err
	}
	conn, err := net.DialTimeout("tcp", u.Host, 3*time.Second)
	if err != nil {
		return nil, err
	}
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		conn.Close()
		return nil, err
	}
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef"))
	_, err = fmt.Fprintf(conn, "GET /ws HTTP/1.1\r\nHost: %s\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: %s\r\n\r\n", u.Host, key)
	if err != nil {
		conn.Close()
		return nil, err
	}
	in := bufio.NewReader(conn)
	response, err := http.ReadResponse(in, &http.Request{Method: http.MethodGet})
	if err != nil {
		conn.Close()
		return nil, err
	}
	if response.StatusCode != http.StatusSwitchingProtocols {
		conn.Close()
		return nil, fmt.Errorf("upgrade: got HTTP %s", response.Status)
	}
	wantAccept := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	if !strings.EqualFold(response.Header.Get("Upgrade"), "websocket") || response.Header.Get("Sec-WebSocket-Accept") != base64.StdEncoding.EncodeToString(wantAccept[:]) {
		conn.Close()
		return nil, fmt.Errorf("invalid WebSocket handshake response: %v", response.Header)
	}
	return &wsClient{conn: conn, in: in}, nil
}

func (c *wsClient) sendMap(input string) error {
	return c.sendRequest(map[string]string{"map": input})
}

func (c *wsClient) sendRequest(request map[string]string) error {
	payload, err := json.Marshal(request)
	if err != nil {
		return err
	}
	// Browsers do not escape HTML characters when sending JSON.
	payload = []byte(strings.ReplaceAll(string(payload), `\u003c`, "<"))
	// Client-to-server frames must be masked (RFC 6455).
	header := []byte{0x81}
	switch {
	case len(payload) < 126:
		header = append(header, 0x80|byte(len(payload)))
	case len(payload) <= 65535:
		header = append(header, 0x80|126, byte(len(payload)>>8), byte(len(payload)))
	default:
		header = append(header, 0x80|127)
		var length [8]byte
		binary.BigEndian.PutUint64(length[:], uint64(len(payload)))
		header = append(header, length[:]...)
	}
	mask := make([]byte, 4)
	if _, err := rand.Read(mask); err != nil {
		return err
	}
	header = append(header, mask...)
	for i := range payload {
		payload[i] ^= mask[i%4]
	}
	_, err = c.conn.Write(append(header, payload...))
	return err
}

type event struct {
	Type  string `json:"type"`
	Ants  int    `json:"ants"`
	Start string `json:"start"`
	End   string `json:"end"`
	Rooms []struct {
		Name string `json:"name"`
		X    int    `json:"x"`
		Y    int    `json:"y"`
	} `json:"rooms"`
	Links []struct {
		From string `json:"from"`
		To   string `json:"to"`
	} `json:"links"`
	Turn  int `json:"turn"`
	Moves []struct {
		Ant  int    `json:"ant"`
		From string `json:"from"`
		To   string `json:"to"`
	} `json:"moves"`
	Turns   int    `json:"turns"`
	Message string `json:"message"`
}

func (c *wsClient) readEvent() (event, error) {
	var out event
	var header [2]byte
	if _, err := io.ReadFull(c.in, header[:]); err != nil {
		return out, err
	}
	if header[0] != 0x81 || header[1]&0x80 != 0 {
		return out, fmt.Errorf("expected unmasked text frame, got %x %x", header[0], header[1])
	}
	length := uint64(header[1] & 0x7f)
	switch length {
	case 126:
		var b [2]byte
		if _, err := io.ReadFull(c.in, b[:]); err != nil {
			return out, err
		}
		length = uint64(binary.BigEndian.Uint16(b[:]))
	case 127:
		var b [8]byte
		if _, err := io.ReadFull(c.in, b[:]); err != nil {
			return out, err
		}
		length = binary.BigEndian.Uint64(b[:])
	}
	if length > 1<<20 {
		return out, fmt.Errorf("unexpectedly large frame: %d bytes", length)
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(c.in, payload); err != nil {
		return out, err
	}
	if err := json.Unmarshal(payload, &out); err != nil {
		return out, fmt.Errorf("invalid JSON %q: %w", payload, err)
	}
	return out, nil
}

const validMap = `3
##start
start 0 0
##end
end 3 0
a 1 0
b 2 0
start-a
a-end
start-b
b-end
`

const directMap = `3
##start
start 0 0
##end
end 1 0
start-end
`

const noPathMap = `2
##start
start 0 0
##end
end 2 0
unused 1 0
start-unused
`

// verifySimulation validates the transport output as a consumer would: each
// ant starts at the start room, traverses links, and ends at the end room.
func verifySimulation(address, input string, wantAnts int, wantRooms map[string][2]int, wantEdges [][2]string) error {
	client, err := dialWS(address)
	if err != nil {
		return err
	}
	defer client.conn.Close()
	if err := client.sendMap(input); err != nil {
		return err
	}
	initial, err := client.readEvent()
	if err != nil {
		return err
	}
	if initial.Type != "initial" || initial.Ants != wantAnts || initial.Start != "start" || initial.End != "end" {
		return fmt.Errorf("unexpected initial event: %+v", initial)
	}
	rooms := make(map[string][2]int)
	for _, room := range initial.Rooms {
		if _, exists := rooms[room.Name]; exists {
			return fmt.Errorf("duplicate room %q", room.Name)
		}
		rooms[room.Name] = [2]int{room.X, room.Y}
	}
	if len(rooms) != len(wantRooms) {
		return fmt.Errorf("rooms = %v, want %v", rooms, wantRooms)
	}
	for name, coords := range wantRooms {
		if got, exists := rooms[name]; !exists || got != coords {
			return fmt.Errorf("room %q = %v, exists %t; want %v", name, got, exists, coords)
		}
	}
	canonical := func(a, b string) [2]string {
		if a > b {
			a, b = b, a
		}
		return [2]string{a, b}
	}
	edges := make(map[[2]string]bool)
	for _, edge := range wantEdges {
		edges[canonical(edge[0], edge[1])] = true
	}
	observed := make(map[[2]string]bool)
	for _, edge := range initial.Links {
		key := canonical(edge.From, edge.To)
		if !edges[key] || observed[key] {
			return fmt.Errorf("unexpected or duplicate link %v", key)
		}
		observed[key] = true
	}
	if len(observed) != len(edges) {
		return fmt.Errorf("links = %v, want %v", observed, edges)
	}
	positions := make(map[int]string)
	turn := 0
	for {
		e, err := client.readEvent()
		if err != nil {
			return err
		}
		switch e.Type {
		case "turn":
			turn++
			if e.Turn != turn || len(e.Moves) == 0 {
				return fmt.Errorf("invalid turn event %+v, expected turn %d with moves", e, turn)
			}
			moved := make(map[int]bool)
			for _, move := range e.Moves {
				if move.Ant < 1 || move.Ant > wantAnts || moved[move.Ant] {
					return fmt.Errorf("invalid or repeated ant in turn: %+v", move)
				}
				moved[move.Ant] = true
				previous := positions[move.Ant]
				if previous == "" {
					previous = "start"
				}
				if previous == "end" || move.From != previous || !edges[canonical(move.From, move.To)] {
					return fmt.Errorf("invalid move %+v from actual position %q", move, previous)
				}
				positions[move.Ant] = move.To
			}
			occupied := make(map[string]int)
			for ant, room := range positions {
				if room != "end" && room != "start" {
					if other := occupied[room]; other != 0 {
						return fmt.Errorf("ants %d and %d occupy %q in turn %d", other, ant, room, turn)
					}
					occupied[room] = ant
				}
			}
			if turn > wantAnts+len(wantRooms) {
				return fmt.Errorf("simulation did not finish after %d turns", turn)
			}
		case "complete":
			if e.Turns != turn || len(positions) != wantAnts {
				return fmt.Errorf("invalid completion %+v after %d turns, positions %v", e, turn, positions)
			}
			for ant := 1; ant <= wantAnts; ant++ {
				if positions[ant] != "end" {
					return fmt.Errorf("ant %d ended in %q", ant, positions[ant])
				}
			}
			return nil
		default:
			return fmt.Errorf("unexpected event: %+v", e)
		}
	}
}

func TestSimulationOverWebSocket(t *testing.T) {
	s := httptest.NewServer(transport.NewRouter())
	defer s.Close()
	if err := verifySimulation(s.URL, validMap, 3, map[string][2]int{"start": {0, 0}, "end": {3, 0}, "a": {1, 0}, "b": {2, 0}}, [][2]string{{"start", "a"}, {"a", "end"}, {"start", "b"}, {"b", "end"}}); err != nil {
		t.Fatal(err)
	}
}

func TestDirectLink(t *testing.T) {
	s := httptest.NewServer(transport.NewRouter())
	defer s.Close()
	if err := verifySimulation(s.URL, directMap, 3, map[string][2]int{"start": {0, 0}, "end": {1, 0}}, [][2]string{{"start", "end"}}); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidInput(t *testing.T) {
	s := httptest.NewServer(transport.NewRouter())
	defer s.Close()
	for _, tc := range []struct{ name, input string }{{"malformed", "not a map"}, {"no path", noPathMap}} {
		t.Run(tc.name, func(t *testing.T) {
			client, err := dialWS(s.URL)
			if err != nil {
				t.Fatal(err)
			}
			defer client.conn.Close()
			if err := client.sendMap(tc.input); err != nil {
				t.Fatal(err)
			}
			e, err := client.readEvent()
			if err != nil {
				t.Fatal(err)
			}
			if e.Type != "error" || strings.TrimSpace(e.Message) == "" {
				t.Fatalf("expected informative error event, got %+v", e)
			}
		})
	}
}

func TestConcurrentClients(t *testing.T) {
	s := httptest.NewServer(transport.NewRouter())
	defer s.Close()
	const clients = 8
	var wg sync.WaitGroup
	errs := make(chan error, clients)
	for i := 0; i < clients; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if i%2 == 0 {
				errs <- verifySimulation(s.URL, directMap, 3, map[string][2]int{"start": {0, 0}, "end": {1, 0}}, [][2]string{{"start", "end"}})
			} else {
				errs <- verifySimulation(s.URL, validMap, 3, map[string][2]int{"start": {0, 0}, "end": {3, 0}, "a": {1, 0}, "b": {2, 0}}, [][2]string{{"start", "a"}, {"a", "end"}, {"start", "b"}, {"b", "end"}})
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Error(err)
		}
	}
}

func TestOversizedInitialEventReturnsError(t *testing.T) {
	server := httptest.NewServer(transport.NewRouter())
	defer server.Close()
	client, err := dialWS(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer client.conn.Close()
	name := strings.Repeat("<", 29000)
	start, middle, end := "s"+name, "m"+name, "e"+name
	input := fmt.Sprintf("1\n##start\n%s 0 0\n##end\n%s 2 0\n%s 1 0\n%s-%s\n%s-%s\n", start, end, middle, start, middle, middle, end)
	if err := client.sendMap(input); err != nil {
		t.Fatal(err)
	}
	event, err := client.readEvent()
	if err != nil {
		t.Fatal(err)
	}
	if event.Type != "error" || event.Message != "simulation event exceeds the WebSocket message limit" {
		t.Fatalf("unexpected event: %+v", event)
	}
}

// The two paths differ in length: lexical DFS explores a first, while BFS
// reaches end through z. A single ant makes the chosen path unambiguous.
const algorithmMap = `1
##start
start 0 0
##end
end 4 0
a 1 0
b 2 0
c 3 0
z 2 1
start-a
a-b
b-c
c-end
start-z
z-end
`

func TestAlgorithmSelectionOverWebSocket(t *testing.T) {
	server := httptest.NewServer(transport.NewRouter())
	defer server.Close()

	for _, tc := range []struct {
		name      string
		algorithm string
		wantPath  []string
	}{
		{name: "default", wantPath: []string{"z", "end"}},
		{name: "optimal", algorithm: "optimal", wantPath: []string{"z", "end"}},
		{name: "bfs", algorithm: "bfs", wantPath: []string{"z", "end"}},
		{name: "dfs", algorithm: "dfs", wantPath: []string{"a", "b", "c", "end"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, err := dialWS(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			defer client.conn.Close()
			request := map[string]string{"map": algorithmMap}
			if tc.algorithm != "" {
				request["algorithm"] = tc.algorithm
			}
			if err := client.sendRequest(request); err != nil {
				t.Fatal(err)
			}
			initial, err := client.readEvent()
			if err != nil || initial.Type != "initial" {
				t.Fatalf("expected initial event, got %+v, error %v", initial, err)
			}
			from := "start"
			for i, to := range tc.wantPath {
				e, err := client.readEvent()
				if err != nil {
					t.Fatal(err)
				}
				if e.Type != "turn" || e.Turn != i+1 || len(e.Moves) != 1 || e.Moves[0].Ant != 1 || e.Moves[0].From != from || e.Moves[0].To != to {
					t.Fatalf("turn %d: got %+v, want ant 1 move %s -> %s", i+1, e, from, to)
				}
				from = to
			}
			complete, err := client.readEvent()
			if err != nil || complete.Type != "complete" || complete.Turns != len(tc.wantPath) {
				t.Fatalf("expected completion after %d turns, got %+v, error %v", len(tc.wantPath), complete, err)
			}
		})
	}
}

func TestUnknownAlgorithmReturnsError(t *testing.T) {
	server := httptest.NewServer(transport.NewRouter())
	defer server.Close()
	client, err := dialWS(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer client.conn.Close()
	if err := client.sendRequest(map[string]string{"map": algorithmMap, "algorithm": "unknown"}); err != nil {
		t.Fatal(err)
	}
	e, err := client.readEvent()
	if err != nil {
		t.Fatal(err)
	}
	if e.Type != "error" || !strings.Contains(strings.ToLower(e.Message), "algorithm") {
		t.Fatalf("expected algorithm error, got %+v", e)
	}
}
