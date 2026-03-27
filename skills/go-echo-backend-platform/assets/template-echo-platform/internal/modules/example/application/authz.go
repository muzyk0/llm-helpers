package application

import "example.com/yourorg/yourservice/internal/shared/auth"

const (
	RoleAdmin  = "example_admin"
	RoleWriter = "example_writer"
)

func CanCreateWidget(subject auth.Subject) bool {
	return hasAnyRole(subject, RoleAdmin, RoleWriter)
}

func hasAnyRole(subject auth.Subject, roles ...string) bool {
	if !subject.Authenticated {
		return false
	}

	for _, want := range roles {
		for _, role := range subject.Roles {
			if role == want {
				return true
			}
		}
	}
	return false
}
