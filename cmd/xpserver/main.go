// Command xpserver shares a folder with the X-plore file manager.
package main

import (
	"flag"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/kondr1/xpserver/xplore"
)

func main() {
	dir := flag.String("dir", ".", "folder to share")
	port := flag.Int("port", xplore.DefaultPort, "TCP port")
	name := flag.String("name", "", "device name (default: host name)")
	pass := flag.String("pass", "", "password")
	write := flag.Bool("write", false, "allow upload, rename and delete")
	allow := flag.String("allow", "", "comma separated client IPs to accept (default: all)")
	flag.Parse()

	cfg := xplore.Config{Dir: *dir, Name: *name, Password: *pass, AllowWrite: *write, Log: log.Printf}
	if *allow != "" {
		cfg.AllowIPs = strings.Split(*allow, ",")
	}
	s, err := xplore.New(cfg)
	if err != nil {
		log.Fatal(err)
	}
	for _, a := range xplore.LocalAddrs() {
		log.Printf("http://%s:%d", a, *port)
	}
	srv := &http.Server{Addr: ":" + strconv.Itoa(*port), Handler: s, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
