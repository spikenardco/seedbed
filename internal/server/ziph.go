package server

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	ziph "github.com/spikenardco/ziph-go"
)

func ziphWebhook(secret string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			status := http.StatusBadRequest
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				status = http.StatusRequestEntityTooLarge
			}
			http.Error(w, "could not read webhook body", status)
			return
		}
		if err := ziph.VerifyWebhook(body, r.Header, secret); err != nil {
			http.Error(w, "invalid webhook signature or timestamp", http.StatusUnauthorized)
			return
		}
		var event ziph.MessageReceivedEvent
		if err := json.Unmarshal(body, &event); err != nil || event.Version != 1 || event.Event != "message.received" || event.ID == "" || event.ChannelID == "" || event.Message.Sender == "" {
			http.Error(w, "invalid message.received event", http.StatusBadRequest)
			return
		}
		if _, err := time.Parse(time.RFC3339Nano, event.Timestamp); err != nil {
			http.Error(w, "invalid event timestamp", http.StatusBadRequest)
			return
		}
		// No business effects here. Add durable event-ID deduplication before introducing any.
		w.WriteHeader(http.StatusNoContent)
	})
}
