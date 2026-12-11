// Package ws implements the WebSocket transport used by the simulation API.
package ws

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const MaxMessageSize = 1 << 20
const writeTimeout = 10 * time.Second
const readTimeout = 60 * time.Second

// ErrClosed indicates that the WebSocket has closed.
var ErrClosed = errors.New("websocket closed")

// ErrMessageTooLarge indicates that an outgoing message exceeds MaxMessageSize.
var ErrMessageTooLarge = errors.New("websocket message too large")

// Conn represents one upgraded WebSocket. It supports one reader and concurrent writers.
type Conn struct {
	conn      net.Conn
	reader    *bufio.Reader
	writeMu   sync.Mutex
	closeSent bool // protected by writeMu
	closeOnce sync.Once
}

func hasToken(value, token string) bool {
	for _, part := range strings.Split(value, ",") {
		if strings.EqualFold(strings.TrimSpace(part), token) {
			return true
		}
	}
	return false
}

// Upgrade validates a client handshake and takes ownership of the connection.
// On failure it writes an HTTP error response if the connection was not hijacked.
func Upgrade(w http.ResponseWriter, r *http.Request) (*Conn, error) {
	bad := func(msg string, status int) (*Conn, error) { http.Error(w, msg, status); return nil, errors.New(msg) }
	if r.Method != http.MethodGet || !hasToken(r.Header.Get("Connection"), "upgrade") || !hasToken(r.Header.Get("Upgrade"), "websocket") {
		return bad("invalid websocket upgrade", http.StatusBadRequest)
	}
	if r.Header.Get("Sec-WebSocket-Version") != "13" {
		w.Header().Set("Sec-WebSocket-Version", "13")
		return bad("unsupported websocket version", http.StatusUpgradeRequired)
	}
	key := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	decoded, err := base64.StdEncoding.DecodeString(key)
	if err != nil || len(decoded) != 16 {
		return bad("invalid websocket key", http.StatusBadRequest)
	}
	h, ok := w.(http.Hijacker)
	if !ok {
		return bad("websocket upgrade unavailable", http.StatusInternalServerError)
	}
	nc, rw, err := h.Hijack()
	if err != nil {
		return nil, err
	}
	sum := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	_, err = fmt.Fprintf(rw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", base64.StdEncoding.EncodeToString(sum[:]))
	if err == nil {
		err = rw.Flush()
	}
	if err != nil {
		_ = nc.Close()
		return nil, err
	}
	return &Conn{conn: nc, reader: rw.Reader}, nil
}

func (c *Conn) writeFrame(opcode byte, payload []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if c.closeSent {
		if opcode == 8 {
			return nil
		}
		return ErrClosed
	}
	if opcode == 8 {
		c.closeSent = true
	}
	if err := c.conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return err
	}
	header := []byte{0x80 | opcode}
	switch n := len(payload); {
	case n < 126:
		header = append(header, byte(n))
	case n <= 65535:
		header = append(header, 126, byte(n>>8), byte(n))
	default:
		header = append(header, 127)
		var size [8]byte
		binary.BigEndian.PutUint64(size[:], uint64(n))
		header = append(header, size[:]...)
	}
	for _, data := range [][]byte{header, payload} {
		for len(data) != 0 {
			n, err := c.conn.Write(data)
			if err != nil {
				return err
			}
			if n == 0 {
				return io.ErrUnexpectedEOF
			}
			data = data[n:]
		}
	}
	return nil
}

// WriteJSON writes a single text message containing a JSON value.
func (c *Conn) WriteJSON(v any) error {
	payload, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if len(payload) > MaxMessageSize {
		return ErrMessageTooLarge
	}
	return c.writeFrame(1, payload)
}

func (c *Conn) protocolError(code uint16, message string) error {
	var payload [2]byte
	binary.BigEndian.PutUint16(payload[:], code)
	_ = c.writeFrame(8, payload[:])
	return errors.New(message)
}

// ReadJSON reads one JSON text message, responding to control frames along the way.
func (c *Conn) ReadJSON(v any) error {
	if err := c.conn.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
		return err
	}
	var message []byte
	fragmented := false
	for {
		var h [2]byte
		if _, err := io.ReadFull(c.reader, h[:]); err != nil {
			return err
		}
		fin, opcode := h[0]&0x80 != 0, h[0]&0x0f
		if h[0]&0x70 != 0 || h[1]&0x80 == 0 {
			return c.protocolError(1002, "invalid websocket frame")
		}
		n := uint64(h[1] & 0x7f)
		if n == 126 {
			var b [2]byte
			if _, err := io.ReadFull(c.reader, b[:]); err != nil {
				return err
			}
			n = uint64(binary.BigEndian.Uint16(b[:]))
			if n < 126 {
				return c.protocolError(1002, "invalid frame length")
			}
		} else if n == 127 {
			var b [8]byte
			if _, err := io.ReadFull(c.reader, b[:]); err != nil {
				return err
			}
			n = binary.BigEndian.Uint64(b[:])
			if n < 65536 || n>>63 != 0 {
				return c.protocolError(1002, "invalid frame length")
			}
		}
		control := opcode&8 != 0
		if control && (!fin || n > 125) {
			return c.protocolError(1002, "invalid control frame")
		}
		if n > MaxMessageSize || (!control && n > uint64(MaxMessageSize-len(message))) {
			return c.protocolError(1009, "websocket message too large")
		}
		var mask [4]byte
		if _, err := io.ReadFull(c.reader, mask[:]); err != nil {
			return err
		}
		payload := make([]byte, int(n))
		if _, err := io.ReadFull(c.reader, payload); err != nil {
			return err
		}
		for i := range payload {
			payload[i] ^= mask[i%4]
		}
		switch opcode {
		case 8:
			if len(payload) == 1 {
				return c.protocolError(1002, "invalid close frame")
			}
			if len(payload) >= 2 {
				code := binary.BigEndian.Uint16(payload[:2])
				if code < 1000 || code >= 5000 || code == 1004 || code == 1005 || code == 1006 || code == 1015 || (code >= 1016 && code < 3000) {
					return c.protocolError(1002, "invalid close code")
				}
			}
			if len(payload) >= 2 && !utf8.Valid(payload[2:]) {
				return c.protocolError(1007, "invalid close reason")
			}
			_ = c.writeFrame(8, payload)
			return ErrClosed
		case 9:
			if err := c.writeFrame(10, payload); err != nil {
				return err
			}
			continue
		case 10:
			continue
		case 1:
			if fragmented {
				return c.protocolError(1002, "unexpected text frame")
			}
		case 0:
			if !fragmented {
				return c.protocolError(1002, "unexpected continuation frame")
			}
		case 2:
			return c.protocolError(1003, "binary messages are not supported")
		default:
			return c.protocolError(1002, "unknown websocket opcode")
		}
		message = append(message, payload...)
		if !fin {
			fragmented = true
			continue
		}
		if !utf8.Valid(message) {
			return c.protocolError(1007, "invalid UTF-8 message")
		}
		return json.Unmarshal(message, v)
	}
}

// Close closes the network connection. It is safe to call more than once.
func (c *Conn) Close() error {
	var err error
	c.closeOnce.Do(func() {
		_ = c.writeFrame(8, []byte{0x03, 0xe8}) // normal closure
		err = c.conn.Close()
	})
	return err
}
