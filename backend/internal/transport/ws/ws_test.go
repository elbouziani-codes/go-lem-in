package ws

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func clientFrame(fin bool, opcode byte, data []byte) []byte {
	first := opcode
	if fin {
		first |= 0x80
	}
	frame := []byte{first}
	if len(data) < 126 {
		frame = append(frame, 0x80|byte(len(data)))
	} else {
		frame = append(frame, 0x80|126, byte(len(data)>>8), byte(len(data)))
	}
	key := []byte{1, 2, 3, 4}
	frame = append(frame, key...)
	for i, b := range data {
		frame = append(frame, b^key[i%4])
	}
	return frame
}

func TestUpgrade(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := Upgrade(w, r)
		if err == nil {
			defer c.Close()
			_ = c.WriteJSON(map[string]int{"value": 42})
		}
	}))
	defer s.Close()
	resp, err := http.Get(s.URL)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad handshake status = %d", resp.StatusCode)
	}
	conn, err := net.Dial("tcp", strings.TrimPrefix(s.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_, err = io.WriteString(conn, "GET / HTTP/1.1\r\nHost: test\r\nConnection: keep-alive, Upgrade\r\nUpgrade: websocket\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n\r\n")
	if err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(conn)
	response, err := http.ReadResponse(reader, nil)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 101 || response.Header.Get("Sec-WebSocket-Accept") != "s3pPLMBiTxaQ9kYGzzhZRbK+xOo=" {
		t.Fatalf("bad response: %#v", response)
	}
	header := make([]byte, 2)
	if _, err = io.ReadFull(reader, header); err != nil {
		t.Fatal(err)
	}
	payload := make([]byte, int(header[1]))
	if _, err = io.ReadFull(reader, payload); err != nil {
		t.Fatal(err)
	}
	var got map[string]int
	if header[0] != 0x81 || json.Unmarshal(payload, &got) != nil || got["value"] != 42 {
		t.Fatalf("invalid frame: %x %s", header, payload)
	}
}

func TestReadFragmentAndPing(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()
	_ = client.SetDeadline(time.Now().Add(time.Second * 2))
	c := &Conn{conn: server, reader: bufio.NewReader(server)}
	done := make(chan error, 1)
	go func() {
		var value map[string]string
		err := c.ReadJSON(&value)
		if err == nil && value["map"] != "ok" {
			t.Errorf("unexpected value %v", value)
		}
		done <- err
	}()
	if _, err := client.Write(clientFrame(false, 1, []byte(`{"map":`))); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Write(clientFrame(true, 9, []byte("p"))); err != nil {
		t.Fatal(err)
	}
	pong := make([]byte, 3)
	if _, err := io.ReadFull(client, pong); err != nil {
		t.Fatal(err)
	}
	if string(pong) != string([]byte{0x8a, 1, 'p'}) {
		t.Fatalf("bad pong: %x", pong)
	}
	if _, err := client.Write(clientFrame(true, 0, []byte(`"ok"}`))); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestRejectUnmaskedFrame(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()
	_ = client.SetDeadline(time.Now().Add(time.Second * 2))
	c := &Conn{conn: server, reader: bufio.NewReader(server)}
	done := make(chan error, 1)
	go func() { var value any; done <- c.ReadJSON(&value) }()
	if _, err := client.Write([]byte{0x81, 2}); err != nil {
		t.Fatal(err)
	}
	frame := make([]byte, 4)
	if _, err := io.ReadFull(client, frame); err != nil {
		t.Fatal(err)
	}
	if frame[0] != 0x88 || binary.BigEndian.Uint16(frame[2:]) != 1002 {
		t.Fatalf("invalid close: %x", frame)
	}
	if err := <-done; err == nil {
		t.Fatal("expected protocol error")
	}
}

func TestRejectOversizedFrame(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()
	_ = client.SetDeadline(time.Now().Add(time.Second * 2))
	c := &Conn{conn: server, reader: bufio.NewReader(server)}
	done := make(chan error, 1)
	go func() { var value any; done <- c.ReadJSON(&value) }()
	frame := []byte{0x81, 0xff, 0, 0, 0, 0, 0, 0x10, 0, 1}
	if _, err := client.Write(frame); err != nil {
		t.Fatal(err)
	}
	closeFrame := make([]byte, 4)
	if _, err := io.ReadFull(client, closeFrame); err != nil {
		t.Fatal(err)
	}
	if closeFrame[0] != 0x88 || binary.BigEndian.Uint16(closeFrame[2:]) != 1009 {
		t.Fatalf("invalid close: %x", closeFrame)
	}
	if err := <-done; err == nil {
		t.Fatal("expected oversized error")
	}
}

func TestWriteJSONRejectsOversizedMessage(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()
	c := &Conn{conn: server, reader: bufio.NewReader(server)}
	if err := c.WriteJSON(strings.Repeat("a", MaxMessageSize)); !errors.Is(err, ErrMessageTooLarge) {
		t.Fatalf("WriteJSON error = %v, want ErrMessageTooLarge", err)
	}
}

func TestCloseSendsNormalCloseFrame(t *testing.T) {
	server, client := net.Pipe()
	defer client.Close()
	_ = client.SetDeadline(time.Now().Add(2 * time.Second))
	c := &Conn{conn: server, reader: bufio.NewReader(server)}
	done := make(chan error, 1)
	go func() { done <- c.Close() }()
	frame := make([]byte, 4)
	if _, err := io.ReadFull(client, frame); err != nil {
		t.Fatal(err)
	}
	if frame[0] != 0x88 || frame[1] != 2 || binary.BigEndian.Uint16(frame[2:]) != 1000 {
		t.Fatalf("invalid close: %x", frame)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestReceivedCloseIsNotSentTwice(t *testing.T) {
	server, client := net.Pipe()
	defer client.Close()
	_ = client.SetDeadline(time.Now().Add(2 * time.Second))
	c := &Conn{conn: server, reader: bufio.NewReader(server)}
	done := make(chan error, 1)
	go func() { var value any; err := c.ReadJSON(&value); _ = c.Close(); done <- err }()
	if _, err := client.Write(clientFrame(true, 8, []byte{0x03, 0xe8})); err != nil {
		t.Fatal(err)
	}
	frame := make([]byte, 4)
	if _, err := io.ReadFull(client, frame); err != nil {
		t.Fatal(err)
	}
	if frame[0] != 0x88 || frame[1] != 2 || binary.BigEndian.Uint16(frame[2:]) != 1000 {
		t.Fatalf("invalid close: %x", frame)
	}
	if err := <-done; err != ErrClosed {
		t.Fatalf("ReadJSON error = %v", err)
	}
	var extra [1]byte
	if _, err := client.Read(extra[:]); err != io.EOF {
		t.Fatalf("expected EOF, got %v", err)
	}
}
