package main

import (
	"log"
	"net"
	"net/http"
	"net/http/pprof"
	"runtime"
	"strconv"
	"time"
)

func configureHeapProfiler(port string) {
	if port == "" {
		runtime.MemProfileRate = 0
		return
	}

	number, err := strconv.ParseUint(port, 10, 16)
	if err != nil || number == 0 {
		runtime.MemProfileRate = 0
		log.Print("pprof disabled: KERNEL_PPROF_PORT must be a TCP port from 1 to 65535")
		return
	}
	listener, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.FormatUint(number, 10)))
	if err != nil {
		runtime.MemProfileRate = 0
		log.Printf("pprof disabled: %v", err)
		return
	}

	mux := http.NewServeMux()
	mux.Handle("GET 127.0.0.1/debug/pprof/heap", pprof.Handler("heap"))
	server := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	log.Printf("heap pprof listening on %s", listener.Addr())
	go func() {
		if err := server.Serve(listener); err != nil {
			log.Printf("heap pprof: %v", err)
		}
	}()
}
