package directory

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/clerk/clerk-sdk-go/v3"
	"github.com/clerk/clerk-sdk-go/v3/clerktest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreate_SSOConnection(t *testing.T) {
	t.Parallel()

	ssoConnectionID := "entc_123"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			In:     json.RawMessage(`{"sso_connection_id":"entc_123","provider":"okta"}`),
			Out:    json.RawMessage(`{"object":"directory","id":"scim_test123","sso_connection_id":"entc_123","enterprise_connection_id":"entc_123"}`),
			Method: http.MethodPost,
			Path:   "/v1/directories",
		},
	}

	directory, err := NewClient(config).Create(context.Background(), &CreateParams{
		SSOConnectionID: clerk.String(ssoConnectionID),
		Provider:        clerk.String("okta"),
	})
	require.NoError(t, err)
	assert.Equal(t, ssoConnectionID, *directory.SSOConnectionID)
	assert.Equal(t, ssoConnectionID, *directory.EnterpriseConnectionID)
}

func TestCreate(t *testing.T) {
	t.Parallel()

	enterpriseConnectionID := "entc_123"
	response := map[string]interface{}{
		"object":                     "directory",
		"id":                         "scim_test123",
		"name":                       "Test Directory",
		"enterprise_connection_id":   enterpriseConnectionID,
		"endpoint_url":               "https://scim.example.com",
		"provider":                   "okta",
		"enabled":                    true,
		"group_role_mapping_enabled": true,
		"api_key":                    "sk_test_xxxxx",
		"created_at":                 1640995200,
		"updated_at":                 1640995200,
		"attribute_mapping":          map[string]string{"first_name": "first_name", "last_name": "last_name"},
	}

	responseJSON, _ := json.Marshal(response)

	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			In:     json.RawMessage(`{"enterprise_connection_id":"entc_123","name":"Test Directory","provider":"okta"}`),
			Out:    json.RawMessage(responseJSON),
			Method: http.MethodPost,
			Path:   "/v1/directories",
		},
	}

	client := NewClient(config)
	params := &CreateParams{
		EnterpriseConnectionID: clerk.String(enterpriseConnectionID),
		Name:                   clerk.String("Test Directory"),
		Provider:               clerk.String("okta"),
	}

	directory, err := client.Create(context.Background(), params)
	require.NoError(t, err)
	assert.Equal(t, "scim_test123", directory.ID)
	assert.Equal(t, "Test Directory", directory.Name)
	assert.Equal(t, "okta", directory.Provider)
	assert.True(t, directory.Enabled)
	assert.True(t, directory.GroupRoleMappingEnabled)
	assert.Equal(t, "sk_test_xxxxx", *directory.APIKey)
	assert.Equal(t, enterpriseConnectionID, *directory.EnterpriseConnectionID)
	assert.Equal(t, map[string]string{"first_name": "first_name", "last_name": "last_name"}, directory.AttributeMapping)
}

func TestCreateForOrganization(t *testing.T) {
	t.Parallel()

	organizationID := "org_123"
	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			In:     json.RawMessage(`{"organization_id":"org_123","provider":"okta"}`),
			Out:    json.RawMessage(`{"object":"directory","id":"scim_test123","enterprise_connection_id":null,"organization_id":"org_123","provider":"okta"}`),
			Method: http.MethodPost,
			Path:   "/v1/directories",
		},
	}

	client := NewClient(config)
	directory, err := client.Create(context.Background(), &CreateParams{
		OrganizationID: clerk.String(organizationID),
		Provider:       clerk.String("okta"),
	})
	require.NoError(t, err)
	assert.Equal(t, "scim_test123", directory.ID)
	assert.Nil(t, directory.EnterpriseConnectionID)
	require.NotNil(t, directory.OrganizationID)
	assert.Equal(t, organizationID, *directory.OrganizationID)
}

func TestGet(t *testing.T) {
	t.Parallel()

	response := map[string]interface{}{
		"object":                     "directory",
		"id":                         "scim_test123",
		"name":                       "Test Directory",
		"enterprise_connection_id":   "entc_123",
		"endpoint_url":               "https://scim.example.com",
		"provider":                   "okta",
		"enabled":                    true,
		"group_role_mapping_enabled": true,
		"created_at":                 1640995200,
		"updated_at":                 1640995200,
		"attribute_mapping":          map[string]string{"first_name": "given_name", "last_name": "family_name"},
	}

	responseJSON, _ := json.Marshal(response)

	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(responseJSON),
			Method: http.MethodGet,
			Path:   "/v1/directories/scim_test123",
		},
	}

	client := NewClient(config)
	directory, err := client.Get(context.Background(), "scim_test123")
	require.NoError(t, err)
	assert.Equal(t, "scim_test123", directory.ID)
	assert.Equal(t, "Test Directory", directory.Name)
	assert.Equal(t, "okta", directory.Provider)
	assert.True(t, directory.Enabled)
	assert.True(t, directory.GroupRoleMappingEnabled)
	assert.Equal(t, map[string]string{"first_name": "given_name", "last_name": "family_name"}, directory.AttributeMapping)
}

func TestUpdate(t *testing.T) {
	t.Parallel()

	response := map[string]interface{}{
		"object":                   "directory",
		"id":                       "scim_test123",
		"name":                     "Updated Directory",
		"enterprise_connection_id": "entc_123",
		"endpoint_url":             "https://scim.example.com",
		"provider":                 "okta",
		"enabled":                  false,
		"paused":                   false,
		"created_at":               1640995200,
		"updated_at":               1640995200,
	}

	responseJSON, _ := json.Marshal(response)

	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			In:     json.RawMessage(`{"enabled":false,"name":"Updated Directory"}`),
			Out:    json.RawMessage(responseJSON),
			Method: http.MethodPatch,
			Path:   "/v1/directories/scim_test123",
		},
	}

	client := NewClient(config)
	params := &UpdateParams{
		Name:    clerk.String("Updated Directory"),
		Enabled: clerk.Bool(false),
	}

	directory, err := client.Update(context.Background(), "scim_test123", params)
	require.NoError(t, err)
	assert.Equal(t, "Updated Directory", directory.Name)
	assert.False(t, directory.Enabled)
	assert.False(t, directory.Paused)
}

func TestUpdateAttributeMapping(t *testing.T) {
	t.Parallel()

	attributeMapping := map[string]string{
		"first_name": "given_name",
		"last_name":  "family_name",
		"email":      "primary_email",
	}

	response := map[string]interface{}{
		"object":                   "directory",
		"id":                       "scim_test123",
		"name":                     "Test Directory",
		"enterprise_connection_id": "entc_123",
		"endpoint_url":             "https://scim.example.com",
		"provider":                 "okta",
		"enabled":                  true,
		"created_at":               1640995200,
		"updated_at":               1640995200,
		"attribute_mapping":        attributeMapping,
	}

	responseJSON, _ := json.Marshal(response)

	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			In:     json.RawMessage(`{"attribute_mapping":{"email":"primary_email","first_name":"given_name","last_name":"family_name"}}`),
			Out:    json.RawMessage(responseJSON),
			Method: http.MethodPatch,
			Path:   "/v1/directories/scim_test123",
		},
	}

	client := NewClient(config)
	params := &UpdateParams{
		AttributeMapping: &map[string]string{
			"first_name": "given_name",
			"last_name":  "family_name",
			"email":      "primary_email",
		},
	}

	directory, err := client.Update(context.Background(), "scim_test123", params)
	require.NoError(t, err)
	assert.Equal(t, "scim_test123", directory.ID)
	assert.Equal(t, "Test Directory", directory.Name)
	assert.True(t, directory.Enabled)
	assert.Equal(t, attributeMapping, directory.AttributeMapping)
}

func TestUpdateGroupRoleMappingEnabled(t *testing.T) {
	t.Parallel()

	response := map[string]interface{}{
		"object":                     "directory",
		"id":                         "scim_test123",
		"name":                       "Test Directory",
		"enterprise_connection_id":   "entc_123",
		"endpoint_url":               "https://scim.example.com",
		"provider":                   "okta",
		"enabled":                    true,
		"group_role_mapping_enabled": false,
		"created_at":                 1640995200,
		"updated_at":                 1640995200,
	}

	responseJSON, _ := json.Marshal(response)

	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			In:     json.RawMessage(`{"group_role_mapping_enabled":false}`),
			Out:    json.RawMessage(responseJSON),
			Method: http.MethodPatch,
			Path:   "/v1/directories/scim_test123",
		},
	}

	client := NewClient(config)
	params := &UpdateParams{
		GroupRoleMappingEnabled: clerk.Bool(false),
	}

	directory, err := client.Update(context.Background(), "scim_test123", params)
	require.NoError(t, err)
	assert.Equal(t, "scim_test123", directory.ID)
	assert.True(t, directory.Enabled)
	assert.False(t, directory.GroupRoleMappingEnabled)
}

func TestUpdatePaused(t *testing.T) {
	t.Parallel()

	response := map[string]interface{}{
		"object":                   "directory",
		"id":                       "scim_test123",
		"name":                     "Test Directory",
		"enterprise_connection_id": "entc_123",
		"endpoint_url":             "https://scim.example.com",
		"provider":                 "okta",
		"enabled":                  true,
		"paused":                   true,
		"created_at":               1640995200,
		"updated_at":               1640995200,
	}

	responseJSON, _ := json.Marshal(response)

	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			In:     json.RawMessage(`{"paused":true}`),
			Out:    json.RawMessage(responseJSON),
			Method: http.MethodPatch,
			Path:   "/v1/directories/scim_test123",
		},
	}

	client := NewClient(config)
	params := &UpdateParams{
		Paused: clerk.Bool(true),
	}

	directory, err := client.Update(context.Background(), "scim_test123", params)
	require.NoError(t, err)
	assert.Equal(t, "scim_test123", directory.ID)
	assert.True(t, directory.Enabled)
	assert.True(t, directory.Paused)
}

func TestList(t *testing.T) {
	t.Parallel()

	response := map[string]interface{}{
		"data": []map[string]interface{}{
			{
				"object":                   "directory",
				"id":                       "scim_test123",
				"name":                     "Test Directory",
				"enterprise_connection_id": "entc_123",
				"endpoint_url":             "https://scim.example.com",
				"provider":                 "okta",
				"enabled":                  true,
				"created_at":               1640995200,
				"updated_at":               1640995200,
				"attribute_mapping":        map[string]string{"first_name": "first_name"},
			},
			{
				"object":                   "directory",
				"id":                       "scim_test456",
				"name":                     "Another Directory",
				"enterprise_connection_id": "entc_456",
				"endpoint_url":             "https://scim.example.com",
				"provider":                 "okta",
				"enabled":                  true,
				"created_at":               1640995200,
				"updated_at":               1640995200,
				"attribute_mapping":        map[string]string{"first_name": "given_name"},
			},
		},
		"total_count": int64(2),
	}

	responseJSON, _ := json.Marshal(response)

	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(responseJSON),
			Method: http.MethodGet,
			Path:   "/v1/directories",
			Query: &url.Values{
				"limit":  []string{"10"},
				"offset": []string{"0"},
			},
		},
	}

	client := NewClient(config)
	params := &ListParams{}
	params.Limit = clerk.Int64(10)
	params.Offset = clerk.Int64(0)

	list, err := client.List(context.Background(), params)
	require.NoError(t, err)
	assert.Equal(t, int64(2), list.TotalCount)
	assert.Len(t, list.Directories, 2)
	assert.Equal(t, "scim_test123", list.Directories[0].ID)
	assert.Equal(t, map[string]string{"first_name": "first_name"}, list.Directories[0].AttributeMapping)
	assert.Equal(t, "scim_test456", list.Directories[1].ID)
	assert.Equal(t, map[string]string{"first_name": "given_name"}, list.Directories[1].AttributeMapping)
}

func TestListByOrganization(t *testing.T) {
	t.Parallel()

	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(`{"data":[{"object":"directory","id":"scim_test123","organization_id":"org_123"}],"total_count":1}`),
			Method: http.MethodGet,
			Path:   "/v1/directories",
			Query: &url.Values{
				"limit":           []string{"10"},
				"organization_id": []string{"org_123"},
			},
		},
	}

	client := NewClient(config)
	params := &ListParams{OrganizationID: clerk.String("org_123")}
	params.Limit = clerk.Int64(10)

	list, err := client.List(context.Background(), params)
	require.NoError(t, err)
	assert.Equal(t, int64(1), list.TotalCount)
	require.Len(t, list.Directories, 1)
	require.NotNil(t, list.Directories[0].OrganizationID)
	assert.Equal(t, "org_123", *list.Directories[0].OrganizationID)
}

func TestDelete(t *testing.T) {
	t.Parallel()

	response := map[string]any{
		"object":  "directory",
		"id":      "scim_test123",
		"deleted": true,
	}

	responseJSON, _ := json.Marshal(response)

	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(responseJSON),
			Method: http.MethodDelete,
			Path:   "/v1/directories/scim_test123",
		},
	}

	client := NewClient(config)
	deletedResource, err := client.Delete(context.Background(), "scim_test123")
	require.NoError(t, err)
	assert.Equal(t, "scim_test123", deletedResource.ID)
	assert.True(t, deletedResource.Deleted)
}

func TestRotateAPIKey(t *testing.T) {
	t.Parallel()

	response := map[string]interface{}{
		"object":                   "directory",
		"id":                       "scim_test123",
		"name":                     "Test Directory",
		"enterprise_connection_id": "entc_123",
		"endpoint_url":             "https://scim.example.com",
		"provider":                 "okta",
		"enabled":                  true,
		"api_key":                  "sk_new_rotated_key",
		"created_at":               1640995200,
		"updated_at":               1640995200,
	}

	responseJSON, _ := json.Marshal(response)

	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(responseJSON),
			Method: http.MethodPost,
			Path:   "/v1/directories/scim_test123/rotate_api_key",
		},
	}

	client := NewClient(config)
	directory, err := client.RotateAPIKey(context.Background(), "scim_test123")
	require.NoError(t, err)
	assert.Equal(t, "scim_test123", directory.ID)
	assert.Equal(t, "Test Directory", directory.Name)
	assert.Equal(t, "sk_new_rotated_key", *directory.APIKey)
}

func TestAddCredentials(t *testing.T) {
	t.Parallel()

	response := map[string]interface{}{
		"object":                   "directory",
		"id":                       "scim_test123",
		"name":                     "Test Directory",
		"enterprise_connection_id": "entc_123",
		"provider":                 "google",
		"enabled":                  true,
		"credentials_configured":   true,
		"created_at":               1640995200,
		"updated_at":               1640995200,
	}

	responseJSON, _ := json.Marshal(response)

	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(responseJSON),
			Method: http.MethodPost,
			Path:   "/v1/directories/scim_test123/credentials",
		},
	}

	client := NewClient(config)
	directory, err := client.AddCredentials(context.Background(), "scim_test123", &CredentialsParams{
		ServiceAccountJSON: clerk.String(`{"type":"service_account"}`),
		SubjectEmail:       clerk.String("admin@example.com"),
	})
	require.NoError(t, err)
	assert.Equal(t, "scim_test123", directory.ID)
	assert.True(t, directory.Enabled)
	require.NotNil(t, directory.CredentialsConfigured)
	assert.True(t, *directory.CredentialsConfigured)
}

func TestSync(t *testing.T) {
	t.Parallel()

	config := &clerk.ClientConfig{}
	config.HTTPClient = &http.Client{
		Transport: &clerktest.RoundTripper{
			T:      t,
			Out:    json.RawMessage(`{}`),
			Method: http.MethodPost,
			Path:   "/v1/directories/scim_test123/sync",
		},
	}

	client := NewClient(config)
	err := client.Sync(context.Background(), "scim_test123")
	require.NoError(t, err)
}
