package auth

import (
	"context"
	"fmt"
)

// SSOProvider defines the interface for external authentication
type SSOProvider interface {
	// GetLoginURL returns the URL to redirect the user to for authentication
	GetLoginURL(state string) string

	// ExchangeCode exchanges an authorization code for user information
	ExchangeCode(ctx context.Context, code string) (*SSOUser, error)
}

// SSOUser represents the normalized user data from an SSO provider
type SSOUser struct {
	Email    string
	Username string
	Name     string
	Groups   []string
}

// LDAPConfig holds configuration for LDAP/Active Directory integration
type LDAPConfig struct {
	URL          string
	BindDN       string
	BindPassword string
	BaseDN       string
	UserFilter   string
	GroupFilter  string
	AdminGroup   string
}

// LDAPProvider implements authentication against an LDAP server
type LDAPProvider struct {
	config LDAPConfig
}

func NewLDAPProvider(config LDAPConfig) *LDAPProvider {
	return &LDAPProvider{config: config}
}

// Authenticate verifies credentials against LDAP and returns user info
func (p *LDAPProvider) Authenticate(username, password string) (*SSOUser, error) {
	// Note: In a real implementation, this would use a library like gopkg.in/ldap.v3
	// to bind to the server, search for the user, and verify the password.
	// For this clone, we provide the interface and structure.

	if p.config.URL == "" {
		return nil, fmt.Errorf("LDAP not configured")
	}

	// Placeholder for actual LDAP logic
	return nil, fmt.Errorf("LDAP authentication not fully implemented in this clone")
}
