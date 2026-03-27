package application

import (
	"testing"

	"example.com/yourorg/yourservice/internal/shared/auth"
)

func TestCanCreateWidgetRequiresAllowedRole(t *testing.T) {
	if CanCreateWidget(auth.Subject{Authenticated: true, Roles: []string{"example_viewer"}}) {
		t.Fatal("expected create to be forbidden")
	}
	if !CanCreateWidget(auth.Subject{Authenticated: true, Roles: []string{RoleWriter}}) {
		t.Fatal("expected writer role to be allowed")
	}
}
