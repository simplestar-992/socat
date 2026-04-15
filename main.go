package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"time"
)

var (
	listenPort = flag.Int("l", 0, "Listen port")
	connect    = flag.String("c", "", "Connect to host:port")
	execmd     = flag.String("e", "", "Execute command")
	udp        = flag.Bool("u", false, "UDP mode")
)

func main() {
	flag.Parse()
	
	if *listenPort > 0 {
		listen(*listenPort)
	} else if *connect != "" {
		connectTo(*connect)
	}
}

func listen(port int) {
	proto := "tcp"
	if *udp { proto = "udp" }
	
	ln, err := net.Listen(proto, fmt.Sprintf(":%d", port))
	if err != nil { panic(err) }
	defer ln.Close()
	
	fmt.Printf("Listening on port %d (%s)\n", port, proto)
	
	for {
		conn, err := ln.Accept()
		if err != nil { continue }
		
		go handleConn(conn)
	}
}

func handleConn(conn net.Conn) {
	defer conn.Close()
	fmt.Printf("Connection from %s\n", conn.RemoteAddr())
	
	if *execmd != "" {
		io.Copy(conn, conn)
	} else {
		io.Copy(io.Discard, conn)
	}
}

func connectTo(target string) {
	proto := "tcp"
	if *udp { proto = "udp" }
	
	conn, err := net.Dial(proto, target)
	if err != nil { panic(err) }
	defer conn.Close()
	
	fmt.Printf("Connected to %s\n", target)
	
	done := make(chan bool)
	go func() { io.Copy(os.Stdout, conn); done <- true }()
	go func() { io.Copy(conn, os.Stdin); done <- true }()
	
	<-done
}
