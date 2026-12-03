// Package organization provides the Organizations API.
package organization

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"

	"github.com/clerk/clerk-sdk-go/v3"
	"github.com/clerk/clerk-sdk-go/v3/optional"
)

//go:generate go run ../cmd/gen/main.go

const path = "/organizations"

// Client is used to invoke the Organizations API.
type Client struct {
	Backend clerk.Backend
}

func NewClient(config *clerk.ClientConfig) *Client {
	return &Client{
		Backend: clerk.NewBackend(&config.BackendConfig),
	}
}

type CreateParams struct {
	clerk.APIParams
	Name                  *string `json:"name,omitempty"`
	Slug                  *string `json:"slug,omitempty"`
	CreatedBy             *string `json:"created_by,omitempty"`
	MaxAllowedMemberships *int64  `json:"max_allowed_memberships,omitempty"`
	// RoleSetKey is a preview field and is not available yet for all customers.
	// The use of this field will cause an error to be returned.
	RoleSetKey      *string          `json:"role_set_key,omitempty"`
	PublicMetadata  *json.RawMessage `json:"public_metadata,omitempty"`
	PrivateMetadata *json.RawMessage `json:"private_metadata,omitempty"`
}

// Create creates a new organization.
func (c *Client) Create(ctx context.Context, params *CreateParams) (*clerk.Organization, error) {
	req := clerk.NewAPIRequest(http.MethodPost, path)
	req.SetParams(params)
	organization := &clerk.Organization{}
	err := c.Backend.Call(ctx, req, organization)
	return organization, err
}

type GetParams struct {
	clerk.APIParams
	IncludeMembersCount *bool `json:"include_members_count,omitempty"`
}

func (params *GetParams) ToQuery() url.Values {
	q := url.Values{}
	if params.IncludeMembersCount != nil {
		q.Set("include_members_count", strconv.FormatBool(*params.IncludeMembersCount))
	}
	return q
}

// GetWithParams retrieves details for an organization.
// The organization can be fetched by either the ID or its slug.
func (c *Client) Get(ctx context.Context, idOrSlug string, params *GetParams) (*clerk.Organization, error) {
	path, err := clerk.JoinPath(path, idOrSlug)
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodGet, path)
	req.SetParams(params)
	organization := &clerk.Organization{}
	err = c.Backend.Call(ctx, req, organization)
	return organization, err
}

type UpdateParams struct {
	clerk.APIParams
	Name                          *string                     `json:"name,omitempty"`
	Slug                          *string                     `json:"slug,omitempty"`
	MaxAllowedMemberships         *int64                      `json:"max_allowed_memberships,omitempty"`
	AdminDeleteEnabled            *bool                       `json:"admin_delete_enabled,omitempty"`
	RoleSetKey                    *string                     `json:"role_set_key,omitempty"`
	ReassignmentMappings          *clerk.ReassignmentMappings `json:"reassignment_mappings,omitempty"`
	SelfServeSSOEnabled           *bool                       `json:"self_serve_sso_enabled,omitempty"`
	SelfServeDirectorySyncEnabled *bool                       `json:"self_serve_directory_sync_enabled,omitempty"`
	// ExclusiveMembership, when true, prevents members of this organization from
	// belonging to any other organization in the instance. This is a preview field
	// and is not available yet for all customers. The instance must have exclusive
	// membership enabled for the value to be honored; otherwise the request will fail.
	ExclusiveMembership *bool `json:"exclusive_membership,omitempty"`
	// MFARequired overrides whether members must set up MFA while the
	// organization is active. Leave it unset to keep the current value, set
	// it to true or false to override the instance setting, or set it to
	// null with optional.BoolFromPtr(nil) to remove the override. This is a
	// preview field and is not available yet for all customers.
	MFARequired optional.Bool `json:"mfa_required,omitzero"`
}

// Update updates an organization.
func (c *Client) Update(ctx context.Context, id string, params *UpdateParams) (*clerk.Organization, error) {
	path, err := clerk.JoinPath(path, id)
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodPatch, path)
	req.SetParams(params)
	organization := &clerk.Organization{}
	err = c.Backend.Call(ctx, req, organization)
	return organization, err
}

type UpdateMetadataParams struct {
	clerk.APIParams
	PublicMetadata  *json.RawMessage `json:"public_metadata,omitempty"`
	PrivateMetadata *json.RawMessage `json:"private_metadata,omitempty"`
}

// UpdateMetadata updates the organization's metadata by merging the
// provided values with the existing ones.
func (c *Client) UpdateMetadata(ctx context.Context, id string, params *UpdateMetadataParams) (*clerk.Organization, error) {
	path, err := clerk.JoinPath(path, id, "/metadata")
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodPatch, path)
	req.SetParams(params)
	organization := &clerk.Organization{}
	err = c.Backend.Call(ctx, req, organization)
	return organization, err
}

type ReplaceMetadataParams struct {
	clerk.APIParams
	PublicMetadata  *json.RawMessage `json:"public_metadata,omitempty"`
	PrivateMetadata *json.RawMessage `json:"private_metadata,omitempty"`
}

// ReplaceMetadata replaces the organization's metadata. Each metadata
// field included in the request overwrites the stored value (rather than
// merging with it).
func (c *Client) ReplaceMetadata(ctx context.Context, id string, params *ReplaceMetadataParams) (*clerk.Organization, error) {
	path, err := clerk.JoinPath(path, id, "/metadata")
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodPut, path)
	req.SetParams(params)
	organization := &clerk.Organization{}
	err = c.Backend.Call(ctx, req, organization)
	return organization, err
}

// Delete deletes an organization.
func (c *Client) Delete(ctx context.Context, id string) (*clerk.DeletedResource, error) {
	path, err := clerk.JoinPath(path, id)
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodDelete, path)
	organization := &clerk.DeletedResource{}
	err = c.Backend.Call(ctx, req, organization)
	return organization, err
}

type UpdateLogoParams struct {
	clerk.APIParams
	File           multipart.File `json:"-"`
	UploaderUserID *string        `json:"-"`
}

// ToMultipart transforms the UpdateLogoParams to a multipart message
// that can be used as the request body.
// For multipart/form-data requests the Content-Type header needs to
// include each part's boundaries. ToMultipart returns the
// Content-Type after all parameters are added to the multipart.Writer.
func (params *UpdateLogoParams) ToMultipart() ([]byte, string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	if params.UploaderUserID != nil {
		uploaderUserID, err := w.CreateFormField("uploader_user_id")
		if err != nil {
			return nil, "", err
		}
		_, err = uploaderUserID.Write([]byte(*params.UploaderUserID))
		if err != nil {
			return nil, "", err
		}
	}

	file, err := w.CreateFormFile("file", "logo")
	if err != nil {
		return nil, "", err
	}
	defer params.File.Close()
	_, err = io.Copy(file, params.File)
	if err != nil {
		return nil, "", err
	}
	err = w.Close()
	if err != nil {
		return nil, "", err
	}
	return buf.Bytes(), w.FormDataContentType(), nil
}

// UpdateLogo sets or replaces the organization's logo.
func (c *Client) UpdateLogo(ctx context.Context, id string, params *UpdateLogoParams) (*clerk.Organization, error) {
	path, err := clerk.JoinPath(path, id, "/logo")
	if err != nil {
		return nil, err
	}
	req := clerk.NewMultipartAPIRequest(http.MethodPut, path)
	req.SetParams(params)
	organization := &clerk.Organization{}
	err = c.Backend.Call(ctx, req, organization)
	return organization, err
}

// DeleteLogo removes the organization's logo.
func (c *Client) DeleteLogo(ctx context.Context, id string) (*clerk.Organization, error) {
	path, err := clerk.JoinPath(path, id, "/logo")
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodDelete, path)
	organization := &clerk.Organization{}
	err = c.Backend.Call(ctx, req, organization)
	return organization, err
}

type ListParams struct {
	clerk.APIParams
	clerk.ListParams
	IncludeMembersCount                         *bool    `json:"include_members_count,omitempty"`
	IncludeMissingMemberWithElevatedPermissions *bool    `json:"include_missing_member_with_elevated_permissions,omitempty"`
	OrderBy                                     *string  `json:"order_by,omitempty"`
	Query                                       *string  `json:"query,omitempty"`
	UserIDs                                     []string `json:"user_id,omitempty"`
	FilterBy                                    []string `json:"filter_by,omitempty"`
	CreatedAtBefore                             *int64   `json:"created_at_before,omitempty"`
	CreatedAtAfter                              *int64   `json:"created_at_after,omitempty"`
	Slug                                        *string  `json:"slug,omitempty"`
	Name                                        *string  `json:"name,omitempty"`
}

// ToQuery returns query string values from the params.
func (params *ListParams) ToQuery() url.Values {
	q := params.ListParams.ToQuery()
	if params.IncludeMembersCount != nil {
		q.Set("include_members_count", strconv.FormatBool(*params.IncludeMembersCount))
	}
	if params.IncludeMissingMemberWithElevatedPermissions != nil {
		q.Set("include_missing_member_with_elevated_permissions", strconv.FormatBool(*params.IncludeMissingMemberWithElevatedPermissions))
	}
	if params.OrderBy != nil {
		q.Set("order_by", *params.OrderBy)
	}
	if params.Query != nil {
		q.Set("query", *params.Query)
	}
	if params.UserIDs != nil {
		q["user_id"] = params.UserIDs
	}
	if params.UserIDs != nil {
		q["user_id"] = params.UserIDs
	}
	if params.FilterBy != nil {
		q["filter_by"] = params.FilterBy
	}
	if params.CreatedAtBefore != nil {
		q.Set("created_at_before", strconv.FormatInt(*params.CreatedAtBefore, 10))
	}
	if params.CreatedAtAfter != nil {
		q.Set("created_at_after", strconv.FormatInt(*params.CreatedAtAfter, 10))
	}
	if params.Slug != nil {
		q.Set("slug", *params.Slug)
	}
	if params.Name != nil {
		q.Set("name", *params.Name)
	}
	return q
}

// List returns a list of organizations.
func (c *Client) List(ctx context.Context, params *ListParams) (*clerk.OrganizationList, error) {
	req := clerk.NewAPIRequest(http.MethodGet, path)
	req.SetParams(params)
	list := &clerk.OrganizationList{}
	err := c.Backend.Call(ctx, req, list)
	return list, err
}
