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

func handle(c net.Conn) {
	defer c.Close()
	r := bufio.NewReader(c)
	w := bufio.NewWriter(c)
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		parts := strings.Split(strings.TrimSpace(line), " ")
		switch parts[0] {
		case "LIST":
			mu.Lock()
			fmt.Fprintf(w, "OK 1\n")
			fmt.Fprintf(w, "test.md\t5\t0\t0\n")
			w.Flush()
			mu.Unlock()
		case "READ":
			mu.Lock()
			rel := parts[1]
			if data, ok := files[rel]; ok {
				fmt.Fprintf(w, "OK %d\n", len(data))
				w.Write(data)
			} else {
				fmt.Fprintf(w, "ERR not found\n")
			}
			w.Flush()
			mu.Unlock()
		case "WRITE":
			rel := parts[1]
			size, _ := strconv.Atoi(parts[3])
			data := make([]byte, size)
			io.ReadFull(r, data)
			mu.Lock()
			files[rel] = data
			mu.Unlock()
			fmt.Fprintf(w, "OK 0\n")
			w.Flush()
		default:
			fmt.Fprintf(w, "ERR unknown\n")
			w.Flush()
		}
	}
}
