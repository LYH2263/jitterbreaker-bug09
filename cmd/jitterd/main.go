package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/LYH2263/go-jitterbreaker"
	"github.com/LYH2263/go-jitterbreaker/internal/api"
)

func main() {
	addr := flag.String("addr", ":8222", "listen address")
	web := flag.String("web", "web", "static web directory")
	flag.Parse()
	reg := jitterbreaker.New()
	defer reg.Close()
	srv := api.New(reg, *web)
	go func() {
		log.Printf("jitterd 熔断聚合控制台监听 %s", *addr)
		if err := srv.ListenAndServe(*addr); err != nil {
			log.Printf("server stopped: %v", err)
		}
	}()
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch
	fmt.Println("shutting down")
}
