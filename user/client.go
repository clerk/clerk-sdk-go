// Package user provides the Users API.
package user

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/clerk/clerk-sdk-go/v2/email"
)

//go:generate go run ../cmd/gen/main.go

const path = "/users"

// Client is used to invoke the Users API.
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
	EmailAddresses          *[]string        `json:"email_address,omitempty"`
	PhoneNumbers            *[]string        `json:"phone_number,omitempty"`
	Web3Wallets             *[]string        `json:"web3_wallet,omitempty"`
	Username                *string          `json:"username,omitempty"`
	Password                *string          `json:"password,omitempty"`
	FirstName               *string          `json:"first_name,omitempty"`
	LastName                *string          `json:"last_name,omitempty"`
	ExternalID              *string          `json:"external_id,omitempty"`
	UnsafeMetadata          *json.RawMessage `json:"unsafe_metadata,omitempty"`
	PublicMetadata          *json.RawMessage `json:"public_metadata,omitempty"`
	PrivateMetadata         *json.RawMessage `json:"private_metadata,omitempty"`
	PasswordDigest          *string          `json:"password_digest,omitempty"`
	PasswordHasher          *string          `json:"password_hasher,omitempty"`
	SkipPasswordRequirement *bool            `json:"skip_password_requirement,omitempty"`
	SkipPasswordChecks      *bool            `json:"skip_password_checks,omitempty"`
	// SkipRestrictionChecks exempts this user from the instance's allowlist,
	// blocklist, blocked disposable email domains and blocked email
	// subaddresses. Those settings otherwise reject a matching identifier here
	// just as they do at sign-up, so a backend creating a user it already
	// trusts sets this rather than editing the instance's own lists.
	SkipRestrictionChecks     *bool     `json:"skip_restriction_checks,omitempty"`
	TOTPSecret                *string   `json:"totp_secret,omitempty"`
	BackupCodes               *[]string `json:"backup_codes,omitempty"`
	DeleteSelfEnabled         *bool     `json:"delete_self_enabled,omitempty"`
	CreateOrganizationEnabled *bool     `json:"create_organization_enabled,omitempty"`
	CreateOrganizationsLimit  *int      `json:"create_organizations_limit,omitempty"`
	// Specified in RFC3339 format
	LegalAcceptedAt *string `json:"legal_accepted_at,omitempty"`
	SkipLegalChecks *bool   `json:"skip_legal_checks,omitempty"`
	// Specified in RFC3339 format
	CreatedAt *string `json:"created_at,omitempty"`
	// Specified in BCP-47 format
	Locale   *string `json:"locale,omitempty"`
	Timezone *string `json:"timezone,omitempty"`
}

// Create creates a new user.
func (c *Client) Create(ctx context.Context, params *CreateParams) (*clerk.User, error) {
	req := clerk.NewAPIRequest(http.MethodPost, path)
	req.SetParams(params)
	resource := &clerk.User{}
	err := c.Backend.Call(ctx, req, resource)
	return resource, err
}

// Get retrieves details about the user.
func (c *Client) Get(ctx context.Context, id string) (*clerk.User, error) {
	path, err := clerk.JoinPath(path, id)
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodGet, path)
	resource := &clerk.User{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}

type UpdateParams struct {
	clerk.APIParams
	FirstName                        *string `json:"first_name,omitempty"`
	LastName                         *string `json:"last_name,omitempty"`
	PrimaryEmailAddressID            *string `json:"primary_email_address_id,omitempty"`
	NotifyPrimaryEmailAddressChanged *bool   `json:"notify_primary_email_address_changed,omitempty"`
	PrimaryPhoneNumberID             *string `json:"primary_phone_number_id,omitempty"`
	PrimaryWeb3WalletID              *string `json:"primary_web3_wallet_id,omitempty"`
	Username                         *string `json:"username,omitempty"`
	ProfileImageID                   *string `json:"profile_image_id,omitempty"`
	ProfileImage                     *string `json:"profile_image,omitempty"`
	Password                         *string `json:"password,omitempty"`
	PasswordDigest                   *string `json:"password_digest,omitempty"`
	PasswordHasher                   *string `json:"password_hasher,omitempty"`
	SkipPasswordChecks               *bool   `json:"skip_password_checks,omitempty"`
	SignOutOfOtherSessions           *bool   `json:"sign_out_of_other_sessions,omitempty"`
	ExternalID                       *string `json:"external_id,omitempty"`
	// ResetDeviceTrust, when true, also forgets all of the user's devices. The
	// user's next sign-in on any device counts as a new device. It requires a
	// new Password or PasswordDigest, and SignOutOfOtherSessions set to true.
	ResetDeviceTrust *bool `json:"reset_device_trust,omitempty"`
	// Deprecated: Use ReplaceMetadata (replace) or UpdateMetadata (merge) instead.
	// When set on UpdateParams, the SDK routes this field through PUT /users/{id}/metadata.
	PublicMetadata *json.RawMessage `json:"public_metadata,omitempty"`
	// Deprecated: Use ReplaceMetadata (replace) or UpdateMetadata (merge) instead.
	// When set on UpdateParams, the SDK routes this field through PUT /users/{id}/metadata.
	PrivateMetadata *json.RawMessage `json:"private_metadata,omitempty"`
	// Deprecated: Use ReplaceMetadata (replace) or UpdateMetadata (merge) instead.
	// When set on UpdateParams, the SDK routes this field through PUT /users/{id}/metadata.
	UnsafeMetadata            *json.RawMessage `json:"unsafe_metadata,omitempty"`
	TOTPSecret                *string          `json:"totp_secret,omitempty"`
	BackupCodes               *[]string        `json:"backup_codes,omitempty"`
	DeleteSelfEnabled         *bool            `json:"delete_self_enabled,omitempty"`
	CreateOrganizationEnabled *bool            `json:"create_organization_enabled,omitempty"`
	CreateOrganizationsLimit  *int             `json:"create_organizations_limit,omitempty"`
	// Specified in RFC3339 format
	LegalAcceptedAt *string `json:"legal_accepted_at,omitempty"`
	SkipLegalChecks *bool   `json:"skip_legal_checks,omitempty"`
	// Specified in RFC3339 format
	CreatedAt *string `json:"created_at,omitempty"`
	// Specified in BCP-47 format
	Locale   *string `json:"locale,omitempty"`
	Timezone *string `json:"timezone,omitempty"`
}

// Update updates a user.
//
// If any of the deprecated metadata fields on UpdateParams is set, the
// SDK splits the call: non-metadata fields are sent via PATCH /users/{id}
// and the metadata fields are then sent via PUT /users/{id}/metadata (the dedicated metadata endpoint).
// When only metadata fields are set, the PATCH call is skipped. The returned user
// reflects the response of the final call made.
func (c *Client) Update(ctx context.Context, id string, params *UpdateParams) (*clerk.User, error) {
	hasMetadata := params != nil && (params.PublicMetadata != nil || params.PrivateMetadata != nil || params.UnsafeMetadata != nil)

	if !hasMetadata {
		return c.updateUser(ctx, id, params)
	}

	metadataParams := &ReplaceMetadataParams{
		APIParams:       params.APIParams,
		PublicMetadata:  params.PublicMetadata,
		PrivateMetadata: params.PrivateMetadata,
		UnsafeMetadata:  params.UnsafeMetadata,
	}

	stripped := *params
	stripped.PublicMetadata = nil
	stripped.PrivateMetadata = nil
	stripped.UnsafeMetadata = nil

	if hasNonMetadataUpdateFields(&stripped) {
		if _, err := c.updateUser(ctx, id, &stripped); err != nil {
			return nil, err
		}
	}

	return c.ReplaceMetadata(ctx, id, metadataParams)
}

func (c *Client) updateUser(ctx context.Context, id string, params *UpdateParams) (*clerk.User, error) {
	path, err := clerk.JoinPath(path, id)
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodPatch, path)
	req.SetParams(params)
	resource := &clerk.User{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}

func hasNonMetadataUpdateFields(p *UpdateParams) bool {
	return p.FirstName != nil ||
		p.LastName != nil ||
		p.PrimaryEmailAddressID != nil ||
		p.NotifyPrimaryEmailAddressChanged != nil ||
		p.PrimaryPhoneNumberID != nil ||
		p.PrimaryWeb3WalletID != nil ||
		p.Username != nil ||
		p.ProfileImageID != nil ||
		p.ProfileImage != nil ||
		p.Password != nil ||
		p.PasswordDigest != nil ||
		p.PasswordHasher != nil ||
		p.SkipPasswordChecks != nil ||
		p.SignOutOfOtherSessions != nil ||
		p.ResetDeviceTrust != nil ||
		p.ExternalID != nil ||
		p.TOTPSecret != nil ||
		p.BackupCodes != nil ||
		p.DeleteSelfEnabled != nil ||
		p.CreateOrganizationEnabled != nil ||
		p.CreateOrganizationsLimit != nil ||
		p.LegalAcceptedAt != nil ||
		p.SkipLegalChecks != nil ||
		p.CreatedAt != nil ||
		p.Locale != nil ||
		p.Timezone != nil
}

type UpdateProfileImageParams struct {
	clerk.APIParams
	File multipart.File `json:"-"`
}

func (params *UpdateProfileImageParams) ToMultipart() ([]byte, string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	file, err := w.CreateFormFile("file", "profileImage")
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

// UpdateProfileImage sets or replaces the user's profile image.
func (c *Client) UpdateProfileImage(ctx context.Context, id string, params *UpdateProfileImageParams) (*clerk.User, error) {
	path, err := clerk.JoinPath(path, id, "/profile_image")
	if err != nil {
		return nil, err
	}
	req := clerk.NewMultipartAPIRequest(http.MethodPost, path)
	req.SetParams(params)
	resource := &clerk.User{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}

// DeleteProfileImage deletes the user's profile image.
func (c *Client) DeleteProfileImage(ctx context.Context, id string) (*clerk.User, error) {
	path, err := clerk.JoinPath(path, id, "/profile_image")
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodDelete, path)
	resource := &clerk.User{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}

type UpdateMetadataParams struct {
	clerk.APIParams
	PublicMetadata  *json.RawMessage `json:"public_metadata,omitempty"`
	PrivateMetadata *json.RawMessage `json:"private_metadata,omitempty"`
	UnsafeMetadata  *json.RawMessage `json:"unsafe_metadata,omitempty"`
}

// UpdateMetadata updates the user's metadata by merging the
// provided values with the existing ones.
func (c *Client) UpdateMetadata(ctx context.Context, id string, params *UpdateMetadataParams) (*clerk.User, error) {
	path, err := clerk.JoinPath(path, id, "/metadata")
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodPatch, path)
	req.SetParams(params)
	resource := &clerk.User{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}

type ReplaceMetadataParams struct {
	clerk.APIParams
	PublicMetadata  *json.RawMessage `json:"public_metadata,omitempty"`
	PrivateMetadata *json.RawMessage `json:"private_metadata,omitempty"`
	UnsafeMetadata  *json.RawMessage `json:"unsafe_metadata,omitempty"`
}

// ReplaceMetadata replaces the user's metadata. Each metadata
// field included in the request overwrites the stored value
// (rather than merging with it). Fields omitted from the request
// are left untouched. To clear metadata, pass an empty object
// ({}) for that field.
func (c *Client) ReplaceMetadata(ctx context.Context, id string, params *ReplaceMetadataParams) (*clerk.User, error) {
	path, err := clerk.JoinPath(path, id, "/metadata")
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodPut, path)
	req.SetParams(params)
	resource := &clerk.User{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}

// SendEmailParams is the email for SendEmail: the fields of email.SendParams
// except To, since the user is the recipient.
//
// Experimental: The Email API is internal and not yet public. It is subject
// to change. It is advised to pin the SDK version to avoid breaking changes.
// See https://clerk.com/docs/pinning.
type SendEmailParams struct {
	// IdempotencyKey deduplicates retries of the same logical send. See
	// email.SendParams.IdempotencyKey.
	IdempotencyKey string
	// From must use the instance's exact verified production sending domain.
	From email.Mailbox
	// ReplyTo, when set, is where replies go. It may use another domain than
	// From; Clerk doesn't receive mail for it.
	ReplyTo *email.Mailbox
	// Subject is limited to 998 characters.
	Subject string
	// At least one of HTML and Text is required. Their combined UTF-8 encoding
	// is limited to 50,000 bytes.
	HTML string
	Text string
	// CC and BCC are email addresses without display names. An email has at
	// most 50 recipients including the user, with no address twice.
	CC  []string
	BCC []string
	// Headers holds up to 20 threading, unsubscribe or custom X-* headers.
	// Clerk refuses headers that control the email provider.
	Headers map[string]string
	// Attachments holds up to 10 files, together up to 1 MiB.
	Attachments []email.Attachment
}

// SendEmail sends a transactional email to the user's primary email address.
// It sends the same request as email.Send with To set to the user's ID.
//
// Experimental: This method calls an internal, not-yet-public endpoint and is
// subject to change. It is advised to pin the SDK version to avoid breaking
// changes. See https://clerk.com/docs/pinning.
func (c *Client) SendEmail(ctx context.Context, userID string, params *SendEmailParams) (*clerk.Email, error) {
	if userID == "" {
		return nil, errors.New("user: user ID is required")
	}
	if params == nil {
		return nil, errors.New("user: send email params are required")
	}
	return (&email.Client{Backend: c.Backend}).Send(ctx, &email.SendParams{
		IdempotencyKey: params.IdempotencyKey,
		To:             email.Recipient{UserID: userID},
		From:           params.From,
		ReplyTo:        params.ReplyTo,
		Subject:        params.Subject,
		HTML:           params.HTML,
		Text:           params.Text,
		CC:             params.CC,
		BCC:            params.BCC,
		Headers:        params.Headers,
		Attachments:    params.Attachments,
	})
}

// Delete deletes a user.
func (c *Client) Delete(ctx context.Context, id string) (*clerk.DeletedResource, error) {
	path, err := clerk.JoinPath(path, id)
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodDelete, path)
	resource := &clerk.DeletedResource{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}

type ListParams struct {
	clerk.APIParams
	clerk.ListParams
	OrderBy           *string  `json:"order_by,omitempty"`
	Query             *string  `json:"query,omitempty"`
	EmailAddressQuery *string  `json:"email_address_query,omitempty"`
	PhoneNumberQuery  *string  `json:"phone_number_query,omitempty"`
	UsernameQuery     *string  `json:"username_query,omitempty"`
	NameQuery         *string  `json:"name_query,omitempty"`
	Banned            *bool    `json:"banned,omitempty"`
	EmailAddresses    []string `json:"email_address,omitempty"`
	ExternalIDs       []string `json:"external_id,omitempty"`
	PhoneNumbers      []string `json:"phone_number,omitempty"`
	Web3Wallets       []string `json:"web3_wallet,omitempty"`
	Usernames         []string `json:"username,omitempty"`
	UserIDs           []string `json:"user_id,omitempty"`
	// OrganizationIDs filters users that have memberships to the given organizations. For each organization ID, the
	// + and - can be prepended to the ID, which denote whether the respective organization should be included or
	// excluded from the result set. Accepts up to 100 organization IDs.
	OrganizationIDs []string `json:"organization_id,omitempty"`
	// Deprecated: Prefer using the LastActiveAtAfter parameter, which has
	// identical functionality. This parameter is just being renamed.
	LastActiveAtSince  *int64 `json:"last_active_at_since,omitempty"`
	CreatedAtBefore    *int64 `json:"created_at_before,omitempty"`
	CreatedAtAfter     *int64 `json:"created_at_after,omitempty"`
	LastActiveAtBefore *int64 `json:"last_active_at_before,omitempty"`
	LastActiveAtAfter  *int64 `json:"last_active_at_after,omitempty"`
	LastSignInAtBefore *int64 `json:"last_sign_in_at_before,omitempty"`
	LastSignInAtAfter  *int64 `json:"last_sign_in_at_after,omitempty"`
}

// ToQuery returns url.Values from the params.
func (params *ListParams) ToQuery() url.Values {
	q := params.ListParams.ToQuery()
	if params.OrderBy != nil {
		q.Add("order_by", *params.OrderBy)
	}
	if params.Query != nil {
		q.Add("query", *params.Query)
	}
	if params.EmailAddressQuery != nil {
		q.Add("email_address_query", *params.EmailAddressQuery)
	}
	if params.PhoneNumberQuery != nil {
		q.Add("phone_number_query", *params.PhoneNumberQuery)
	}
	if params.UsernameQuery != nil {
		q.Add("username_query", *params.UsernameQuery)
	}
	if params.NameQuery != nil {
		q.Add("name_query", *params.NameQuery)
	}
	if params.Banned != nil {
		q.Add("banned", strconv.FormatBool(*params.Banned))
	}

	for _, v := range params.EmailAddresses {
		q.Add("email_address", v)
	}
	for _, v := range params.ExternalIDs {
		q.Add("external_id", v)
	}
	for _, v := range params.PhoneNumbers {
		q.Add("phone_number", v)
	}
	for _, v := range params.Web3Wallets {
		q.Add("web3_wallet", v)
	}
	for _, v := range params.Usernames {
		q.Add("username", v)
	}
	for _, v := range params.UserIDs {
		q.Add("user_id", v)
	}
	for _, v := range params.OrganizationIDs {
		q.Add("organization_id", v)
	}
	if params.LastActiveAtSince != nil {
		q.Add("last_active_at_since", strconv.FormatInt(*params.LastActiveAtSince, 10))
	}
	if params.CreatedAtBefore != nil {
		q.Add("created_at_before", strconv.FormatInt(*params.CreatedAtBefore, 10))
	}
	if params.CreatedAtAfter != nil {
		q.Add("created_at_after", strconv.FormatInt(*params.CreatedAtAfter, 10))
	}
	if params.LastActiveAtBefore != nil {
		q.Add("last_active_at_before", strconv.FormatInt(*params.LastActiveAtBefore, 10))
	}
	if params.LastActiveAtAfter != nil {
		q.Add("last_active_at_after", strconv.FormatInt(*params.LastActiveAtAfter, 10))
	}
	if params.LastSignInAtBefore != nil {
		q.Add("last_sign_in_at_before", strconv.FormatInt(*params.LastSignInAtBefore, 10))
	}
	if params.LastSignInAtAfter != nil {
		q.Add("last_sign_in_at_after", strconv.FormatInt(*params.LastSignInAtAfter, 10))
	}
	return q
}

// List returns a list of users.
func (c *Client) List(ctx context.Context, params *ListParams) (*clerk.UserList, error) {
	// The Clerk API returns the results of GET /v1/users as an
	// array. In order to build the final response that includes
	// the total count, we need to make two API calls.
	// GET /v1/users retrieves the actual results
	// GET /v1/users/count retrieves the total count
	// The response is then synthesized from the individual responses.

	// GET /v1/users
	req := clerk.NewAPIRequest(http.MethodGet, path)
	req.SetParams(params)
	data := &userList{}
	err := c.Backend.Call(ctx, req, data)
	if err != nil {
		return nil, err
	}

	// GET /v1/users/count
	totalCount, err := c.Count(ctx, params)
	if err != nil {
		return nil, err
	}

	users := []*clerk.User(*data)
	return &clerk.UserList{
		Users:      users,
		TotalCount: totalCount.TotalCount,
	}, nil
}

// ListWithoutCount returns a list of users without fetching the total count.
// Unlike [*Client.List], it makes no request to GET /v1/users/count, which
// can be slow for a search over many users. There is no total, so page until
// a page holds fewer users than the limit.
func (c *Client) ListWithoutCount(ctx context.Context, params *ListParams) ([]*clerk.User, error) {
	req := clerk.NewAPIRequest(http.MethodGet, path)
	req.SetParams(params)
	data := &userList{}
	err := c.Backend.Call(ctx, req, data)
	if err != nil {
		return nil, err
	}
	return []*clerk.User(*data), nil
}

// Count returns the total count of users satisfying the parameters.
func (c *Client) Count(ctx context.Context, params *ListParams) (*TotalCount, error) {
	path, err := clerk.JoinPath(path, "/count")
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodGet, path)
	req.SetParams(params)
	resource := &TotalCount{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}

// Custom type needed in order to store the GET /v1/users results
// array.
type userList []*clerk.User

// Read implements the clerk.ResponseReader interface.
// The implementation is empty, meaning that we'll lose
// the raw response from the server.
func (_ *userList) Read(res *clerk.APIResponse) {
	// no-op
}

// Response schema for GET /v1/users/count
type TotalCount struct {
	clerk.APIResource
	Object     string `json:"object"`
	TotalCount int64  `json:"total_count"`
}

// Values for [SearchParams.RemainingCount].
const (
	RemainingCount100   = "100"
	RemainingCount1000  = "1000"
	RemainingCount10000 = "10000"
	RemainingCountExact = "exact"
)

type SearchParams struct {
	clerk.APIParams
	UserIDs            []string `json:"user_id,omitempty"`
	ExternalIDs        []string `json:"external_id,omitempty"`
	OrganizationIDs    []string `json:"organization_id,omitempty"`
	EmailAddresses     []string `json:"email_address,omitempty"`
	PhoneNumbers       []string `json:"phone_number,omitempty"`
	Usernames          []string `json:"username,omitempty"`
	Web3Wallets        []string `json:"web3_wallet,omitempty"`
	Provider           *string  `json:"provider,omitempty"`
	ProviderUserIDs    []string `json:"provider_user_id,omitempty"`
	LastActiveAtBefore *int64   `json:"last_active_at_before,omitempty"`
	LastActiveAtAfter  *int64   `json:"last_active_at_after,omitempty"`
	LastSignInAtBefore *int64   `json:"last_sign_in_at_before,omitempty"`
	LastSignInAtAfter  *int64   `json:"last_sign_in_at_after,omitempty"`
	CreatedAtBefore    *int64   `json:"created_at_before,omitempty"`
	CreatedAtAfter     *int64   `json:"created_at_after,omitempty"`
	Query              *string  `json:"query,omitempty"`
	EmailAddressQuery  *string  `json:"email_address_query,omitempty"`
	PhoneNumberQuery   *string  `json:"phone_number_query,omitempty"`
	UsernameQuery      *string  `json:"username_query,omitempty"`
	NameQuery          *string  `json:"name_query,omitempty"`
	OrderBy            *string  `json:"order_by,omitempty"`
	Banned             *bool    `json:"banned,omitempty"`
	Deprovisioned      *bool    `json:"deprovisioned,omitempty"`
	// Metadata filters are ANDed together. Accepts up to 10 filters.
	Metadata      []SearchMetadataFilter `json:"metadata,omitempty"`
	Limit         *int64                 `json:"limit,omitempty"`
	StartingAfter *string                `json:"starting_after,omitempty"`
	EndingBefore  *string                `json:"ending_before,omitempty"`
	// RemainingCount asks the cursor to report how many users remain from the
	// start of this page, up to a ceiling or exactly. It is one of the
	// RemainingCount* constants. An exact count can fail with a 422 if it does
	// not finish in time.
	RemainingCount *string `json:"remaining_count,omitempty"`
}

// SearchMetadataFilter matches users on a single metadata key.
type SearchMetadataFilter struct {
	// One of "public", "private" or "unsafe".
	Scope string `json:"scope"`
	Key   string `json:"key"`
	// Required when Match is "equals", not allowed when it is "exists".
	Value *string `json:"value,omitempty"`
	// One of "equals" or "exists".
	Match  string `json:"match"`
	Negate *bool  `json:"negate,omitempty"`
}

// ToQuery returns url.Values from the params. It always sets
// pagination=cursor. Each metadata filter is sent as its own
// JSON-encoded metadata value.
func (params *SearchParams) ToQuery() url.Values {
	q := url.Values{}
	q.Set("pagination", "cursor")
	for _, v := range params.UserIDs {
		q.Add("user_id", v)
	}
	for _, v := range params.ExternalIDs {
		q.Add("external_id", v)
	}
	for _, v := range params.OrganizationIDs {
		q.Add("organization_id", v)
	}
	for _, v := range params.EmailAddresses {
		q.Add("email_address", v)
	}
	for _, v := range params.PhoneNumbers {
		q.Add("phone_number", v)
	}
	for _, v := range params.Usernames {
		q.Add("username", v)
	}
	for _, v := range params.Web3Wallets {
		q.Add("web3_wallet", v)
	}
	if params.Provider != nil {
		q.Add("provider", *params.Provider)
	}
	for _, v := range params.ProviderUserIDs {
		q.Add("provider_user_id", v)
	}
	if params.LastActiveAtBefore != nil {
		q.Add("last_active_at_before", strconv.FormatInt(*params.LastActiveAtBefore, 10))
	}
	if params.LastActiveAtAfter != nil {
		q.Add("last_active_at_after", strconv.FormatInt(*params.LastActiveAtAfter, 10))
	}
	if params.LastSignInAtBefore != nil {
		q.Add("last_sign_in_at_before", strconv.FormatInt(*params.LastSignInAtBefore, 10))
	}
	if params.LastSignInAtAfter != nil {
		q.Add("last_sign_in_at_after", strconv.FormatInt(*params.LastSignInAtAfter, 10))
	}
	if params.CreatedAtBefore != nil {
		q.Add("created_at_before", strconv.FormatInt(*params.CreatedAtBefore, 10))
	}
	if params.CreatedAtAfter != nil {
		q.Add("created_at_after", strconv.FormatInt(*params.CreatedAtAfter, 10))
	}
	if params.Query != nil {
		q.Add("query", *params.Query)
	}
	if params.EmailAddressQuery != nil {
		q.Add("email_address_query", *params.EmailAddressQuery)
	}
	if params.PhoneNumberQuery != nil {
		q.Add("phone_number_query", *params.PhoneNumberQuery)
	}
	if params.UsernameQuery != nil {
		q.Add("username_query", *params.UsernameQuery)
	}
	if params.NameQuery != nil {
		q.Add("name_query", *params.NameQuery)
	}
	if params.OrderBy != nil {
		q.Add("order_by", *params.OrderBy)
	}
	if params.Banned != nil {
		q.Add("banned", strconv.FormatBool(*params.Banned))
	}
	if params.Deprovisioned != nil {
		q.Add("deprovisioned", strconv.FormatBool(*params.Deprovisioned))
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
	if params.EndingBefore != nil {
		q.Add("ending_before", *params.EndingBefore)
	}
	if params.RemainingCount != nil {
		q.Add("remaining_count", *params.RemainingCount)
	}
	return q
}

// Search returns one page of users matching the parameters, or of all users
// when none are set. Pages are linked by the cursors in the response. Pass a
// cursor's StartingAfter to read the next page or its EndingBefore to read the
// previous one. A page read backward can hold fewer users than
// [SearchParams.Limit]. Cursors belong to the [SearchParams.OrderBy] and
// filters they were issued for.
func (c *Client) Search(ctx context.Context, params *SearchParams) (*clerk.UserSearchList, error) {
	if params == nil {
		// A nil params skips the query, and pagination=cursor must still be sent.
		params = &SearchParams{}
	}
	req := clerk.NewAPIRequest(http.MethodGet, path)
	req.SetParams(params)
	list := &clerk.UserSearchList{}
	err := c.Backend.Call(ctx, req, list)
	return list, err
}

type ListOAuthAccessTokensParams struct {
	clerk.APIParams
	ID       string `json:"-"`
	Provider string `json:"-"`
}

// ListOAuthAccessTokens retrieves a list of the user's access
// tokens for a specific OAuth provider.
func (c *Client) ListOAuthAccessTokens(ctx context.Context, params *ListOAuthAccessTokensParams) (*clerk.OAuthAccessTokenList, error) {
	path, err := clerk.JoinPath(path, params.ID, "/oauth_access_tokens", fmt.Sprintf("%s?paginated=true", params.Provider))
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodGet, path)
	req.SetParams(params)
	list := &clerk.OAuthAccessTokenList{}
	err = c.Backend.Call(ctx, req, list)
	return list, err
}

type DeleteMFAParams struct {
	clerk.APIParams
	ID string `json:"-"`
}

// DeleteMFA disables a user's multi-factor authentication methods.
func (c *Client) DeleteMFA(ctx context.Context, params *DeleteMFAParams) (*MultifactorAuthentication, error) {
	path, err := clerk.JoinPath(path, params.ID, "/mfa")
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodDelete, path)
	resource := &MultifactorAuthentication{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}

type MultifactorAuthentication struct {
	clerk.APIResource
	UserID string `json:"user_id"`
}

// Ban marks the user as banned.
func (c *Client) Ban(ctx context.Context, id string) (*clerk.User, error) {
	path, err := clerk.JoinPath(path, id, "/ban")
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodPost, path)
	resource := &clerk.User{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}

// Unban removes the ban for a user.
func (c *Client) Unban(ctx context.Context, id string) (*clerk.User, error) {
	path, err := clerk.JoinPath(path, id, "/unban")
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodPost, path)
	resource := &clerk.User{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}

// Lock marks the user as locked.
func (c *Client) Lock(ctx context.Context, id string) (*clerk.User, error) {
	path, err := clerk.JoinPath(path, id, "/lock")
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodPost, path)
	resource := &clerk.User{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}

// Unlock removes the lock for a user.
func (c *Client) Unlock(ctx context.Context, id string) (*clerk.User, error) {
	path, err := clerk.JoinPath(path, id, "/unlock")
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodPost, path)
	resource := &clerk.User{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}

type MergeParams struct {
	clerk.APIParams
	// FromUserID is the user to merge into the user the call is made for.
	// This user is deleted.
	FromUserID *string `json:"from_user_id,omitempty"`
	// DryRun returns the result of the merge without changing anything.
	DryRun *bool `json:"dry_run,omitempty"`
}

// Merge moves the identifications, connected accounts, second factors,
// organization memberships and metadata of the FromUserID user onto the user
// with the given id, then deletes the FromUserID user. Where both users have a
// value, the user with the given id keeps its own.
//
// A merge cannot be undone. Set DryRun to preview one.
func (c *Client) Merge(ctx context.Context, id string, params *MergeParams) (*clerk.UserMergeResult, error) {
	path, err := clerk.JoinPath(path, id, "/merge")
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodPost, path)
	req.SetParams(params)
	resource := &clerk.UserMergeResult{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}

type ListOrganizationMembershipsParams struct {
	clerk.APIParams
	clerk.ListParams
}

// ToQuery returns url.Values from the params.
func (params *ListOrganizationMembershipsParams) ToQuery() url.Values {
	return params.ListParams.ToQuery()
}

// ListOrganizationMemberships lists all the user's organization memberships.
func (c *Client) ListOrganizationMemberships(ctx context.Context, id string, params *ListOrganizationMembershipsParams) (*clerk.OrganizationMembershipList, error) {
	path, err := clerk.JoinPath(path, id, "/organization_memberships")
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodGet, path)
	req.SetParams(params)
	list := &clerk.OrganizationMembershipList{}
	err = c.Backend.Call(ctx, req, list)
	return list, err
}

type ListOrganizationInvitationsParams struct {
	clerk.APIParams
	clerk.ListParams
	UserID   string    `json:"-"`
	Statuses *[]string `json:"statuses,omitempty"`
}

// ToQuery returns url.Values from the params.
func (params *ListOrganizationInvitationsParams) ToQuery() url.Values {
	query := params.ListParams.ToQuery()

	if params.Statuses != nil {
		query["status"] = *params.Statuses
	}

	return query
}

// ListOrganizationInvitations lists all the user's organization invitations.
func (c *Client) ListOrganizationInvitations(ctx context.Context, params *ListOrganizationInvitationsParams) (*clerk.OrganizationInvitationList, error) {
	path, err := clerk.JoinPath(path, params.UserID, "/organization_invitations")
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodGet, path)
	req.SetParams(params)
	list := &clerk.OrganizationInvitationList{}
	err = c.Backend.Call(ctx, req, list)
	return list, err
}

// DeletePasskey deletes a passkey by its identification ID.
func (c *Client) DeletePasskey(ctx context.Context, userID, identificationID string) (*clerk.DeletedResource, error) {
	path, err := clerk.JoinPath(path, userID, "/passkeys", identificationID)
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodDelete, path)
	resource := &clerk.DeletedResource{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}

// DeleteWeb3Wallet deletes a web3 wallet by its identification ID.
func (c *Client) DeleteWeb3Wallet(ctx context.Context, userID, identificationID string) (*clerk.DeletedResource, error) {
	path, err := clerk.JoinPath(path, userID, "/web3_wallets", identificationID)
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodDelete, path)
	resource := &clerk.DeletedResource{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}

// Deprecated: CreateTOTP creates a TOTP (Time-based One-Time Password) for the user.
// The endpoint used for this method has been removed, we kept the method for backwards compatibility,
// and now it's a noop action.
func (c *Client) CreateTOTP(ctx context.Context, userID string) (*clerk.TOTP, error) {
	resource := &clerk.TOTP{
		Object: "totp",
	}
	return resource, nil
}

// DeleteTOTP deletes all the TOTPs from a given user.
func (c *Client) DeleteTOTP(ctx context.Context, userID string) (*MultifactorAuthentication, error) {
	path, err := clerk.JoinPath(path, userID, "/totp")
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodDelete, path)
	resource := &MultifactorAuthentication{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}

// DeleteBackupCode deletes all the backup codes from a given user.
func (c *Client) DeleteBackupCode(ctx context.Context, userID string) (*MultifactorAuthentication, error) {
	path, err := clerk.JoinPath(path, userID, "/backup_code")
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodDelete, path)
	resource := &MultifactorAuthentication{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}

type DeleteExternalAccountParams struct {
	clerk.APIParams
	UserID string `json:"-"`
	ID     string `json:"-"`
}

// DeleteExternalAccount deletes an external account by its ID.
func (c *Client) DeleteExternalAccount(ctx context.Context, params *DeleteExternalAccountParams) (*clerk.DeletedResource, error) {
	path, err := clerk.JoinPath(path, params.UserID, "/external_accounts", params.ID)
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodDelete, path)
	resource := &clerk.DeletedResource{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}

type VerifyPasswordParams struct {
	clerk.APIParams
	UserID   string `json:"-"`
	Password string `json:"password"`
}

// RemovePasswordParams contains options for removing a user's password.
type RemovePasswordParams struct {
	clerk.APIParams
	// SignOutOfOtherSessions revokes all of the user's active sessions when true.
	// Existing sessions remain active when omitted or false.
	SignOutOfOtherSessions *bool `json:"sign_out_of_other_sessions,omitempty"`
}

// RemovePassword removes a user's password without requiring their current password.
// Password removal is allowed even when the user has no other sign-in method configured.
// Existing sessions remain active by default. Set SignOutOfOtherSessions to true to revoke them.
func (c *Client) RemovePassword(ctx context.Context, userID string, params *RemovePasswordParams) (*clerk.User, error) {
	path, err := clerk.JoinPath(path, userID, "/remove_password")
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodPost, path)
	req.SetParams(params)
	resource := &clerk.User{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}

type VerifyPasswordResponse struct {
	clerk.APIResource
	Verified bool `json:"verified"`
}

// VerifyPassword verifies a user's password, returns an error if the password is incorrect.
func (c *Client) VerifyPassword(ctx context.Context, params *VerifyPasswordParams) (*VerifyPasswordResponse, error) {
	path, err := clerk.JoinPath(path, params.UserID, "/verify_password")
	if err != nil {
		return nil, err
	}
	req := clerk.NewAPIRequest(http.MethodPost, path)
	req.SetParams(params)
	resource := &VerifyPasswordResponse{}
	err = c.Backend.Call(ctx, req, resource)
	return resource, err
}
