package dns

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// DoH — DNS over HTTPS (Cloudflare 1.1.1.1). Резолвит через TCP/443 (тот же канал, что HTTPS).
// Нужен, когда UDP/53 заблокирован (мобильные сети, VPN split).
type DoH struct {
	client *http.Client
	mu     sync.RWMutex
	cache  map[string]cacheEntry
}

type cacheEntry struct {
	ip  string
	exp time.Time
}

const dohURL = "https://1.1.1.1/dns-query"

func NewDoH() *DoH {
	return &DoH{
		client: &http.Client{Timeout: 5 * time.Second},
		cache:  make(map[string]cacheEntry),
	}
}

// DialContext — для http.Transport: резолвит host через DoH, затем net.Dial.
// Fallback: обычный net.Dialer (системный резолвер), если DoH не сработал.
func (d *DoH) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	if ip := net.ParseIP(host); ip != nil {
		return (&net.Dialer{}).DialContext(ctx, network, addr)
	}
	ip, err := d.lookup(ctx, host)
	if err != nil {
		return (&net.Dialer{}).DialContext(ctx, network, addr)
	}
	return (&net.Dialer{}).DialContext(ctx, network, net.JoinHostPort(ip, port))
}

func (d *DoH) lookup(ctx context.Context, name string) (string, error) {
	d.mu.RLock()
	if e, ok := d.cache[name]; ok && time.Now().Before(e.exp) {
		d.mu.RUnlock()
		return e.ip, nil
	}
	d.mu.RUnlock()

	q := buildQuery(name)
	req, err := http.NewRequestWithContext(ctx, "POST", dohURL, bytes.NewReader(q))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/dns-message")
	req.Header.Set("Accept", "application/dns-message")
	resp, err := d.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("doh: status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	ip, err := parseA(body)
	if err != nil {
		return "", err
	}
	d.mu.Lock()
	d.cache[name] = cacheEntry{ip: ip, exp: time.Now().Add(5 * time.Minute)}
	d.mu.Unlock()
	return ip, nil
}

func buildQuery(name string) []byte {
	b := make([]byte, 0, 64)
	b = binary.BigEndian.AppendUint16(b, 0)      // ID (DoH: 0)
	b = binary.BigEndian.AppendUint16(b, 0x0100) // flags: RD
	b = binary.BigEndian.AppendUint16(b, 1)      // QDCOUNT
	b = binary.BigEndian.AppendUint16(b, 0)      // ANCOUNT
	b = binary.BigEndian.AppendUint16(b, 0)      // NSCOUNT
	b = binary.BigEndian.AppendUint16(b, 0)      // ARCOUNT
	for _, part := range strings.Split(name, ".") {
		b = append(b, byte(len(part)))
		b = append(b, part...)
	}
	b = append(b, 0)
	b = binary.BigEndian.AppendUint16(b, 1) // QTYPE A
	b = binary.BigEndian.AppendUint16(b, 1) // QCLASS IN
	return b
}

func parseA(resp []byte) (string, error) {
	if len(resp) < 12 {
		return "", fmt.Errorf("doh: short response")
	}
	qdcount := int(binary.BigEndian.Uint16(resp[4:6]))
	ancount := int(binary.BigEndian.Uint16(resp[6:8]))
	off := 12
	for i := 0; i < qdcount; i++ {
		var err error
		off, err = skipName(resp, off)
		if err != nil {
			return "", err
		}
		off += 4 // QTYPE + QCLASS
	}
	for i := 0; i < ancount; i++ {
		var err error
		off, err = skipName(resp, off)
		if err != nil {
			return "", err
		}
		if off+10 > len(resp) {
			return "", fmt.Errorf("doh: short answer")
		}
		typ := binary.BigEndian.Uint16(resp[off : off+2])
		rdlen := int(binary.BigEndian.Uint16(resp[off+8 : off+10]))
		off += 10
		if off+rdlen > len(resp) {
			return "", fmt.Errorf("doh: short rdata")
		}
		if typ == 1 && rdlen == 4 {
			return net.IP(resp[off : off+4]).String(), nil
		}
		off += rdlen
	}
	return "", fmt.Errorf("doh: no A record")
}

func skipName(b []byte, off int) (int, error) {
	for off < len(b) {
		if b[off]&0xC0 == 0xC0 {
			return off + 2, nil
		}
		if b[off] == 0 {
			return off + 1, nil
		}
		off += int(b[off]) + 1
	}
	return 0, fmt.Errorf("doh: bad name")
}
