package github

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/vinovest/sqlx"
)

// StarWebhook handles GitHub "star" webhook deliveries, awarding and revoking
// the "my-god-its-full-of-stars" cheevo.
//
// https://docs.github.com/en/webhooks/webhook-events-and-payloads#star
func StarWebhook(db *sqlx.DB) http.HandlerFunc {
	secret := os.Getenv("GITHUB_WEBHOOK_SECRET")
	if secret == "" {
		log.Print("GITHUB_WEBHOOK_SECRET is not set")
	}

	return func(w http.ResponseWriter, r *http.Request) {
		if secret == "" {
			http.Error(w, "webhook secret not configured", http.StatusServiceUnavailable)
			return
		}

		signature := r.Header.Get("X-Hub-Signature-256")
		if !strings.HasPrefix(signature, "sha256=") {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}

		got, err := hex.DecodeString(strings.TrimPrefix(signature, "sha256="))
		if err != nil {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}

		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
				return
			}

			http.Error(w, "failed to read body", http.StatusBadRequest)
			return
		}

		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write(body) // Hash.Write never returns an error.
		if !hmac.Equal(got, mac.Sum(nil)) {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}

		if r.Header.Get("X-Github-Event") != "star" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		var payload struct {
			Action    string     `json:"action"`
			StarredAt *time.Time `json:"starred_at"`
			Sender    struct {
				ID int `json:"id"`
			} `json:"sender"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			http.Error(w, "invalid payload", http.StatusBadRequest)
			return
		}

		switch payload.Action {
		case "created":
			earned := time.Now().UTC()
			if payload.StarredAt != nil {
				earned = *payload.StarredAt
			}

			_, err = db.Exec(
				`INSERT INTO cheevos (earned, user_id, cheevo)
				      SELECT              $1,      id, 'my-god-its-full-of-stars'
				        FROM users
				       WHERE id = $2
				ON CONFLICT DO NOTHING`,
				earned,
				payload.Sender.ID,
			)
		case "deleted":
			_, err = db.Exec(
				`DELETE FROM cheevos
				  WHERE cheevo = 'my-god-its-full-of-stars'
				    AND user_id = $1`,
				payload.Sender.ID,
			)
		default:
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if err != nil {
			log.Print(err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
