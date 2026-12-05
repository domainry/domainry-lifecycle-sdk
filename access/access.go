// Package access contains host-neutral caller and system-scope values. Hosts
// translate their identity/principal model at the module boundary.
package access

import (
	"fmt"
	"strings"
)

const InstallationTenantID = "default"

type SystemScopeKind string

const (
	SystemScopeGlobal       SystemScopeKind = "global"
	SystemScopeBootstrap    SystemScopeKind = "bootstrap"
	SystemScopeInstallation SystemScopeKind = "installation"
)

type SystemScope struct {
	Kind    SystemScopeKind
	Purpose string
}

func NewSystemScope(kind SystemScopeKind, purpose string) SystemScope {
	return SystemScope{Kind: kind, Purpose: strings.TrimSpace(purpose)}
}

func (s SystemScope) Valid() bool {
	switch s.Kind {
	case SystemScopeGlobal, SystemScopeBootstrap, SystemScopeInstallation:
		return strings.TrimSpace(s.Purpose) != ""
	default:
		return false
	}
}

type Principal struct {
	UserID      string
	TenantID    string
	Known       bool
	SystemScope SystemScope
	Permissions map[string]struct{}
}

func (p Principal) HasPermission(permission string) bool {
	_, ok := p.Permissions[strings.TrimSpace(permission)]
	return ok
}

func NewSystemPrincipal(userID string, scope SystemScope, permissions ...string) Principal {
	grants := make(map[string]struct{}, len(permissions))
	for _, permission := range permissions {
		if permission = strings.TrimSpace(permission); permission != "" {
			grants[permission] = struct{}{}
		}
	}
	return Principal{UserID: strings.TrimSpace(userID), Known: scope.Valid(), SystemScope: scope, Permissions: grants}
}

func ValidateTenantID(value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("tenant id is required")
	}
	return nil
}

func ValidateSystemScope(scope SystemScope) error {
	if !scope.Valid() {
		return fmt.Errorf("valid system scope is required")
	}
	return nil
}

type TenantID struct{ value string }

func NewTenantID(value string) (TenantID, error) {
	if err := ValidateTenantID(value); err != nil {
		return TenantID{}, err
	}
	return TenantID{value: strings.TrimSpace(value)}, nil
}

func (id TenantID) String() string { return id.value }

type SystemCommandScope struct{ scope SystemScope }
type SystemQueryScope struct{ scope SystemScope }

func NewSystemCommandScope(scope SystemScope) (SystemCommandScope, error) {
	if err := ValidateSystemScope(scope); err != nil {
		return SystemCommandScope{}, err
	}
	return SystemCommandScope{scope: scope}, nil
}

func NewSystemQueryScope(scope SystemScope) (SystemQueryScope, error) {
	if err := ValidateSystemScope(scope); err != nil {
		return SystemQueryScope{}, err
	}
	return SystemQueryScope{scope: scope}, nil
}
