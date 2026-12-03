package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"dts2d/internal/config"
	"dts2d/internal/engine"
	"dts2d/internal/lobby"
	"dts2d/internal/store"
)

func main() {
	dataDir := flag.String("data", "./data", "path to normalized JSON game data directory")
	dbPath := flag.String("db", "./dts2d.db", "path to SQLite database file")
	addr := flag.String("addr", ":8080", "HTTP/WS listen address")
	imgDir := flag.String("img-dir", "../client/public/img", "path to static /img/ directory")
	webDir := flag.String("web-dir", "../client/dist", "path to built PixiJS/Vue client dist directory")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	gd, err := config.LoadAll(*dataDir)
	if err != nil {
		log.Fatalf("load config baseline failed: %v", err)
	}

	repo, err := store.OpenSQLite(ctx, *dbPath)
	if err != nil {
		log.Fatalf("open sqlite store failed: %v", err)
	}
	defer func() {
		if err := repo.Close(); err != nil {
			log.Printf("close store error: %v", err)
		}
	}()

	rooms := engine.NewRoomManager(ctx, gd, repo)
	defaultRoom := rooms.DefaultRoom()
	lobbySrv := lobby.NewServer(gd, repo, rooms, *imgDir, *webDir)

	originPolicy := "any (InsecureSkipVerify)"
	if !lobbySrv.WS.InsecureSkipVerify {
		if len(lobbySrv.WS.OriginPatterns) == 0 {
			originPolicy = "same-origin"
		} else {
			originPolicy = strings.Join(lobbySrv.WS.OriginPatterns, ",")
		}
	}
	log.Printf("WS config: compression=%s writeTimeout=%s originPolicy=%s",
		lobbySrv.WS.CompressionName, lobbySrv.WS.WriteTimeout, originPolicy)
	if lobbySrv.Auth.IsEphemeralSecret() {
		log.Printf("WARNING: DTS2D_AUTH_SECRET is not set; using ephemeral secret (player login sessions invalidate on restart)")
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           lobbySrv.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("PHPDTS-2D server listening on %s (30Hz defaultRoom=%s, maps=%d, npcs=%d, clubs=%d)",
			*addr, defaultRoom.ID, len(gd.Maps), len(gd.NPCs.NPCs), len(gd.Clubs.Clubs))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server error: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("http shutdown error: %v", err)
	}
}
