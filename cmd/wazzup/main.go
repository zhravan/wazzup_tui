package main

import (
 "context"
 "flag"
 "fmt"
 "log"
 "os"
 "os/signal"
 "path/filepath"
 "syscall"

 "github.com/zhravan/wazzup_tui/internal/app"
 "github.com/zhravan/wazzup_tui/internal/config"
 "github.com/zhravan/wazzup_tui/internal/storage"
 "github.com/zhravan/wazzup_tui/internal/whatsapp"
 "github.com/zhravan/wazzup_tui/internal/tui"
)

func main() {
 var showStatus bool
 flag.BoolVar(&showStatus, "status", false, "show local connection status")
 flag.Parse()

 cfg, err := config.Load()
 if err != nil { log.Fatal(err) }
 if err := os.MkdirAll(cfg.DataDir, 0700); err != nil { log.Fatal(err) }
 if err := os.MkdirAll(filepath.Join(cfg.DataDir, "media"), 0700); err != nil { log.Fatal(err) }

 db, err := storage.Open(filepath.Join(cfg.DataDir, "wazzup.db"))
 if err != nil { log.Fatal(err) }
 defer db.Close()
 if showStatus {
  fmt.Printf("Data directory: %s\nWhatsApp: not connected (start TUI to connect)\n", cfg.DataDir)
  return
 }

 ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
 defer stop()
 wa, err := whatsapp.New(ctx, cfg)
 if err != nil { log.Fatal(err) }
 defer wa.Close()

 application := app.New(db, wa)
 if err := tui.Run(ctx, application); err != nil { log.Fatal(err) }
}
