package user

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/clerk/clerk-sdk-go/v2/clerktest"
	emailpkg "github.com/clerk/clerk-sdk-go/v2/email"
	"github.com/stretchr/testify/require"
)

func TestUserClientCreate(t *testing.T) {
	t.Parallel()
	id := "user_123"
	username := "username"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			In:     json.RawMessage(fmt.Sprintf(`{"username":"%s"}`, username)),
			Out:    json.RawMessage(fmt.Sprintf(`{"id":"%s","username":"%s"}`, id, username)),
			Method: http.MethodPost,
			Path:   "/v1/users",
		},
	}
	client := NewClient(config)
	user, err := client.Create(context.Background(), &CreateParams{
		Username: clerk.String(username),
	})
	require.NoError(t, err)
	require.Equal(t, id, user.ID)
	require.Equal(t, username, *user.Username)
}

func TestUserClientCreate_WithLocale(t *testing.T) {
	t.Parallel()
	id := "user_123"
	username := "username"
	locale := "en-US"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			In:     json.RawMessage(fmt.Sprintf(`{"username":"%s","locale":"%s"}`, username, locale)),
			Out:    json.RawMessage(fmt.Sprintf(`{"id":"%s","username":"%s","locale":"%s"}`, id, username, locale)),
			Method: http.MethodPost,
			Path:   "/v1/users",
		},
	}
	client := NewClient(config)
	user, err := client.Create(context.Background(), &CreateParams{
		Username: clerk.String(username),
		Locale:   clerk.String(locale),
	})
	require.NoError(t, err)
	require.Equal(t, id, user.ID)
	require.Equal(t, username, *user.Username)
	require.Equal(t, locale, *user.Locale)
}

func TestUserClientCreate_WithTimezone(t *testing.T) {
	t.Parallel()
	id := "user_123"
	timezone := "America/New_York"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			In:     json.RawMessage(fmt.Sprintf(`{"timezone":"%s"}`, timezone)),
			Out:    json.RawMessage(fmt.Sprintf(`{"id":"%s","timezone":"%s"}`, id, timezone)),
			Method: http.MethodPost,
			Path:   "/v1/users",
		},
	}
	client := NewClient(config)
	user, err := client.Create(context.Background(), &CreateParams{
		Timezone: clerk.String(timezone),
	})
	require.NoError(t, err)
	require.Equal(t, id, user.ID)
	require.Equal(t, timezone, *user.Timezone)
}

func TestUserClientCreate_WithSkipRestrictionChecks(t *testing.T) {
	t.Parallel()
	id := "user_123"
	email := "blocked@example.com"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			In:     json.RawMessage(fmt.Sprintf(`{"email_address":["%s"],"skip_restriction_checks":true}`, email)),
			Out:    json.RawMessage(fmt.Sprintf(`{"id":"%s"}`, id)),
			Method: http.MethodPost,
			Path:   "/v1/users",
		},
	}
	client := NewClient(config)
	user, err := client.Create(context.Background(), &CreateParams{
		EmailAddresses:        &[]string{email},
		SkipRestrictionChecks: clerk.Bool(true),
	})
	require.NoError(t, err)
	require.Equal(t, id, user.ID)
}

// Omitting the field must leave it out of the payload entirely, so an
// unrelated create can't be read as asking for an exemption.
func TestUserClientCreate_WithoutSkipRestrictionChecks(t *testing.T) {
	t.Parallel()
	id := "user_123"
	email := "user@example.com"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			In:     json.RawMessage(fmt.Sprintf(`{"email_address":["%s"]}`, email)),
			Out:    json.RawMessage(fmt.Sprintf(`{"id":"%s"}`, id)),
			Method: http.MethodPost,
			Path:   "/v1/users",
		},
	}
	client := NewClient(config)
	user, err := client.Create(context.Background(), &CreateParams{
		EmailAddresses: &[]string{email},
	})
	require.NoError(t, err)
	require.Equal(t, id, user.ID)
}

func TestUserClientList_Request(t *testing.T) {
	t.Parallel()
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Method: http.MethodGet,
			Query: &url.Values{
				"limit":                  []string{"1"},
				"offset":                 []string{"2"},
				"order_by":               []string{"-created_at"},
				"email_address":          []string{"foo@bar.com", "baz@bar.com"},
				"organization_id":        []string{"org_123", "org_456"},
				"email_address_query":    []string{"@bar.com"},
				"name_query":             []string{"foobar"},
				"created_at_before":      []string{"1730333164378"},
				"created_at_after":       []string{"1730333164378"},
				"last_active_at_before":  []string{"1730333164378"},
				"last_active_at_after":   []string{"1730333164378"},
				"last_sign_in_at_before": []string{"1730333164378"},
				"last_sign_in_at_after":  []string{"1730333164378"},
				"banned":                 []string{"false"},
			},
		},
	}
	client := NewClient(config)
	params := &ListParams{
		EmailAddresses:    []string{"foo@bar.com", "baz@bar.com"},
		OrderBy:           clerk.String("-created_at"),
		OrganizationIDs:   []string{"org_123", "org_456"},
		EmailAddressQuery: clerk.String("@bar.com"),
		NameQuery:         clerk.String("foobar"),
	}
	params.Limit = clerk.Int64(1)
	params.Offset = clerk.Int64(2)
	params.CreatedAtBefore = clerk.Int64(1730333164378)
	params.CreatedAtAfter = clerk.Int64(1730333164378)
	params.LastActiveAtBefore = clerk.Int64(1730333164378)
	params.LastActiveAtAfter = clerk.Int64(1730333164378)
	params.LastSignInAtBefore = clerk.Int64(1730333164378)
	params.LastSignInAtAfter = clerk.Int64(1730333164378)
	params.Banned = clerk.Bool(false)
	_, err := client.List(context.Background(), params)
	require.NoError(t, err)
}

func TestUserClientList_Response(t *testing.T) {
	t.Parallel()
	usersJSON := `[{"object":"user","id":"user_123"}]`
	countJSON := `{"object":"total_count","total_count":5}`
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "count") {
			_, err := w.Write([]byte(countJSON))
			require.NoError(t, err)
			return
		}
		_, err := w.Write([]byte(usersJSON))
		require.NoError(t, err)
	}))
	defer ts.Close()

	config := &clerk.ClientConfig{}
	config.URL = clerk.String(ts.URL)
	config.HTTPClient = ts.Client()
	client := NewClient(config)
	list, err := client.List(context.Background(), &ListParams{})
	require.NoError(t, err)
	require.Equal(t, int64(5), list.TotalCount)
	require.Equal(t, 1, len(list.Users))
	require.Equal(t, "user_123", list.Users[0].ID)
}

func TestUserClientListWithoutCount(t *testing.T) {
	t.Parallel()
	config := &clerk.ClientConfig{}
	// The transport fails the test on any request but GET /v1/users, so a
	// call to GET /v1/users/count would fail here.
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(`[{"object":"user","id":"user_123","username":"user1"},{"object":"user","id":"user_456","username":"user2"}]`),
			Method: http.MethodGet,
			Path:   "/v1/users",
			Query: &url.Values{
				"limit":         []string{"2"},
				"order_by":      []string{"-created_at"},
				"email_address": []string{"foo@bar.com"},
			},
		},
	}
	client := NewClient(config)
	params := &ListParams{
		EmailAddresses: []string{"foo@bar.com"},
		OrderBy:        clerk.String("-created_at"),
	}
	params.Limit = clerk.Int64(2)
	users, err := client.ListWithoutCount(context.Background(), params)
	require.NoError(t, err)
	require.Equal(t, 2, len(users))
	require.Equal(t, "user_123", users[0].ID)
	require.Equal(t, "user_456", users[1].ID)
	require.Equal(t, "user1", *users[0].Username)
	require.Equal(t, "user2", *users[1].Username)
}

func TestUserClientListWithoutCount_NilParams(t *testing.T) {
	t.Parallel()
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(`[{"object":"user","id":"user_123"}]`),
			Method: http.MethodGet,
			Path:   "/v1/users",
		},
	}
	client := NewClient(config)
	users, err := client.ListWithoutCount(context.Background(), nil)
	require.NoError(t, err)
	require.Len(t, users, 1)
	require.Equal(t, "user_123", users[0].ID)
}

func TestUserClientCount(t *testing.T) {
	t.Parallel()
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(`{"object":"total_count","total_count":10}`),
			Method: http.MethodGet,
			Path:   "/v1/users/count",
			Query: &url.Values{
				"limit":         []string{"1"},
				"offset":        []string{"2"},
				"order_by":      []string{"-created_at"},
				"email_address": []string{"foo@bar.com", "baz@bar.com"},
			},
		},
	}
	client := NewClient(config)
	params := &ListParams{
		EmailAddresses: []string{"foo@bar.com", "baz@bar.com"},
		OrderBy:        clerk.String("-created_at"),
	}
	params.Limit = clerk.Int64(1)
	params.Offset = clerk.Int64(2)
	totalCount, err := client.Count(context.Background(), params)
	require.NoError(t, err)
	require.Equal(t, "total_count", totalCount.Object)
	require.Equal(t, int64(10), totalCount.TotalCount)
}

func TestUserClientSearch_FullParams_SendsCursorModeQuery(t *testing.T) {
	t.Parallel()
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Method: http.MethodGet,
			Path:   "/v1/users",
			Query: &url.Values{
				"pagination":       []string{"cursor"},
				"email_address":    []string{"foo@bar.com", "baz@bar.com"},
				"provider":         []string{"oauth_google"},
				"provider_user_id": []string{"123"},
				"query":            []string{"foo"},
				"banned":           []string{"false"},
				"created_at_after": []string{"1730333164378"},
				"metadata": []string{
					`{"scope":"public","key":"plan","value":"pro","match":"equals"}`,
					`{"scope":"private","key":"legacy","match":"exists","negate":true}`,
				},
				"limit":           []string{"2"},
				"starting_after":  []string{"cur_prev"},
				"remaining_count": []string{"1000"},
			},
			Out: json.RawMessage(`{
				"data":[{"object":"user","id":"user_123"},{"object":"user","id":"user_456"}],
				"cursor":{"starting_after":"cur_next","ending_before":"cur_back","has_next_page":true,"remaining_count_exact":42}
			}`),
		},
	}
	client := NewClient(config)
	list, err := client.Search(context.Background(), &SearchParams{
		EmailAddresses:  []string{"foo@bar.com", "baz@bar.com"},
		Provider:        clerk.String("oauth_google"),
		ProviderUserIDs: []string{"123"},
		Query:           clerk.String("foo"),
		Banned:          clerk.Bool(false),
		CreatedAtAfter:  clerk.Int64(1730333164378),
		Metadata: []SearchMetadataFilter{
			{Scope: "public", Key: "plan", Value: clerk.String("pro"), Match: "equals"},
			{Scope: "private", Key: "legacy", Match: "exists", Negate: clerk.Bool(true)},
		},
		Limit:          clerk.Int64(2),
		StartingAfter:  clerk.String("cur_prev"),
		RemainingCount: clerk.String(RemainingCount1000),
	})
	require.NoError(t, err)
	require.Len(t, list.Users, 2)
	require.Equal(t, "user_123", list.Users[0].ID)
	require.Equal(t, "user_456", list.Users[1].ID)
	require.NotNil(t, list.Cursor)
	require.Equal(t, "cur_next", *list.Cursor.StartingAfter)
	require.Equal(t, "cur_back", *list.Cursor.EndingBefore)
	require.True(t, list.Cursor.HasNextPage)
	require.Equal(t, int64(42), *list.Cursor.RemainingCountExact)
	require.Nil(t, list.Cursor.RemainingCountAtLeast)
}

func TestUserClientSearch_CursorParams_SendsPaginationCursor(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		params *SearchParams
		query  url.Values
	}{
		{
			name:   "nil params still sends pagination=cursor",
			params: nil,
			query:  url.Values{"pagination": []string{"cursor"}},
		},
		{
			name:   "empty params still sends pagination=cursor",
			params: &SearchParams{},
			query:  url.Values{"pagination": []string{"cursor"}},
		},
		{
			name:   "starting_after is sent",
			params: &SearchParams{StartingAfter: clerk.String("cur_next")},
			query:  url.Values{"pagination": []string{"cursor"}, "starting_after": []string{"cur_next"}},
		},
		{
			name:   "ending_before is sent",
			params: &SearchParams{EndingBefore: clerk.String("cur_back")},
			query:  url.Values{"pagination": []string{"cursor"}, "ending_before": []string{"cur_back"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			config := &clerk.ClientConfig{}
			config.HTTPClient = &http.Client{
				Transport: &clerktest.RoundTripper{
					T:      t,
					Method: http.MethodGet,
					Path:   "/v1/users",
					Query:  &tt.query,
					Out:    json.RawMessage(`{"data":[],"cursor":null}`),
				},
			}
			_, err := NewClient(config).Search(context.Background(), tt.params)
			require.NoError(t, err)
		})
	}
}

func TestUserClientSearch_Response_DecodesCursor(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		out   string
		check func(t *testing.T, cursor *clerk.UserSearchCursor)
	}{
		{
			name: "at-least remaining count",
			out:  `{"data":[],"cursor":{"starting_after":"cur_next","ending_before":"cur_back","has_next_page":true,"remaining_count_at_least":1000}}`,
			check: func(t *testing.T, cursor *clerk.UserSearchCursor) {
				require.Nil(t, cursor.RemainingCountExact)
				require.Equal(t, int64(1000), *cursor.RemainingCountAtLeast)
			},
		},
		{
			name: "null cursor strings decode to nil and no remaining count",
			out:  `{"data":[],"cursor":{"starting_after":null,"ending_before":null,"has_next_page":false}}`,
			check: func(t *testing.T, cursor *clerk.UserSearchCursor) {
				require.Nil(t, cursor.StartingAfter)
				require.Nil(t, cursor.EndingBefore)
				require.False(t, cursor.HasNextPage)
				require.Nil(t, cursor.RemainingCountExact)
				require.Nil(t, cursor.RemainingCountAtLeast)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			config := &clerk.ClientConfig{}
			config.HTTPClient = &http.Client{
				Transport: &clerktest.RoundTripper{
					T:      t,
					Method: http.MethodGet,
					Path:   "/v1/users",
					Out:    json.RawMessage(tt.out),
				},
			}
			list, err := NewClient(config).Search(context.Background(), &SearchParams{})
			require.NoError(t, err)
			require.NotNil(t, list.Cursor)
			tt.check(t, list.Cursor)
		})
	}
}

func TestUserClientGet(t *testing.T) {
	t.Parallel()
	id := "user_123"
	username := "username"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(fmt.Sprintf(`{"id":"%s","username":"%s"}`, id, username)),
			Method: http.MethodGet,
			Path:   "/v1/users/" + id,
		},
	}
	client := NewClient(config)
	user, err := client.Get(context.Background(), id)
	require.NoError(t, err)
	require.Equal(t, id, user.ID)
	require.Equal(t, username, *user.Username)
}

func TestUserClientDelete(t *testing.T) {
	t.Parallel()
	id := "user_123"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(fmt.Sprintf(`{"id":"%s","deleted":true}`, id)),
			Method: http.MethodDelete,
			Path:   "/v1/users/" + id,
		},
	}
	client := NewClient(config)
	user, err := client.Delete(context.Background(), id)
	require.NoError(t, err)
	require.Equal(t, id, user.ID)
	require.True(t, user.Deleted)
}

func TestUserClientUpdate(t *testing.T) {
	t.Parallel()
	id := "user_123"
	username := "username"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			In:     json.RawMessage(fmt.Sprintf(`{"username":"%s"}`, username)),
			Out:    json.RawMessage(fmt.Sprintf(`{"id":"%s","username":"%s"}`, id, username)),
			Method: http.MethodPatch,
			Path:   "/v1/users/" + id,
		},
	}
	client := NewClient(config)
	user, err := client.Update(context.Background(), id, &UpdateParams{
		Username: clerk.String(username),
	})
	require.NoError(t, err)
	require.Equal(t, id, user.ID)
	require.Equal(t, username, *user.Username)
}

func TestUserClientUpdate_ResetDeviceTrust(t *testing.T) {
	t.Parallel()
	id := "user_123"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			In:     json.RawMessage(`{"password":"new-password","sign_out_of_other_sessions":true,"reset_device_trust":true}`),
			Out:    json.RawMessage(fmt.Sprintf(`{"id":"%s"}`, id)),
			Method: http.MethodPatch,
			Path:   "/v1/users/" + id,
		},
	}
	client := NewClient(config)
	user, err := client.Update(context.Background(), id, &UpdateParams{
		Password:               clerk.String("new-password"),
		SignOutOfOtherSessions: clerk.Bool(true),
		ResetDeviceTrust:       clerk.Bool(true),
	})
	require.NoError(t, err)
	require.Equal(t, id, user.ID)
}

func TestUserClientUpdate_WithLocale(t *testing.T) {
	t.Parallel()
	id := "user_123"
	locale := "fr-FR"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			In:     json.RawMessage(fmt.Sprintf(`{"locale":"%s"}`, locale)),
			Out:    json.RawMessage(fmt.Sprintf(`{"id":"%s","locale":"%s"}`, id, locale)),
			Method: http.MethodPatch,
			Path:   "/v1/users/" + id,
		},
	}
	client := NewClient(config)
	user, err := client.Update(context.Background(), id, &UpdateParams{
		Locale: clerk.String(locale),
	})
	require.NoError(t, err)
	require.Equal(t, id, user.ID)
	require.Equal(t, locale, *user.Locale)
}

func TestUserClientUpdate_WithTimezone(t *testing.T) {
	t.Parallel()
	id := "user_123"
	timezone := "America/New_York"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			In:     json.RawMessage(fmt.Sprintf(`{"timezone":"%s"}`, timezone)),
			Out:    json.RawMessage(fmt.Sprintf(`{"id":"%s","timezone":"%s"}`, id, timezone)),
			Method: http.MethodPatch,
			Path:   "/v1/users/" + id,
		},
	}
	client := NewClient(config)
	user, err := client.Update(context.Background(), id, &UpdateParams{
		Timezone: clerk.String(timezone),
	})
	require.NoError(t, err)
	require.Equal(t, id, user.ID)
	require.Equal(t, timezone, *user.Timezone)
}

type testFile struct {
	bytes.Reader
}

func (_ *testFile) Close() error {
	return nil
}

func TestUserClientUpdateProfileImage(t *testing.T) {
	t.Parallel()
	userID := "user_123"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(fmt.Sprintf(`{"id":"%s"}`, userID)),
			Method: http.MethodPost,
			Path:   "/v1/users/" + userID + "/profile_image",
		},
	}
	client := NewClient(config)
	user, err := client.UpdateProfileImage(context.Background(), userID, &UpdateProfileImageParams{
		File: &testFile{Reader: *bytes.NewReader([]byte{})},
	})
	require.NoError(t, err)
	require.Equal(t, userID, user.ID)
}

func TestUserClientDeleteProfileImage(t *testing.T) {
	t.Parallel()
	userID := "user_123"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(fmt.Sprintf(`{"id":"%s"}`, userID)),
			Method: http.MethodDelete,
			Path:   "/v1/users/" + userID + "/profile_image",
		},
	}
	client := NewClient(config)
	user, err := client.DeleteProfileImage(context.Background(), userID)
	require.NoError(t, err)
	require.Equal(t, userID, user.ID)
}

func TestUserClientUpdateMetadata(t *testing.T) {
	t.Parallel()
	id := "user_123"
	metadata := json.RawMessage(`{"foo":"bar"}`)
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			In:     json.RawMessage(fmt.Sprintf(`{"private_metadata":%s}`, string(metadata))),
			Out:    json.RawMessage(fmt.Sprintf(`{"id":"%s","private_metadata":%s}`, id, string(metadata))),
			Method: http.MethodPatch,
			Path:   "/v1/users/" + id + "/metadata",
		},
	}
	client := NewClient(config)
	user, err := client.UpdateMetadata(context.Background(), id, &UpdateMetadataParams{
		PrivateMetadata: &metadata,
	})
	require.NoError(t, err)
	require.Equal(t, id, user.ID)
	require.JSONEq(t, string(metadata), string(user.PrivateMetadata))
}

func TestUserClientReplaceMetadata(t *testing.T) {
	t.Parallel()
	id := "user_123"
	metadata := json.RawMessage(`{"foo":"bar"}`)
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			In:     json.RawMessage(fmt.Sprintf(`{"private_metadata":%s}`, string(metadata))),
			Out:    json.RawMessage(fmt.Sprintf(`{"id":"%s","private_metadata":%s}`, id, string(metadata))),
			Method: http.MethodPut,
			Path:   "/v1/users/" + id + "/metadata",
		},
	}
	client := NewClient(config)
	user, err := client.ReplaceMetadata(context.Background(), id, &ReplaceMetadataParams{
		PrivateMetadata: &metadata,
	})
	require.NoError(t, err)
	require.Equal(t, id, user.ID)
	require.JSONEq(t, string(metadata), string(user.PrivateMetadata))
}

type recordedRequest struct {
	method string
	path   string
	body   string
}

func newUpdateRoutingServer(t *testing.T, recorded *[]recordedRequest, patchStatus int, putStatus int, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		*recorded = append(*recorded, recordedRequest{
			method: r.Method,
			path:   r.URL.Path,
			body:   string(buf),
		})
		switch r.Method {
		case http.MethodPut:
			w.WriteHeader(putStatus)
		case http.MethodPatch:
			w.WriteHeader(patchStatus)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
		_, err = w.Write([]byte(body))
		require.NoError(t, err)
	}))
}

func TestUserClientUpdate_OnlyMetadataRoutesToPut(t *testing.T) {
	t.Parallel()
	id := "user_123"
	metadata := json.RawMessage(`{"foo":"bar"}`)
	var recorded []recordedRequest
	ts := newUpdateRoutingServer(t, &recorded, http.StatusOK, http.StatusOK,
		fmt.Sprintf(`{"id":"%s","public_metadata":%s}`, id, string(metadata)))
	defer ts.Close()

	config := &clerk.ClientConfig{}
	config.URL = clerk.String(ts.URL)
	config.HTTPClient = ts.Client()
	client := NewClient(config)
	user, err := client.Update(context.Background(), id, &UpdateParams{
		PublicMetadata: &metadata,
	})
	require.NoError(t, err)
	require.Equal(t, id, user.ID)
	require.Len(t, recorded, 1)
	require.Equal(t, http.MethodPut, recorded[0].method)
	require.Equal(t, "/users/"+id+"/metadata", recorded[0].path)
	require.JSONEq(t, fmt.Sprintf(`{"public_metadata":%s}`, string(metadata)), recorded[0].body)
}

func TestUserClientUpdate_MetadataAndNonMetadataIssuesBothCalls(t *testing.T) {
	t.Parallel()
	id := "user_123"
	username := "username"
	metadata := json.RawMessage(`{"foo":"bar"}`)
	var recorded []recordedRequest
	ts := newUpdateRoutingServer(t, &recorded, http.StatusOK, http.StatusOK,
		fmt.Sprintf(`{"id":"%s","username":"%s","public_metadata":%s}`, id, username, string(metadata)))
	defer ts.Close()

	config := &clerk.ClientConfig{}
	config.URL = clerk.String(ts.URL)
	config.HTTPClient = ts.Client()
	client := NewClient(config)
	user, err := client.Update(context.Background(), id, &UpdateParams{
		Username:       clerk.String(username),
		PublicMetadata: &metadata,
	})
	require.NoError(t, err)
	require.Equal(t, id, user.ID)
	require.Len(t, recorded, 2)

	require.Equal(t, http.MethodPatch, recorded[0].method)
	require.Equal(t, "/users/"+id, recorded[0].path)
	require.JSONEq(t, fmt.Sprintf(`{"username":"%s"}`, username), recorded[0].body)

	require.Equal(t, http.MethodPut, recorded[1].method)
	require.Equal(t, "/users/"+id+"/metadata", recorded[1].path)
	require.JSONEq(t, fmt.Sprintf(`{"public_metadata":%s}`, string(metadata)), recorded[1].body)
}

func TestUserClientUpdate_TimezoneOnlyNonMetadataIssuesBothCalls(t *testing.T) {
	t.Parallel()
	id := "user_123"
	timezone := "America/New_York"
	metadata := json.RawMessage(`{"foo":"bar"}`)
	var recorded []recordedRequest
	ts := newUpdateRoutingServer(t, &recorded, http.StatusOK, http.StatusOK,
		fmt.Sprintf(`{"id":"%s","timezone":"%s","public_metadata":%s}`, id, timezone, string(metadata)))
	defer ts.Close()

	config := &clerk.ClientConfig{}
	config.URL = clerk.String(ts.URL)
	config.HTTPClient = ts.Client()
	client := NewClient(config)
	user, err := client.Update(context.Background(), id, &UpdateParams{
		Timezone:       clerk.String(timezone),
		PublicMetadata: &metadata,
	})
	require.NoError(t, err)
	require.Equal(t, id, user.ID)
	require.Len(t, recorded, 2)

	require.Equal(t, http.MethodPatch, recorded[0].method)
	require.Equal(t, "/users/"+id, recorded[0].path)
	require.JSONEq(t, fmt.Sprintf(`{"timezone":"%s"}`, timezone), recorded[0].body)

	require.Equal(t, http.MethodPut, recorded[1].method)
	require.Equal(t, "/users/"+id+"/metadata", recorded[1].path)
	require.JSONEq(t, fmt.Sprintf(`{"public_metadata":%s}`, string(metadata)), recorded[1].body)
}

func TestUserClientUpdate_ResetDeviceTrustWithMetadataSendsPatch(t *testing.T) {
	t.Parallel()
	id := "user_123"
	metadata := json.RawMessage(`{"foo":"bar"}`)
	var recorded []recordedRequest
	ts := newUpdateRoutingServer(t, &recorded, http.StatusUnprocessableEntity, http.StatusOK,
		`{"errors":[{"code":"form_conditional_param_missing"}]}`)
	defer ts.Close()

	config := &clerk.ClientConfig{}
	config.URL = clerk.String(ts.URL)
	config.HTTPClient = ts.Client()
	client := NewClient(config)
	_, err := client.Update(context.Background(), id, &UpdateParams{
		ResetDeviceTrust: clerk.Bool(true),
		PublicMetadata:   &metadata,
	})
	require.Error(t, err)
	require.Len(t, recorded, 1)

	require.Equal(t, http.MethodPatch, recorded[0].method)
	require.Equal(t, "/users/"+id, recorded[0].path)
	require.JSONEq(t, `{"reset_device_trust":true}`, recorded[0].body)
}

func TestUserClientUpdate_MetadataPatchErrorAbortsPut(t *testing.T) {
	t.Parallel()
	id := "user_123"
	username := "username"
	metadata := json.RawMessage(`{"foo":"bar"}`)
	var recorded []recordedRequest
	ts := newUpdateRoutingServer(t, &recorded, http.StatusBadRequest, http.StatusOK,
		`{"errors":[{"code":"bad_request"}]}`)
	defer ts.Close()

	config := &clerk.ClientConfig{}
	config.URL = clerk.String(ts.URL)
	config.HTTPClient = ts.Client()
	client := NewClient(config)
	_, err := client.Update(context.Background(), id, &UpdateParams{
		Username:       clerk.String(username),
		PublicMetadata: &metadata,
	})
	require.Error(t, err)
	require.Len(t, recorded, 1)
	require.Equal(t, http.MethodPatch, recorded[0].method)
}

func TestUserClientListOAuthAccessTokens(t *testing.T) {
	t.Parallel()
	id := "user_123"
	provider := "oauth_custom"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T: t,
			Out: json.RawMessage(fmt.Sprintf(`{
"data":[{
	"external_account_id":"eac_2dYS7stz9bgxQsSRvNqEAHhuxvW",
	"provider":"%s",
	"token":"the-token"
}],
"total_count":1
}`,
				provider)),
			Method: http.MethodGet,
			Path:   "/v1/users/" + id + "/oauth_access_tokens/" + provider,
			Query: &url.Values{
				"paginated": []string{"true"},
			},
		},
	}
	client := NewClient(config)
	list, err := client.ListOAuthAccessTokens(context.Background(), &ListOAuthAccessTokensParams{
		ID:       id,
		Provider: provider,
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), list.TotalCount)
	require.Equal(t, 1, len(list.OAuthAccessTokens))
	require.Equal(t, "eac_2dYS7stz9bgxQsSRvNqEAHhuxvW", list.OAuthAccessTokens[0].ExternalAccountID)
	require.Equal(t, provider, list.OAuthAccessTokens[0].Provider)
}

func TestUserClientDeleteMFA(t *testing.T) {
	t.Parallel()
	id := "user_123"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(fmt.Sprintf(`{"user_id":"%s"}`, id)),
			Method: http.MethodDelete,
			Path:   "/v1/users/" + id + "/mfa",
		},
	}
	client := NewClient(config)
	mfa, err := client.DeleteMFA(context.Background(), &DeleteMFAParams{
		ID: id,
	})
	require.NoError(t, err)
	require.Equal(t, id, mfa.UserID)
}

func TestUserClientBan(t *testing.T) {
	t.Parallel()
	id := "user_123"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(fmt.Sprintf(`{"object":"user","id":"%s"}`, id)),
			Method: http.MethodPost,
			Path:   "/v1/users/" + id + "/ban",
		},
	}
	client := NewClient(config)
	user, err := client.Ban(context.Background(), id)
	require.NoError(t, err)
	require.Equal(t, id, user.ID)
	require.Equal(t, "user", user.Object)
}

func TestUserClientUnban(t *testing.T) {
	t.Parallel()
	id := "user_123"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(fmt.Sprintf(`{"object":"user","id":"%s"}`, id)),
			Method: http.MethodPost,
			Path:   "/v1/users/" + id + "/unban",
		},
	}
	client := NewClient(config)
	user, err := client.Unban(context.Background(), id)
	require.NoError(t, err)
	require.Equal(t, id, user.ID)
	require.Equal(t, "user", user.Object)
}

func TestUserClientLock(t *testing.T) {
	t.Parallel()
	id := "user_123"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(fmt.Sprintf(`{"object":"user","id":"%s"}`, id)),
			Method: http.MethodPost,
			Path:   "/v1/users/" + id + "/lock",
		},
	}
	client := NewClient(config)
	user, err := client.Lock(context.Background(), id)
	require.NoError(t, err)
	require.Equal(t, id, user.ID)
	require.Equal(t, "user", user.Object)
}

func TestUserClientUnlock(t *testing.T) {
	t.Parallel()
	id := "user_123"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(fmt.Sprintf(`{"object":"user","id":"%s"}`, id)),
			Method: http.MethodPost,
			Path:   "/v1/users/" + id + "/unlock",
		},
	}
	client := NewClient(config)
	user, err := client.Unlock(context.Background(), id)
	require.NoError(t, err)
	require.Equal(t, id, user.ID)
	require.Equal(t, "user", user.Object)
}

func TestUserClientMerge(t *testing.T) {
	t.Parallel()
	userID := "user_123"
	fromUserID := "user_456"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Method: http.MethodPost,
			In:     json.RawMessage(fmt.Sprintf(`{"from_user_id":"%s","dry_run":true}`, fromUserID)),
			Out: json.RawMessage(fmt.Sprintf(
				`{"user":{"object":"user","id":"%s"},"deleted_user":{"object":"user","id":"%s"}}`,
				userID, fromUserID,
			)),
			Path: fmt.Sprintf("/v1/users/%s/merge", userID),
		},
	}
	client := NewClient(config)
	result, err := client.Merge(context.Background(), userID, &MergeParams{
		FromUserID: clerk.String(fromUserID),
		DryRun:     clerk.Bool(true),
	})
	require.NoError(t, err)
	require.Equal(t, userID, result.User.ID)
	require.Equal(t, fromUserID, result.DeletedUser.ID)
}

func TestUserClientListOrganizationMemberships(t *testing.T) {
	t.Parallel()
	membershipID := "orgmem_123"
	organizationID := "org_123"
	userID := "user_123"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T: t,
			Out: json.RawMessage(fmt.Sprintf(`{
"data": [{
	"id":"%s",
	"organization":{"id":"%s"},
	"public_user_data":{"user_id":"%s"}
}],
"total_count": 1
}`,
				membershipID, organizationID, userID)),
			Method: http.MethodGet,
			Path:   "/v1/users/" + userID + "/organization_memberships",
			Query: &url.Values{
				"limit":  []string{"1"},
				"offset": []string{"2"},
			},
		},
	}
	client := NewClient(config)
	params := &ListOrganizationMembershipsParams{}
	params.Limit = clerk.Int64(1)
	params.Offset = clerk.Int64(2)
	list, err := client.ListOrganizationMemberships(context.Background(), userID, params)
	require.NoError(t, err)
	require.Equal(t, membershipID, list.OrganizationMemberships[0].ID)
	require.Equal(t, organizationID, list.OrganizationMemberships[0].Organization.ID)
	require.Equal(t, userID, list.OrganizationMemberships[0].PublicUserData.UserID)
}

func TestUserClientListOrganizationInvitations(t *testing.T) {
	t.Parallel()
	invitationID := "orginv_123"
	organizationID := "org_123"
	userID := "user_123"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T: t,
			Out: json.RawMessage(fmt.Sprintf(`{
				"data": [{
					"id":"%s",
					"organization_id":"%s"
				}],
				"total_count": 1
				}`,
				invitationID, organizationID)),
			Method: http.MethodGet,
			Path:   "/v1/users/" + userID + "/organization_invitations",
			Query: &url.Values{
				"limit":  []string{"1"},
				"offset": []string{"2"},
				"status": []string{"accepted"},
			},
		},
	}
	client := NewClient(config)
	params := &ListOrganizationInvitationsParams{
		Statuses: &[]string{"accepted"},
		UserID:   userID,
	}
	params.Limit = clerk.Int64(1)
	params.Offset = clerk.Int64(2)
	list, err := client.ListOrganizationInvitations(context.Background(), params)
	require.NoError(t, err)
	require.Equal(t, invitationID, list.OrganizationInvitations[0].ID)
	require.Equal(t, organizationID, list.OrganizationInvitations[0].OrganizationID)
}

func TestUserClientDeletePasskey(t *testing.T) {
	t.Parallel()
	userID := "user_123"
	passkeyIdentificationID := "idn_345"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(fmt.Sprintf(`{"id":"%s"}`, passkeyIdentificationID)),
			Method: http.MethodDelete,
			Path:   "/v1/users/" + userID + "/passkeys/" + passkeyIdentificationID,
		},
	}
	client := NewClient(config)
	passkey, err := client.DeletePasskey(context.Background(), userID, passkeyIdentificationID)
	require.NoError(t, err)
	require.Equal(t, passkeyIdentificationID, passkey.ID)
}
func TestUserClientDeleteWeb3Wallet(t *testing.T) {
	t.Parallel()
	userID := "user_123"
	web3WalletIdentificationID := "idn_345"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(fmt.Sprintf(`{"id":"%s"}`, web3WalletIdentificationID)),
			Method: http.MethodDelete,
			Path:   "/v1/users/" + userID + "/web3_wallets/" + web3WalletIdentificationID,
		},
	}
	client := NewClient(config)
	web3Wallet, err := client.DeleteWeb3Wallet(context.Background(), userID, web3WalletIdentificationID)
	require.NoError(t, err)
	require.Equal(t, web3WalletIdentificationID, web3Wallet.ID)
}

func TestUserClientCreateTOTP(t *testing.T) {
	t.Parallel()
	userID := "user_123"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Method: http.MethodPost,
			Out:    json.RawMessage(`{"backup_codes":[],"created_at":1725548779338,"id":"totp_id","object":"totp","secret":"secret","updated_at":1725548779338,"uri":"otpauth://totp/","verified":false}`),
			Path:   fmt.Sprintf("/v1/users/%s/totp", userID),
		},
	}
	client := NewClient(config)
	totp, err := client.CreateTOTP(context.Background(), userID)
	require.NoError(t, err)
	require.Empty(t, totp.ID)
	require.Empty(t, totp.Secret)
	require.Empty(t, totp.URI)
	require.Equal(t, totp.Object, "totp")
}

func TestUserClientDeleteTOTP(t *testing.T) {
	t.Parallel()
	userID := "user_123"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Method: http.MethodDelete,
			Out:    json.RawMessage(fmt.Sprintf(`{"user_id": "%s"}`, userID)),
			Path:   fmt.Sprintf("/v1/users/%s/totp", userID),
		},
	}
	client := NewClient(config)
	totp, err := client.DeleteTOTP(context.Background(), userID)
	require.NoError(t, err)
	require.Equal(t, totp.UserID, userID)
}

func TestUserClientDeleteBackupCode(t *testing.T) {
	t.Parallel()
	userID := "user_123"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Method: http.MethodDelete,
			Out:    json.RawMessage(fmt.Sprintf(`{"user_id": "%s"}`, userID)),
			Path:   fmt.Sprintf("/v1/users/%s/backup_code", userID),
		},
	}
	client := NewClient(config)
	totp, err := client.DeleteBackupCode(context.Background(), userID)
	require.NoError(t, err)
	require.Equal(t, totp.UserID, userID)
}

func TestUserClientDeleteExternalAccount(t *testing.T) {
	t.Parallel()
	userID := "user_123"
	externalAccountID := "eac_123"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Method: http.MethodDelete,
			Out:    json.RawMessage(fmt.Sprintf(`{"id":"%s","object":"external_account"}`, externalAccountID)),
			Path:   fmt.Sprintf("/v1/users/%s/external_accounts/%s", userID, externalAccountID),
		},
	}
	client := NewClient(config)
	externalAccount, err := client.DeleteExternalAccount(context.Background(), &DeleteExternalAccountParams{
		UserID: userID,
		ID:     externalAccountID,
	})
	require.NoError(t, err)
	require.Equal(t, externalAccountID, externalAccount.ID)
	require.Equal(t, "external_account", externalAccount.Object)
}

func TestUserClientVerifyPassword(t *testing.T) {
	t.Parallel()
	userID := "user_123"
	password := "password"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Method: http.MethodPost,
			Out:    json.RawMessage(`{"verified":true}`),
			Path:   fmt.Sprintf("/v1/users/%s/verify_password", userID),
		},
	}
	client := NewClient(config)
	verified, err := client.VerifyPassword(context.Background(), &VerifyPasswordParams{
		UserID:   userID,
		Password: password,
	})
	require.NoError(t, err)
	require.True(t, verified.Verified)
}

func TestUserClientRemovePassword(t *testing.T) {
	t.Parallel()
	userID := "user_123"
	tests := []struct {
		name   string
		params *RemovePasswordParams
		body   json.RawMessage
	}{
		{
			name:   "keeps existing sessions active by default",
			params: &RemovePasswordParams{},
			body:   json.RawMessage(`{}`),
		},
		{
			name: "revokes existing sessions when requested",
			params: &RemovePasswordParams{
				SignOutOfOtherSessions: clerk.Bool(true),
			},
			body: json.RawMessage(`{"sign_out_of_other_sessions":true}`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			config := &clerk.ClientConfig{}
			config.HTTPClient = &http.Client{
				Transport: &clerktest.RoundTripper{
					T:      t,
					Method: http.MethodPost,
					In:     tt.body,
					Out:    json.RawMessage(fmt.Sprintf(`{"object":"user","id":"%s"}`, userID)),
					Path:   fmt.Sprintf("/v1/users/%s/remove_password", userID),
				},
			}
			client := NewClient(config)
			updatedUser, err := client.RemovePassword(context.Background(), userID, tt.params)
			require.NoError(t, err)
			require.Equal(t, userID, updatedUser.ID)
			require.Equal(t, "user", updatedUser.Object)
		})
	}
}

func TestUserClientSendEmail(t *testing.T) {
	t.Parallel()
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &sendEmailRoundTripper{
			t:                  t,
			wantIdempotencyKey: "welcome_user_123",
			next: &clerktest.RoundTripper{
				T: t,
				In: json.RawMessage(`{
					"to": {"user_id": "user_123"},
					"from": {"address": "hello@acme.com", "name": "Acme"},
					"reply_to": {"address": "support@help.acme.com", "name": "Acme Support"},
					"subject": "Welcome",
					"html": "<p>Hi</p>",
					"text": "Hi",
					"cc": ["team@acme.com"],
					"bcc": ["archive@acme.com"],
					"headers": {"X-Order-ID": "123"},
					"attachments": [{"filename": "receipt.txt", "content": "VG90YWw6ICQ1"}]
				}`),
				Out:    json.RawMessage(`{"id":"ema_123","object":"email","user_id":"user_123","status":"queued","delivered_by_clerk":true}`),
				Method: http.MethodPost,
				Path:   "/v1/email",
			},
		},
	}
	client := NewClient(config)
	email, err := client.SendEmail(context.Background(), "user_123", &SendEmailParams{
		IdempotencyKey: "welcome_user_123",
		From:           emailpkg.Mailbox{Address: "hello@acme.com", Name: clerk.String("Acme")},
		ReplyTo:        &emailpkg.Mailbox{Address: "support@help.acme.com", Name: clerk.String("Acme Support")},
		Subject:        "Welcome",
		HTML:           "<p>Hi</p>",
		Text:           "Hi",
		CC:             []string{"team@acme.com"},
		BCC:            []string{"archive@acme.com"},
		Headers:        map[string]string{"X-Order-ID": "123"},
		Attachments:    []emailpkg.Attachment{{Filename: "receipt.txt", Content: []byte("Total: $5")}},
	})
	require.NoError(t, err)
	require.Equal(t, "ema_123", email.ID)
	require.Equal(t, "user_123", *email.UserID)
}

func TestUserClientSendEmail_RefusesBeforeSending(t *testing.T) {
	t.Parallel()
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: roundTripperFunc(func(*http.Request) (*http.Response, error) {
			t.Fatal("SendEmail must not send a request")
			return nil, nil
		}),
	}
	client := NewClient(config)

	_, err := client.SendEmail(context.Background(), "", &SendEmailParams{From: emailpkg.Mailbox{Address: "hello@acme.com"}, Subject: "Hi", Text: "Hi"})
	require.ErrorContains(t, err, "user ID is required")

	_, err = client.SendEmail(context.Background(), "user_123", nil)
	require.ErrorContains(t, err, "params are required")
}

// SendEmailParams has every email.SendParams field except To. A new field on
// email.SendParams fails this test until SendEmailParams has it too;
// TestUserClientSendEmail checks that SendEmail forwards each one.
func TestSendEmailParamsMatchEmailSendParams(t *testing.T) {
	t.Parallel()
	fields := func(typ reflect.Type, skip string) map[string]reflect.Type {
		out := map[string]reflect.Type{}
		for i := 0; i < typ.NumField(); i++ {
			f := typ.Field(i)
			if f.Type == reflect.TypeOf(clerk.APIParams{}) || f.Name == skip {
				continue
			}
			out[f.Name] = f.Type
		}
		return out
	}
	require.Equal(t, fields(reflect.TypeOf(emailpkg.SendParams{}), "To"), fields(reflect.TypeOf(SendEmailParams{}), ""))
}

type sendEmailRoundTripper struct {
	t                  testing.TB
	wantIdempotencyKey string
	next               http.RoundTripper
}

func (rt *sendEmailRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	rt.t.Helper()
	require.Equal(rt.t, rt.wantIdempotencyKey, req.Header.Get("Idempotency-Key"))
	return rt.next.RoundTrip(req)
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}
