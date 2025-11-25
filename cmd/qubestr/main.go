package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/coinselor/qubestr/internal/config"
	"github.com/coinselor/qubestr/internal/handlers"
	"github.com/fiatjaf/eventstore/postgresql"
	"github.com/fiatjaf/khatru"
)

func main() {
	cfg := config.Load()

	relay := khatru.NewRelay()

	dbURL := fmt.Sprintf(
		"postgresql://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
		cfg.DBSSLMode,
	)

	db := postgresql.PostgresBackend{
		DatabaseURL:      dbURL,
		QueryLimit:       cfg.DBQueryLimit,
		KeepRecentEvents: cfg.DBKeepRecentEvents,
	}

	if err := db.Init(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	relay.StoreEvent = append(relay.StoreEvent, db.SaveEvent)
	relay.QueryEvents = append(relay.QueryEvents, db.QueryEvents)
	relay.DeleteEvent = append(relay.DeleteEvent, db.DeleteEvent)
	relay.ReplaceEvent = append(relay.ReplaceEvent, db.ReplaceEvent)
	relay.CountEvents = append(relay.CountEvents, db.CountEvents)

	// Relay information (NIP-11)
	relay.Info.Name = cfg.RelayName
	relay.Info.Description = cfg.RelayDescription
	relay.Info.PubKey = cfg.RelayPubKey
	relay.Info.SupportedNIPs = []any{1, 11, 33}

	h := handlers.New(cfg)

	relay.RejectEvent = append(relay.RejectEvent,
		h.ValidateKind,
		h.ValidateHyperSignalEvent,
		h.ValidateActionAckEvent,
	)

	mux := relay.Router()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<h1>Qubestr Nostr Relay</h1>
<p>Specialized relay for hyperqube custom events (kinds 33321 and 3333)</p>`)
	})

	listenAddr := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)

	fmt.Printf("Starting Qubestr relay on %s\n", listenAddr)
	if err := http.ListenAndServe(listenAddr, relay); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
