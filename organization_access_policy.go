package clerk

import "github.com/clerk/clerk-sdk-go/v3/optional"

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
	// MFARequired is whether members the policy applies to must set up MFA. It
	// is null when the policy has no setting of its own. The default policy
	// applies only to members no other live policy applies to. A member must set
	// up MFA when any policy that applies to them requires it, and follows the
	// instance's requirement when none of those policies has a setting. It is
	// absent while organization MFA is off for the instance.
	//
	// Experimental: This feature is not publicly available and requires the
	// instance to be opted into this feature.
	MFARequired optional.Bool `json:"mfa_required,omitzero"`
	CreatedAt   int64         `json:"created_at"`
	UpdatedAt   int64         `json:"updated_at"`
}

type OrganizationAccessPolicyList struct {
	APIResource
	OrganizationAccessPolicies []*OrganizationAccessPolicy `json:"data"`
	TotalCount                 int64                       `json:"total_count"`
}
