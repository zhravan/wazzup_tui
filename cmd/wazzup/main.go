package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/zhravan/wazzup_tui/internal/app"
	"github.com/zhravan/wazzup_tui/internal/config"
	"github.com/zhravan/wazzup_tui/internal/storage"
	"github.com/zhravan/wazzup_tui/internal/tui"
	"github.com/zhravan/wazzup_tui/internal/whatsapp"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
)

var version = "dev"

func main() {
	status := flag.Bool("status", false, "show local connection status")
	search := flag.String("search", "", "search locally synced messages")
	showVersion := flag.Bool("version", false, "print version")
	logout := flag.Bool("logout", false, "unlink this WhatsApp linked device")
	archived := flag.Bool("archived", false, "include archived chats in inbox")
	flag.Parse()
	if *showVersion {
		fmt.Println("wazzup", version)
		return
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if err = config.EnsurePrivateDir(cfg.DataDir); err != nil {
		log.Fatal(err)
	}
	db, err := storage.Open(filepath.Join(cfg.DataDir, "wazzup.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if *search != "" {
		hits, err := db.Search(*search, 100)
		if err != nil {
			log.Fatal(err)
		}
		for _, m := range hits {
			fmt.Printf("%s  %s  %s\n", m.Timestamp.Format("2006-01-02 15:04"), m.ChatJID, m.Body)
		}
		return
	}
	if *status {
		fmt.Printf("Data directory: %s\nSession database: %s\n", cfg.DataDir, cfg.SessionDB)
		_, plainErr := os.Stat(cfg.SessionDB)
		_, encErr := os.Stat(cfg.SessionDB + ".enc")
		if os.IsNotExist(plainErr) && os.IsNotExist(encErr) {
			fmt.Println("WhatsApp: not paired")
		} else {
			fmt.Println("WhatsApp: session store present (connection not checked)")
		}
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	wa, err := whatsapp.New(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer wa.Close()
	if *logout {
		if !wa.IsLoggedIn() {
			fmt.Println("No linked WhatsApp session found.")
			return
		}
		if err := wa.Logout(ctx); err != nil {
			log.Fatal(err)
		}
		fmt.Println("WhatsApp linked device logged out.")
		return
	}
	application := app.New(db, wa, cfg.DataDir)
	if err := tui.Run(ctx, application, *archived); err != nil && !strings.Contains(err.Error(), "program was killed") {
		log.Fatal(err)
	}
}
