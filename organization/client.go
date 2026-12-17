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

	"github.com/clerk/clerk-sdk-go/v2"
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

// Get retrieves details for an organization.
// The organization can be fetched by either the ID or its slug.
func (c *Client) Get(ctx context.Context, idOrSlug string) (*clerk.Organization, error) {
	return c.GetWithParams(ctx, idOrSlug, &GetParams{})
}

// GetWithParams retrieves details for an organization.
// The organization can be fetched by either the ID or its slug.
func (c *Client) GetWithParams(ctx context.Context, idOrSlug string, params *GetParams) (*clerk.Organization, error) {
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
	Name                  *string `json:"name,omitempty"`
	Slug                  *string `json:"slug,omitempty"`
	MaxAllowedMemberships *int64  `json:"max_allowed_memberships,omitempty"`
	// RoleSetKey is a preview field and is not available yet for all customers.
	// The use of this field will cause an error to be returned.
	RoleSetKey *string `json:"role_set_key,omitempty"`
	// Deprecated: Use ReplaceMetadata (replace) or UpdateMetadata (merge) instead.
	// When set on UpdateParams, the SDK routes this field through PUT /organizations/{id}/metadata.
	PublicMetadata *json.RawMessage `json:"public_metadata,omitempty"`
	// Deprecated: Use ReplaceMetadata (replace) or UpdateMetadata (merge) instead.
	// When set on UpdateParams, the SDK routes this field through PUT /organizations/{id}/metadata.
	PrivateMetadata    *json.RawMessage `json:"private_metadata,omitempty"`
	AdminDeleteEnabled *bool            `json:"admin_delete_enabled,omitempty"`
}

// Update updates an organization.
//
// If any of the deprecated metadata fields on UpdateParams is set, the
// SDK splits the call: non-metadata fields are sent via PATCH /organizations/{id}
// and the metadata fields are then sent via PUT /organizations/{id}/metadata (the dedicated metadata endpoint).
// When only metadata fields are set, the PATCH call is skipped. The returned organization
// reflects the response of the final call made.
func (c *Client) Update(ctx context.Context, id string, params *UpdateParams) (*clerk.Organization, error) {
	hasMetadata := params != nil && (params.PublicMetadata != nil || params.PrivateMetadata != nil)

	if !hasMetadata {
		return c.updateOrganization(ctx, id, params)
	}

	metadataParams := &ReplaceMetadataParams{
		APIParams:       params.APIParams,
		PublicMetadata:  params.PublicMetadata,
		PrivateMetadata: params.PrivateMetadata,
	}

	stripped := *params
	stripped.PublicMetadata = nil
	stripped.PrivateMetadata = nil

	if hasNonMetadataUpdateFields(&stripped) {
		if _, err := c.updateOrganization(ctx, id, &stripped); err != nil {
			return nil, err
		}
	}

	return c.ReplaceMetadata(ctx, id, metadataParams)
}

func (c *Client) updateOrganization(ctx context.Context, id string, params *UpdateParams) (*clerk.Organization, error) {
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

func hasNonMetadataUpdateFields(p *UpdateParams) bool {
	return p.Name != nil ||
		p.Slug != nil ||
		p.MaxAllowedMemberships != nil ||
		p.RoleSetKey != nil ||
		p.AdminDeleteEnabled != nil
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
// merging with it). Fields omitted from the request are left untouched.
// To clear a column, pass an empty object ({}) for that field.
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

// SearchParams contains the filters, sort order, and cursor for [Search].
type SearchParams struct {
	clerk.APIParams
	IncludeMembersCount                         *bool   `json:"include_members_count,omitempty"`
	IncludeMissingMemberWithElevatedPermissions *bool   `json:"include_missing_member_with_elevated_permissions,omitempty"`
	Query                                       *string `json:"query,omitempty"`
	// OrganizationIDs filters organizations by ID. Prepend "+" or "-" to an ID
	// to include or exclude it. Accepts up to 100 organization IDs.
	OrganizationIDs []string `json:"organization_id,omitempty"`
	// UserIDs filters organizations that include any of the specified users as
	// members. Prepend "+" or "-" to an ID to include or exclude it.
	UserIDs []string `json:"user_id,omitempty"`
	// FilterBy accepts "missing_member_with_elevated_permissions" or
	// "without_sso_connections". These values are mutually exclusive.
	// "missing_member_with_elevated_permissions" requires
	// IncludeMissingMemberWithElevatedPermissions to be true.
	FilterBy []string `json:"filter_by,omitempty"`
	// CreatedAtBefore matches organizations created before the given
	// Unix timestamp in milliseconds.
	CreatedAtBefore *int64 `json:"created_at_before,omitempty"`
	// CreatedAtAfter matches organizations created after the given
	// Unix timestamp in milliseconds.
	CreatedAtAfter *int64  `json:"created_at_after,omitempty"`
	Name           *string `json:"name,omitempty"`
	Slug           *string `json:"slug,omitempty"`
	// OrderBy supports "created_at", "+created_at", and "-created_at" (the
	// default). Other orderings are rejected in cursor mode.
	OrderBy *string `json:"order_by,omitempty"`
	// Metadata filters are ANDed together. Accepts up to 10 filters.
	Metadata      []SearchMetadataFilter `json:"metadata,omitempty"`
	Limit         *int64                 `json:"limit,omitempty"`
	StartingAfter *string                `json:"starting_after,omitempty"`
}

// SearchMetadataFilter matches organizations on a single metadata key.
type SearchMetadataFilter struct {
	// One of "public" or "private".
	Scope string `json:"scope"`
	// A case-sensitive, dot-separated path into the metadata, e.g.
	// "billing.tier". Escape a literal dot in a key as `\.` and a backslash
	// as `\\`.
	Key string `json:"key"`
	// Required when Match is "equals", not allowed when it is "exists".
	// Matches a scalar value or array element case-sensitively; numeric and
	// boolean strings such as "250" and "true" also match JSON numbers and
	// booleans.
	Value *string `json:"value,omitempty"`
	// One of "equals" or "exists".
	Match string `json:"match"`
	// Negate inverts the filter. With "exists" it matches organizations that
	// do not hold Key; with "equals" it matches organizations that hold Key
	// with a different value.
	Negate *bool `json:"negate,omitempty"`
}

// ToQuery returns url.Values from the params. It always sets
// pagination=cursor. Each metadata filter is sent as its own
// JSON-encoded metadata value.
func (params *SearchParams) ToQuery() url.Values {
	q := url.Values{}
	q.Set("pagination", "cursor")
	if params.IncludeMembersCount != nil {
		q.Add("include_members_count", strconv.FormatBool(*params.IncludeMembersCount))
	}
	if params.IncludeMissingMemberWithElevatedPermissions != nil {
		q.Add("include_missing_member_with_elevated_permissions", strconv.FormatBool(*params.IncludeMissingMemberWithElevatedPermissions))
	}
	if params.Query != nil {
		q.Add("query", *params.Query)
	}
	for _, v := range params.OrganizationIDs {
		q.Add("organization_id", v)
	}
	for _, v := range params.UserIDs {
		q.Add("user_id", v)
	}
	for _, v := range params.FilterBy {
		q.Add("filter_by", v)
	}
	if params.CreatedAtBefore != nil {
		q.Add("created_at_before", strconv.FormatInt(*params.CreatedAtBefore, 10))
	}
	if params.CreatedAtAfter != nil {
		q.Add("created_at_after", strconv.FormatInt(*params.CreatedAtAfter, 10))
	}
	if params.Name != nil {
		q.Add("name", *params.Name)
	}
	if params.Slug != nil {
		q.Add("slug", *params.Slug)
	}
	if params.OrderBy != nil {
		q.Add("order_by", *params.OrderBy)
	}
	for _, v := range params.Metadata {
		// A filter holds only strings and bools, so marshalling cannot fail.
		filter, _ := json.Marshal(v)
		q.Add("metadata", string(filter))
	}
	if params.Limit != nil {
		q.Add("limit", strconv.FormatInt(*params.Limit, 10))
	}
	if params.StartingAfter != nil {
		q.Add("starting_after", *params.StartingAfter)
	}
	return q
}

// Search returns a page of organizations matching the provided filters.
// If params is nil, Search returns the first page of all organizations.
// By default, organizations are sorted by creation time, newest first.
//
// Search supports forward pagination only. While Cursor.HasNextPage is true,
// set [SearchParams.StartingAfter] to Cursor.StartingAfter from the response
// and call Search again with all other parameters unchanged.
//
// Results are eventually consistent. Recent changes to organizations may
// take time to appear in search results.
func (c *Client) Search(ctx context.Context, params *SearchParams) (*clerk.OrganizationSearchList, error) {
	if params == nil {
		// A nil params skips the query, and pagination=cursor must still be sent.
		params = &SearchParams{}
	}
	req := clerk.NewAPIRequest(http.MethodGet, path)
	req.SetParams(params)
	list := &clerk.OrganizationSearchList{}
	err := c.Backend.Call(ctx, req, list)
	return list, err
}
