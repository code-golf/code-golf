package github

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql/driver"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/vinovest/sqlx"
)

const (
	insertCheevoSQL = `INSERT INTO cheevos (earned, user_id, cheevo)
		SELECT $1, id, 'my-god-its-full-of-stars'
		FROM users
		WHERE id = $2
		ON CONFLICT DO NOTHING`

	deleteCheevoSQL = `DELETE FROM cheevos
		WHERE cheevo = 'my-god-its-full-of-stars'
		AND user_id = $1`

	// maxBodySize mirrors the limit enforced with http.MaxBytesReader.
	maxBodySize = 1 << 20
)

// timeNearNow matches a time.Time within one minute of time.Now().
type timeNearNow struct{}

func (timeNearNow) Match(v driver.Value) bool {
	ts, ok := v.(time.Time)
	if !ok {
		return false
	}

	now := time.Now()
	return !ts.Before(now.Add(-time.Minute)) && !ts.After(now.Add(time.Minute))
}

func TestStarWebhook(t *testing.T) {
	const testSecret = "test-secret"

	tests := []struct {
		name        string
		secret      string
		event       string
		body        string
		badSig      bool
		omitSig     bool
		sigOverride string
		deliveries  int
		wantStatus  int
		expectation func(sqlmock.Sqlmock)
	}{
		{
			name:       "created",
			secret:     testSecret,
			event:      "star",
			body:       `{"action":"created","starred_at":"2026-01-02T03:04:05Z","sender":{"id":123}}`,
			wantStatus: http.StatusNoContent,
			expectation: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(insertCheevoSQL).
					WithArgs(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), 123).
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
		},
		{
			name:       "created with null starred_at",
			secret:     testSecret,
			event:      "star",
			body:       `{"action":"created","starred_at":null,"sender":{"id":123}}`,
			wantStatus: http.StatusNoContent,
			expectation: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(insertCheevoSQL).
					WithArgs(timeNearNow{}, 123).
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
		},
		{
			name:       "duplicate created deliveries",
			secret:     testSecret,
			event:      "star",
			body:       `{"action":"created","starred_at":"2026-01-02T03:04:05Z","sender":{"id":123}}`,
			deliveries: 2,
			wantStatus: http.StatusNoContent,
			expectation: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(insertCheevoSQL).
					WithArgs(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), 123).
					WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec(insertCheevoSQL).
					WithArgs(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), 123).
					WillReturnResult(sqlmock.NewResult(0, 0))
			},
		},
		{
			name:       "deleted",
			secret:     testSecret,
			event:      "star",
			body:       `{"action":"deleted","starred_at":null,"sender":{"id":123}}`,
			wantStatus: http.StatusNoContent,
			expectation: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(deleteCheevoSQL).
					WithArgs(123).
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
		},
		{
			name:       "unknown action",
			secret:     testSecret,
			event:      "star",
			body:       `{"action":"edited","sender":{"id":123}}`,
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "other event",
			secret:     testSecret,
			event:      "issues",
			body:       `{"action":"opened"}`,
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "ping event",
			secret:     testSecret,
			event:      "ping",
			body:       `{"zen":"Keep it logically awesome."}`,
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "bad signature",
			secret:     testSecret,
			event:      "star",
			body:       `{"action":"created","sender":{"id":123}}`,
			badSig:     true,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:        "bad signature hex",
			secret:      testSecret,
			event:       "star",
			body:        `{"action":"created","sender":{"id":123}}`,
			sigOverride: "sha256=zz",
			wantStatus:  http.StatusUnauthorized,
		},
		{
			name:        "wrong signature prefix",
			secret:      testSecret,
			event:       "star",
			body:        `{"action":"created","sender":{"id":123}}`,
			sigOverride: "sha1=deadbeef",
			wantStatus:  http.StatusUnauthorized,
		},
		{
			name:       "missing signature",
			secret:     testSecret,
			event:      "star",
			body:       `{"action":"created","sender":{"id":123}}`,
			omitSig:    true,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "missing secret",
			secret:     "",
			event:      "star",
			body:       `{"action":"created","sender":{"id":123}}`,
			wantStatus: http.StatusServiceUnavailable,
		},
		{
			name:       "invalid json",
			secret:     testSecret,
			event:      "star",
			body:       `{`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "body too large",
			secret:     testSecret,
			event:      "star",
			body:       strings.Repeat("a", maxBodySize+1),
			wantStatus: http.StatusRequestEntityTooLarge,
		},
		{
			name:       "database error on created",
			secret:     testSecret,
			event:      "star",
			body:       `{"action":"created","starred_at":"2026-01-02T03:04:05Z","sender":{"id":123}}`,
			wantStatus: http.StatusInternalServerError,
			expectation: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(insertCheevoSQL).
					WithArgs(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), 123).
					WillReturnError(errors.New("boom"))
			},
		},
		{
			name:       "database error on deleted",
			secret:     testSecret,
			event:      "star",
			body:       `{"action":"deleted","starred_at":null,"sender":{"id":123}}`,
			wantStatus: http.StatusInternalServerError,
			expectation: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(deleteCheevoSQL).
					WithArgs(123).
					WillReturnError(errors.New("boom"))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB, mock, err := sqlmock.New(
				sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual),
			)
			if err != nil {
				t.Fatalf("sqlmock.New: %v", err)
			}
			defer mockDB.Close()

			if tt.expectation != nil {
				tt.expectation(mock)
			}

			t.Setenv("GITHUB_WEBHOOK_SECRET", tt.secret)
			handler := StarWebhook(sqlx.NewDb(mockDB, "sqlmock"))

			deliveries := tt.deliveries
			if deliveries == 0 {
				deliveries = 1
			}

			for range deliveries {
				req := httptest.NewRequest(
					http.MethodPost,
					"/webhook/github",
					strings.NewReader(tt.body),
				)
				req.Header.Set("X-Github-Event", tt.event)
				switch {
				case tt.omitSig:
				case tt.sigOverride != "":
					req.Header.Set("X-Hub-Signature-256", tt.sigOverride)
				case tt.badSig:
					req.Header.Set(
						"X-Hub-Signature-256",
						signWebhook(tt.secret+"-wrong", tt.body),
					)
				default:
					req.Header.Set(
						"X-Hub-Signature-256",
						signWebhook(tt.secret, tt.body),
					)
				}

				w := httptest.NewRecorder()
				handler.ServeHTTP(w, req)

				if w.Code != tt.wantStatus {
					t.Errorf("status = %d; want %d", w.Code, tt.wantStatus)
				}
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unmet expectations: %v", err)
			}
		})
	}
}

func signWebhook(secret, body string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(body))
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}
