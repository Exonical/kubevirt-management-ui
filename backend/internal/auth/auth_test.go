package auth

import (
	"testing"

	"github.com/Exonical/kubevirt-management-ui/backend/internal/config"
	"github.com/Exonical/kubevirt-management-ui/backend/internal/models"
)

func TestIsAdmin(t *testing.T) {
	cfg := &config.Config{
		AdminGroups: []string{"admins", "platform-team"},
	}
	p := NewProvider(cfg)

	tests := []struct {
		name   string
		user   *models.User
		expect bool
	}{
		{
			name:   "user in admin group",
			user:   &models.User{Groups: []string{"admins"}},
			expect: true,
		},
		{
			name:   "user in platform-team",
			user:   &models.User{Groups: []string{"users", "platform-team"}},
			expect: true,
		},
		{
			name:   "user not admin",
			user:   &models.User{Groups: []string{"users", "developers"}},
			expect: false,
		},
		{
			name:   "user with no groups",
			user:   &models.User{Groups: nil},
			expect: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := p.IsAdmin(tt.user); got != tt.expect {
				t.Errorf("IsAdmin() = %v, want %v", got, tt.expect)
			}
		})
	}
}

func TestGetAuthConfigNone(t *testing.T) {
	cfg := &config.Config{AuthType: "none"}
	p := NewProvider(cfg)

	ac, err := p.GetAuthConfig()
	if err != nil {
		t.Fatal(err)
	}
	if ac.Type != "none" {
		t.Errorf("expected type=none, got %s", ac.Type)
	}
}

func TestGetAuthConfigToken(t *testing.T) {
	cfg := &config.Config{AuthType: "token"}
	p := NewProvider(cfg)

	ac, err := p.GetAuthConfig()
	if err != nil {
		t.Fatal(err)
	}
	if ac.Type != "token" {
		t.Errorf("expected type=token, got %s", ac.Type)
	}
}
