package clerk

// OrganizationAccessPolicyDomain is one domain a policy lists. Each proof's
// VerifiedAt is in Unix milliseconds. Its VerificationStrategy is backend_api
// when the proof was set through the Backend API without a challenge. Both
// are nil until the proof exists.
type OrganizationAccessPolicyDomain struct {
	Name                            string  `json:"name"`
	AffiliationVerified             bool    `json:"affiliation_verified"`
	AffiliationVerifiedAt           *int64  `json:"affiliation_verified_at"`
	AffiliationVerificationStrategy *string `json:"affiliation_verification_strategy"`
	OwnershipVerified               bool    `json:"ownership_verified"`
	OwnershipVerifiedAt             *int64  `json:"ownership_verified_at"`
	OwnershipVerificationStrategy   *string `json:"ownership_verification_strategy"`
}

type OrganizationAccessPolicyConnection struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

type OrganizationAccessPolicyDirectory struct {
	ID string `json:"id"`
}

// OrganizationAccessPolicyAuthentication is set on sso policies only.
type OrganizationAccessPolicyAuthentication struct {
	Connections        []*OrganizationAccessPolicyConnection `json:"connections"`
	Directories        []*OrganizationAccessPolicyDirectory  `json:"directories"`
	Provisioning       string                                `json:"provisioning"`
	ConnectionRequired bool                                  `json:"connection_required"`
	// Fallback is what happens to a user who signs in through the policy's
	// connections but is in none of its directories: blocked, request_access
	// or join_automatically. It is nil on a policy without a directory.
	Fallback *string `json:"fallback"`
}

type OrganizationAccessPolicy struct {
	APIResource
	Object         string                            `json:"object"`
	ID             string                            `json:"id"`
	OrganizationID string                            `json:"organization_id"`
	Default        bool                              `json:"default"`
	Domains        []*OrganizationAccessPolicyDomain `json:"domains"`
	EnrollmentMode string                            `json:"enrollment_mode"`
	// Status is draft or active on sso policies, and nil on the others.
	Status         *string                                 `json:"status"`
	Authentication *OrganizationAccessPolicyAuthentication `json:"authentication"`
	CreatedAt      int64                                   `json:"created_at"`
	UpdatedAt      int64                                   `json:"updated_at"`
}

type OrganizationAccessPolicyList struct {
	APIResource
	OrganizationAccessPolicies []*OrganizationAccessPolicy `json:"data"`
	TotalCount                 int64                       `json:"total_count"`
}
