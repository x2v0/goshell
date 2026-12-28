package main

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// maxFrameSize — лимит payload одного фрейма (защита от OOM).
const maxFrameSize = 1 << 20 // 1 MiB

var wsBufPool = sync.Pool{
	New: func() any { return make([]byte, 0, 512) },
}

func wsAcceptKey(key string) string {
	h := sha1.Sum([]byte(key + wsGUID))
	return base64.StdEncoding.EncodeToString(h[:])
}

func wsHandshake(w http.ResponseWriter, r *http.Request) (net.Conn, *bufio.Reader, bool) {
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		http.Error(w, "upgrade required", http.StatusUpgradeRequired)
		return nil, nil, false
	}
	key := r.Header.Get("Sec-WebSocket-Key")
	if key == "" {
		http.Error(w, "missing Sec-WebSocket-Key", http.StatusBadRequest)
		return nil, nil, false
	}
	if !strings.EqualFold(r.Header.Get("Sec-WebSocket-Version"), "13") {
		http.Error(w, "unsupported websocket version", http.StatusUpgradeRequired)
		return nil, nil, false
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "hijack unsupported", http.StatusInternalServerError)
		return nil, nil, false
	}
	conn, rw, err := hj.Hijack()
	if err != nil {
		return nil, nil, false
	}
	resp := "HTTP/1.1 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + wsAcceptKey(key) + "\r\n\r\n"
	if _, err := conn.Write([]byte(resp)); err != nil {
		conn.Close()
		return nil, nil, false
	}
	return conn, rw.Reader, true
}

type wsFrame struct {
	fin     bool
	opcode  byte
	payload []byte
}

func wsReadFrame(r *bufio.Reader) (wsFrame, error) {
	var f wsFrame
	var hdr [2]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return f, err
	}
	f.fin = hdr[0]&0x80 != 0
	f.opcode = hdr[0] & 0x0f
	masked := hdr[1]&0x80 != 0
	ln := uint64(hdr[1] & 0x7f)
	switch ln {
	case 126:
		var b [2]byte
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return f, err
		}
		ln = uint64(binary.BigEndian.Uint16(b[:]))
	case 127:
		var b [8]byte
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return f, err
		}
		ln = binary.BigEndian.Uint64(b[:])
	}
	// overflow + лимит до make (loom: CVE-2020-27813)
	if ln > math.MaxInt32 || ln > maxFrameSize {
		return f, fmt.Errorf("frame too large: %d", ln)
	}
	var mask [4]byte
	if masked {
		if _, err := io.ReadFull(r, mask[:]); err != nil {
			return f, err
		}
	}
	// переиспользуем буфер из пула (wszero: zero-alloc)
	buf := wsBufPool.Get().([]byte)
	if cap(buf) < int(ln) {
		buf = make([]byte, ln)
	} else {
		buf = buf[:ln]
	}
	if _, err := io.ReadFull(r, buf); err != nil {
		wsBufPool.Put(buf[:0])
		return f, err
	}
	if masked {
		for i := range buf {
			buf[i] ^= mask[i%4]
		}
	}
	f.payload = buf
	return f, nil
}

// wsReadMessage читает одно сообщение, склеивая фрагменты (RFC 6455 §5.4).
// Control-фреймы (ping/pong/close) внутри фрагментации возвращаются сразу.
func wsReadMessage(r *bufio.Reader) (wsFrame, error) {
	f, err := wsReadFrame(r)
	if err != nil {
		return f, err
	}
	if f.fin || f.opcode >= 0x8 {
		return f, nil
	}
	firstOp := f.opcode
	buf := f.payload
	for {
		nf, err := wsReadFrame(r)
		if err != nil {
			return nf, err
		}
		if nf.opcode >= 0x8 {
			return nf, nil
		}
		if len(buf)+len(nf.payload) > maxFrameSize {
			return nf, fmt.Errorf("message too large: %d", len(buf)+len(nf.payload))
		}
		buf = append(buf, nf.payload...)
		if nf.fin {
			return wsFrame{fin: true, opcode: firstOp, payload: buf}, nil
		}
	}
}

func wsReleaseFrame(f wsFrame) {
	if f.payload != nil {
		wsBufPool.Put(f.payload[:0])
	}
}

func wsWriteFrame(w io.Writer, opcode byte, payload []byte) error {
	var hdr []byte
	hdr = append(hdr, 0x80|opcode)
	n := len(payload)
	switch {
	case n < 126:
		hdr = append(hdr, byte(n))
	case n < 65536:
		hdr = append(hdr, 126, byte(n>>8), byte(n))
	default:
		var b [8]byte
		binary.BigEndian.PutUint64(b[:], uint64(n))
		hdr = append(hdr, 127)
		hdr = append(hdr, b[:]...)
	}
	if _, err := w.Write(hdr); err != nil {
		return err
	}
	_, err := w.Write(payload)
	return err
}

// wsConn — сериализует запись (wmu) из горутины чтения и основного цикла.
type wsConn struct {
	conn net.Conn
	wmu  sync.Mutex
}

func (c *wsConn) write(opcode byte, payload []byte) error {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	return wsWriteFrame(c.conn, opcode, payload)
}

func (c *wsConn) closeWith(code uint16, reason string) {
	payload := make([]byte, 2+len(reason))
	binary.BigEndian.PutUint16(payload[:2], code)
	copy(payload[2:], reason)
	_ = c.write(0x8, payload)
	c.conn.Close()
}

func wsHandler(bus *Bus) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		conn, br, ok := wsHandshake(w, r)
		if !ok {
			return
		}
		ws := &wsConn{conn: conn}
		defer ws.conn.Close()

		topics := strings.Split(r.URL.Query().Get("topic"), ",")
		if len(topics) == 1 && topics[0] == "" {
			topics = []string{"*"}
		}
		var lastID int64
		if s := r.URL.Query().Get("lastId"); s != "" {
			fmt.Sscanf(s, "%d", &lastID)
		}
		ch, unsub := bus.Subscribe(topics, lastID)
		defer unsub()

		// ?read=0 — CloseRead: клиент только слушает, читающую горутину не запускаем.
		readEnabled := r.URL.Query().Get("read") != "0"
		done := make(chan struct{})
		if readEnabled {
			go func() {
				defer close(done)
				for {
					f, err := wsReadMessage(br)
					if err != nil {
						if strings.Contains(err.Error(), "too large") {
							ws.closeWith(1009, "message too big")
						}
						return
					}
					switch f.opcode {
					case 0x8: // close
						code := uint16(1000)
						reason := ""
						if len(f.payload) >= 2 {
							code = binary.BigEndian.Uint16(f.payload[:2])
							reason = string(f.payload[2:])
						}
						log.Printf("ws: client close code=%d reason=%q", code, reason)
						wsReleaseFrame(f)
						ws.closeWith(code, "")
						return
					case 0x9: // ping -> pong
						_ = ws.write(0xA, f.payload)
						wsReleaseFrame(f)
					case 0x1: // text -> echo
						_ = ws.write(0x1, f.payload)
						wsReleaseFrame(f)
					default:
						wsReleaseFrame(f)
					}
				}
			}()
		}

		ping := time.NewTicker(30 * time.Second)
		defer ping.Stop()
		for {
			select {
			case <-done:
				return
			case <-r.Context().Done():
				return
			case <-ping.C:
				if err := ws.write(0x9, nil); err != nil {
					return
				}
			case e := <-ch:
				b, _ := json.Marshal(e)
				if err := ws.write(0x1, b); err != nil {
					return
				}
			}
		}
	}
}
