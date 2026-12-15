package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
)

var (
	mu    sync.Mutex
	files = make(map[string][]byte)
)

func main() {
	_ = files
	l, err := net.Listen("unix", "@goshell-saf")
	if err != nil {
		panic(err)
	}
	fmt.Println("mock_saf listening on @goshell-saf")
	for {
		conn, _ := l.Accept()
		go handle(conn)
	}
}

func readToken(r *bufio.Reader, delim byte) (string, error) {
	var sb strings.Builder
	for {
		b, err := r.ReadByte()
		if err != nil {
			if sb.Len() == 0 {
				return "", err
			}
			return sb.String(), nil
		}
		if b == delim {
			if sb.Len() == 0 && delim == ' ' {
				continue // skip leading space only (not newline)
			}
			return sb.String(), nil
		}
		sb.WriteByte(b)
	}
}

func readNBytes(r io.Reader, n int) ([]byte, error) {
	buf := make([]byte, n)
	_, err := io.ReadFull(r, buf)
	return buf, err
}

func handle(c net.Conn) {
	defer c.Close()
	r := bufio.NewReader(c)
	w := bufio.NewWriter(c)
	for {
		op, err := readToken(r, ' ')
		if err != nil {
			return
		}
		relLenStr, err := readToken(r, ' ')
		if err != nil {
			fmt.Fprintf(w, "ERR bad request\n")
			w.Flush()
			return
		}
		relLen, _ := strconv.Atoi(strings.TrimSpace(relLenStr))
		relBytes, err := readNBytes(r, relLen)
		if err != nil {
			fmt.Fprintf(w, "ERR bad request\n")
			w.Flush()
			return
		}
		rel := string(relBytes)

		var off, size int
		if op == "READ" || op == "WRITE" {
			offStr, _ := readToken(r, ' ')
			lenStr, _ := readToken(r, '\n')
			off, _ = strconv.Atoi(strings.TrimSpace(offStr))
			size, _ = strconv.Atoi(strings.TrimSpace(lenStr))
		} else {
			readToken(r, '\n')
		}

		switch op {
		case "LIST":
			mu.Lock()
			fmt.Fprintf(w, "OK %d\n", len(files))
			for name, data := range files {
				fmt.Fprintf(w, "%s\t%d\t0\t0\n", name, len(data))
			}
			w.Flush()
			mu.Unlock()
		case "READ":
			mu.Lock()
			if data, ok := files[rel]; ok {
				end := off + size
				if end > len(data) { end = len(data) }
				chunk := data[off:end]
				fmt.Fprintf(w, "OK %d\n", len(chunk))
				w.Write(chunk)
			} else {
				fmt.Fprintf(w, "ERR not found\n")
			}
			w.Flush()
			mu.Unlock()
		case "WRITE":
			data, err := readNBytes(r, size)
			if err != nil {
				fmt.Fprintf(w, "ERR incomplete\n")
				w.Flush()
				return
			}
			mu.Lock()
			files[rel] = data
			mu.Unlock()
			fmt.Fprintf(w, "OK 0\n")
			w.Flush()
		default:
			fmt.Fprintf(w, "ERR unsupported\n")
			w.Flush()
		}
	}
}
