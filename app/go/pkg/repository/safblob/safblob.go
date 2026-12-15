//go:build rw
package safblob

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/x2v0/goshell/app/go/pkg/repository"
)

const defaultSocketName = "@goshell-saf"

type Repo struct {
	mu   sync.Mutex
	sock string
	conn net.Conn
	r    *bufio.Reader
	last time.Time
}

func New(ctx context.Context, url string) (*Repo, error) {
	return &Repo{sock: defaultSocketName, last: time.Now()}, nil
}

func (c *Repo) dialLocked(ctx context.Context) error {
	if c.conn != nil {
		return nil
	}
	d := net.Dialer{}
	conn, err := d.DialContext(ctx, "unix", c.sock)
	if err != nil {
		return fmt.Errorf("safblob: dial %s: %w", c.sock, err)
	}
	c.conn = conn
	c.r = bufio.NewReader(conn)
	return nil
}

func (c *Repo) closeLocked() {
	if c.conn != nil {
		_ = c.conn.Close()
		c.conn = nil
		c.r = nil
	}
}

func (c *Repo) withConn(ctx context.Context, fn func() error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.dialLocked(ctx); err != nil {
		return err
	}
	err := fn()
	if err == nil {
		return nil
	}
	c.closeLocked()
	if derr := c.dialLocked(ctx); derr != nil {
		return err
	}
	return fn()
}

func (c *Repo) readStatusLocked() (string, error) {
	resp, err := c.r.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("safblob: read: %w", err)
	}
	resp = strings.TrimSuffix(resp, "\n")
	switch {
	case strings.HasPrefix(resp, "OK "):
		return resp[len("OK "):], nil
	case strings.HasPrefix(resp, "ERR "):
		msg := resp[len("ERR "):]
		if strings.Contains(msg, "not found") {
			return "", repository.ErrNotFound
		}
		if strings.Contains(msg, "incomplete") {
			return "", repository.ErrIncomplete
		}
		return "", fmt.Errorf("safblob: %s", msg)
	default:
		return "", fmt.Errorf("safblob: malformed response: %q", resp)
	}
}

func (c *Repo) List(ctx context.Context, dir string) ([]repository.Entry, error) {
	var out []repository.Entry
	err := c.withConn(ctx, func() error {
		if _, werr := io.WriteString(c.conn, fmt.Sprintf("LIST %d %s\n", len(dir), dir)); werr != nil {
			return fmt.Errorf("safblob: write LIST: %w", werr)
		}
		header, rerr := c.readStatusLocked()
		if rerr != nil {
			return rerr
		}
		n, perr := strconv.Atoi(strings.TrimSpace(header))
		if perr != nil {
			return fmt.Errorf("safblob: bad LIST count %q: %w", header, perr)
		}
		out = make([]repository.Entry, 0, n)
		for i := 0; i < n; i++ {
			line, lerr := c.r.ReadString('\n')
			if lerr != nil {
				return fmt.Errorf("safblob: read LIST line %d: %w", i, lerr)
			}
			line = strings.TrimSuffix(line, "\n")
			parts := strings.Split(line, "\t")
			if len(parts) != 4 {
				return fmt.Errorf("safblob: bad LIST entry %q", line)
			}
			size, _ := strconv.ParseInt(parts[1], 10, 64)
			mt, _ := strconv.ParseInt(parts[2], 10, 64)
			path := parts[0]
			d := strings.TrimSuffix(dir, "/")
			if d != "" {
				path = d + "/" + parts[0]
			}
			out = append(out, repository.Entry{
				Path:    path,
				IsDir:   parts[3] == "1",
				Size:    size,
				ModTime: time.Unix(mt, 0),
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Repo) Get(ctx context.Context, path string) ([]byte, error) {
	var buf []byte
	var offset int64 = 0
	for {
		var chunk []byte
		err := c.withConn(ctx, func() error {
			if _, werr := io.WriteString(c.conn, fmt.Sprintf("READ %d %s %d 32768\n", len(path), path, offset)); werr != nil {
				return fmt.Errorf("safblob: write READ: %w", werr)
			}
			header, rerr := c.readStatusLocked()
			if rerr != nil {
				return rerr
			}
			n, perr := strconv.Atoi(strings.TrimSpace(header))
			if perr != nil {
				return fmt.Errorf("safblob: bad READ count %q: %w", header, perr)
			}
			chunk = make([]byte, n)
			if _, berr := io.ReadFull(c.r, chunk); berr != nil {
				return fmt.Errorf("safblob: read body: %w", berr)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		if len(chunk) == 0 {
			break
		}
		buf = append(buf, chunk...)
		offset += int64(len(chunk))
	}
	return buf, nil
}

func (c *Repo) Save(ctx context.Context, path string, data []byte) error {
	return c.withConn(ctx, func() error {
		if _, werr := io.WriteString(c.conn, fmt.Sprintf("WRITE %d %s 0 %d\n", len(path), path, len(data))); werr != nil {
			return fmt.Errorf("safblob: write WRITE: %w", werr)
		}
		if _, werr := c.conn.Write(data); werr != nil {
			return fmt.Errorf("safblob: write body: %w", werr)
		}
		_, rerr := c.readStatusLocked()
		return rerr
	})
}

func (c *Repo) Refresh() repository.RefreshResult { return repository.RefreshResult{Success: true} }

func (c *Repo) LastModified() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.last
}

func (c *Repo) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closeLocked()
	return nil
}

var _ repository.Repository = (*Repo)(nil)
