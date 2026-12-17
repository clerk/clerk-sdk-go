package clerk

// Directory represents a directory resource.
type Directory struct {
	APIResource
	Object                 string  `json:"object"`
	ID                     string  `json:"id"`
	Name                   string  `json:"name"`
	SSOConnectionID        *string `json:"sso_connection_id"`
	EnterpriseConnectionID *string `json:"enterprise_connection_id"`
	OrganizationID         *string `json:"organization_id"`
	EndpointURL            string  `json:"endpoint_url"`
	Provider               string  `json:"provider"`
	Enabled                bool    `json:"enabled"`
	// Paused is set by an admin to stop syncing from the directory
	// without changing who has access: the SCIM gateway rejects pushes,
	// pulls skip the directory, and existing memberships are left alone.
	Paused                   bool `json:"paused"`
	GroupRoleMappingEnabled  bool `json:"group_role_mapping_enabled"`
	DisableDomainEnforcement bool `json:"disable_domain_enforcement"`
	// CredentialsConfigured is only returned for pull-based directories
	// (e.g. Google Workspace): whether validated provider credentials are
	// stored for the directory.
	CredentialsConfigured *bool             `json:"credentials_configured,omitempty"`
	APIKey                *string           `json:"api_key,omitempty"`
	CreatedAt             int64             `json:"created_at"`
	UpdatedAt             int64             `json:"updated_at"`
	AttributeMapping      map[string]string `json:"attribute_mapping,omitempty"`
}

// DirectoryList represents a paginated list of directories.
type DirectoryList struct {
	APIResource
	Directories []*Directory `json:"data"`
	TotalCount  int64        `json:"total_count"`
}
