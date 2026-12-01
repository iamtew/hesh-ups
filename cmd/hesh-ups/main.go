package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	dbPath := os.Getenv("HESH_UPS_DB")
	if dbPath == "" {
		dir := filepath.Join(os.Getenv("APPDATA"), "hesh-ups")
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
		dbPath = filepath.Join(dir, "hesh-ups.sqlite")
	}
	setupFileLog(dbPath)
	srv, err := NewServer(dbPath, version)
	if err != nil {
		log.Println(err)
		messageBox("hesh-ups", err.Error())
		os.Exit(1)
	}
	defer srv.Close()
	addr := srv.setting("bind") + ":" + srv.setting("port")
	if _, err := srv.Serve(addr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		log.Println(err)
		messageBox("hesh-ups", err.Error())
		os.Exit(1)
	}
	if os.Getenv("HESH_UPS_HTTP") == "1" {
		fmt.Fprintln(os.Stderr, "http "+addr)
		select {}
	}
	runTray(srv)
	return nil
}
