package clerk

import "encoding/json"

type Organization struct {
	APIResource
	Object                               string   `json:"object"`
	ID                                   string   `json:"id"`
	Name                                 string   `json:"name"`
	Slug                                 string   `json:"slug"`
	ImageURL                             *string  `json:"image_url"`
	HasImage                             bool     `json:"has_image"`
	MembersCount                         *int64   `json:"members_count,omitempty"`
	RoleSet                              *RoleSet `json:"role_set,omitempty"`
	MissingMemberWithElevatedPermissions *bool    `json:"missing_member_with_elevated_permissions,omitempty"`
	PendingInvitationsCount              *int64   `json:"pending_invitations_count,omitempty"`
	MaxAllowedMemberships                int64    `json:"max_allowed_memberships"`
	MembershipLimitSetBy                 *string  `json:"membership_limit_set_by,omitempty"`
	AdminDeleteEnabled                   bool     `json:"admin_delete_enabled"`
	RoleSetKey                           *string  `json:"role_set_key,omitempty"`
	SelfServeSSOEnabled                  *bool    `json:"self_serve_sso_enabled,omitempty"`
	SelfServeDirectorySyncEnabled        *bool    `json:"self_serve_directory_sync_enabled,omitempty"`
	// ExclusiveMembership, when true, prevents members of this organization from
	// belonging to any other organization in the instance.
	//
	// ExclusiveMembership is a preview field and is not available yet for all customers.
	// It is only returned when the instance has exclusive membership enabled.
	ExclusiveMembership bool            `json:"exclusive_membership"`
	PublicMetadata      json.RawMessage `json:"public_metadata"`
	PrivateMetadata     json.RawMessage `json:"private_metadata"`
	CreatedBy           string          `json:"created_by"`
	CreatedAt           int64           `json:"created_at"`
	UpdatedAt           int64           `json:"updated_at"`
}

type OrganizationList struct {
	APIResource
	Organizations []*Organization `json:"data"`
	TotalCount    int64           `json:"total_count"`
}

// OrganizationSearchList holds a page of organization search results and its cursor.
type OrganizationSearchList struct {
	APIResource
	Organizations []*Organization           `json:"data"`
	Cursor        *OrganizationSearchCursor `json:"cursor"`
}

// OrganizationSearchCursor links a page of organizations to the next page.
type OrganizationSearchCursor struct {
	PaginationCursor
}

// ReassignmentMappings is a map of role keys to the new role key.
// NOTE: This is a preview struct and is not available yet for all customers.
type ReassignmentMappings map[string]string
