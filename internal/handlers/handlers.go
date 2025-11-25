package handlers

import (
	"context"
	"log"

	"github.com/coinselor/qubestr/internal/config"
	events "github.com/hypercore-one/hyperqube-events"
	"github.com/nbd-wtf/go-nostr"
)

type Handler struct {
	cfg *config.Config
}

func New(cfg *config.Config) *Handler {
	return &Handler{cfg: cfg}
}

func (h *Handler) ValidateKind(ctx context.Context, event *nostr.Event) (bool, string) {
	if err := events.ValidateKind(event); err != nil {
		return true, err.Error()
	}
	return false, ""
}

func (h *Handler) ValidateHyperSignalEvent(ctx context.Context, event *nostr.Event) (bool, string) {
	if event.Kind != events.KindHyperSignal {
		return false, ""
	}

	if err := events.ValidateHyperSignalEvent(event, h.cfg.AuthorizedPubKeys); err != nil {
		log.Printf("Event rejected. ID: %s, Kind: %d, Pubkey: %s, Reason: %s", event.ID, event.Kind, event.PubKey, err.Error())
		return true, err.Error()
	}

	return false, ""
}

func (h *Handler) ValidateActionAckEvent(ctx context.Context, event *nostr.Event) (bool, string) {
	if event.Kind != events.KindActionAck {
		return false, ""
	}

	if err := events.ValidateActionAckEvent(event); err != nil {
		log.Printf("Event rejected. ID: %s, Kind: %d, Pubkey: %s, Reason: %s", event.ID, event.Kind, event.PubKey, err.Error())
		return true, err.Error()
	}

	return false, ""
}
