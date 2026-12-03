package websocket

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
)

const magic = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

type Conn struct {
	net.Conn
	mu sync.Mutex
}

func Upgrade(w http.ResponseWriter, r *http.Request) (*Conn, error) {
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		return nil, errors.New("upgrade required")
	}
	key := r.Header.Get("Sec-WebSocket-Key")
	if key == "" {
		return nil, errors.New("missing websocket key")
	}
	h, ok := w.(http.Hijacker)
	if !ok {
		return nil, errors.New("hijacking unsupported")
	}
	c, rw, err := h.Hijack()
	if err != nil {
		return nil, err
	}
	sum := sha1.Sum([]byte(key + magic))
	accept := base64.StdEncoding.EncodeToString(sum[:])
	_, err = rw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + accept + "\r\n\r\n")
	if err == nil {
		err = rw.Flush()
	}
	if err != nil {
		c.Close()
		return nil, err
	}
	return &Conn{Conn: c}, nil
}
func (c *Conn) WriteJSON(payload []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	header := []byte{0x81}
	n := len(payload)
	switch {
	case n < 126:
		header = append(header, byte(n))
	case n <= 65535:
		header = append(header, 126, 0, 0)
		binary.BigEndian.PutUint16(header[len(header)-2:], uint16(n))
	default:
		header = append(header, 127, 0, 0, 0, 0, 0, 0, 0, 0)
		binary.BigEndian.PutUint64(header[len(header)-8:], uint64(n))
	}
	if _, err := c.Write(header); err != nil {
		return err
	}
	_, err := c.Write(payload)
	return err
}
func (c *Conn) WaitForClose() error {
	r := bufio.NewReader(c)
	for {
		b, err := r.ReadByte()
		if err != nil {
			return err
		}
		opcode := b & 0xf
		lengthByte, err := r.ReadByte()
		if err != nil {
			return err
		}
		masked := lengthByte&0x80 != 0
		n := int64(lengthByte & 0x7f)
		if n == 126 {
			var x uint16
			if err = binary.Read(r, binary.BigEndian, &x); err != nil {
				return err
			}
			n = int64(x)
		} else if n == 127 {
			var x uint64
			if err = binary.Read(r, binary.BigEndian, &x); err != nil {
				return err
			}
			n = int64(x)
		}
		if n > 1<<20 {
			return errors.New("websocket frame too large")
		}
		var mask [4]byte
		if masked {
			if _, err = io.ReadFull(r, mask[:]); err != nil {
				return err
			}
		}
		if _, err = io.CopyN(io.Discard, r, n); err != nil {
			return err
		}
		if opcode == 8 {
			return nil
		}
	}
}
