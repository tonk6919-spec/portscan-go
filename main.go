package main

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"time"
)

func scanPort(host string, port int, timeout time.Duration) bool {
	address := net.JoinHostPort(host, strconv.Itoa(port))
	if conn, err := net.DialTimeout("tcp", address, timeout); err == nil {
		conn.Close()
		return true
	}

	return false

}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Пример запуска: go run main.go 8000")
		os.Exit(1)
	}

	for _, arg := range os.Args[1:] {
		port, err := strconv.Atoi(arg)
		if err != nil || port < 1 || port > 65535 {
			fmt.Fprintln(os.Stderr, arg, "Ошибочный порт")
			continue
		}
		b := scanPort("127.0.0.1", port, 2*time.Second)
		if b {
			fmt.Println(port, "Открыто")
		} else {
			fmt.Println(port, "Закрыто")
		}

	}

}
