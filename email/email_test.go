package email

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/clerk/clerk-sdk-go/v3"
	"github.com/clerk/clerk-sdk-go/v3/clerktest"
	"github.com/stretchr/testify/require"
)

type headerAssertingRoundTripper struct {
	t                  *testing.T
	wantIdempotencyKey string
	next               http.RoundTripper
}

func (rt *headerAssertingRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	rt.t.Helper()
	require.Equal(rt.t, rt.wantIdempotencyKey, req.Header.Get("Idempotency-Key"))
	return rt.next.RoundTrip(req)
}

func TestEmailSend(t *testing.T) {
	id := "ema_123"
	response := &clerktest.RoundTripper{
		T: t,
		In: json.RawMessage(`{
			"to": {"address": "admin@acme.com"},
			"from": {"address": "noreply@acme.com", "name": "Acme"},
			"reply_to": {"address": "support@acme.com", "name": "Acme Support"},
			"subject": "Hello",
			"html": "<p>hi</p>",
			"cc": ["team@acme.com"],
			"bcc": ["archive@acme.com"],
			"headers": {"X-Order-ID": "123"},
			"attachments": [{"filename": "receipt.txt", "content": "VG90YWw6ICQ1"}]
		}`),
		Out: json.RawMessage(`{
			"id": "ema_123",
			"object": "email",
			"from_email_name": "noreply",
			"to_email_address": "admin@acme.com",
			"subject": "Hello",
			"body": "<p>hi</p>",
			"status": "queued",
			"delivered_by_clerk": true
		}`),
		Path:   "/v1/email",
		Method: http.MethodPost,
	}
	clerk.SetBackend(clerk.NewBackend(&clerk.BackendConfig{
		HTTPClient: &http.Client{
			Transport: &headerAssertingRoundTripper{
				t:                  t,
				wantIdempotencyKey: "roadmap-notification-123",
				next:               response,
			},
		},
	}))

	email, err := Send(context.Background(), &SendParams{
		IdempotencyKey: "roadmap-notification-123",
		To:             Recipient{Address: "admin@acme.com"},
		From:           Mailbox{Address: "noreply@acme.com", Name: clerk.String("Acme")},
		ReplyTo:        &Mailbox{Address: "support@acme.com", Name: clerk.String("Acme Support")},
		Subject:        "Hello",
		HTML:           "<p>hi</p>",
		CC:             []string{"team@acme.com"},
		BCC:            []string{"archive@acme.com"},
		Headers:        map[string]string{"X-Order-ID": "123"},
		Attachments:    []Attachment{{Filename: "receipt.txt", Content: []byte("Total: $5")}},
	})
	require.NoError(t, err)
	require.Equal(t, id, email.ID)
	require.Equal(t, "email", email.Object)
	require.Equal(t, "admin@acme.com", email.ToEmailAddress)
	require.Equal(t, "queued", email.Status)
	require.True(t, email.DeliveredByClerk)
}

func TestMailboxNameSerialization(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value *string
		want  string
	}{
		{"omitted", nil, `{"address":"support@acme.com"}`},
		{"explicit empty", clerk.String(""), `{"address":"support@acme.com","name":""}`},
		{"unicode", clerk.String("Acme Équipe"), `{"address":"support@acme.com","name":"Acme Équipe"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(Mailbox{Address: "support@acme.com", Name: tc.value})
			require.NoError(t, err)
			require.JSONEq(t, tc.want, string(body))
		})
	}
}

func TestEmailSuppressionReason(t *testing.T) {
	clerk.SetBackend(clerk.NewBackend(&clerk.BackendConfig{
		HTTPClient: &http.Client{Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(`{"id":"ema_123","object":"email","status":"suppressed","delivered_by_clerk":false,"suppression_reason":"application_communication_lock"}`),
			Path:   "/v1/email/ema_123",
			Method: http.MethodGet,
		}},
	}))

	email, err := Get(context.Background(), "ema_123")
	require.NoError(t, err)
	require.Equal(t, "suppressed", email.Status)
	require.NotNil(t, email.SuppressionReason)
	require.Equal(t, "application_communication_lock", *email.SuppressionReason)
}

// TestEmailSendToUserID asserts the user_id recipient form serializes to
// {"to":{"user_id":...}} (no stray "address" key) and surfaces the server's
// resolved address plus the user/email_address linkage on the response.
func TestEmailSendToUserID(t *testing.T) {
	clerk.SetBackend(clerk.NewBackend(&clerk.BackendConfig{
		HTTPClient: &http.Client{
			Transport: &clerktest.RoundTripper{
				T: t,
				In: json.RawMessage(`{
					"to": {"user_id": "user_123"},
					"from": {"address": "noreply@acme.com"},
					"subject": "Hello",
					"html": "<p>hi</p>"
				}`),
				Out: json.RawMessage(`{
					"id": "ema_123",
					"object": "email",
					"from_email_name": "noreply",
					"to_email_address": "member@acme.com",
					"email_address_id": "idn_123",
					"user_id": "user_123",
					"subject": "Hello",
					"body": "<p>hi</p>",
					"status": "queued",
					"delivered_by_clerk": true
				}`),
				Path:   "/v1/email",
				Method: http.MethodPost,
			},
		},
	}))

	email, err := Send(context.Background(), &SendParams{
		To:      Recipient{UserID: "user_123"},
		From:    Mailbox{Address: "noreply@acme.com"},
		Subject: "Hello",
		HTML:    "<p>hi</p>",
	})
	require.NoError(t, err)
	require.Equal(t, "member@acme.com", email.ToEmailAddress)
	require.NotNil(t, email.UserID)
	require.Equal(t, "user_123", *email.UserID)
	require.NotNil(t, email.EmailAddressID)
	require.Equal(t, "idn_123", *email.EmailAddressID)
}

func TestEmailGet(t *testing.T) {
	clerk.SetBackend(clerk.NewBackend(&clerk.BackendConfig{
		HTTPClient: &http.Client{
			Transport: &clerktest.RoundTripper{
				T:      t,
				Out:    json.RawMessage(`{"id":"ema_123","object":"email","status":"accepted"}`),
				Path:   "/v1/email/ema_123",
				Method: http.MethodGet,
			},
		},
	}))

	email, err := Get(context.Background(), "ema_123")
	require.NoError(t, err)
	require.Equal(t, "ema_123", email.ID)
	require.Equal(t, "accepted", email.Status)
}

func TestEmailSendRequiresParams(t *testing.T) {
	_, err := (&Client{}).Send(context.Background(), nil)
	require.EqualError(t, err, "email: send params are required")
}

func TestEmailGetRequiresID(t *testing.T) {
	_, err := (&Client{}).Get(context.Background(), "")
	require.EqualError(t, err, "email: email ID is required")
}
