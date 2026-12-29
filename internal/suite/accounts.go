package suite

import (
	"context"
	"slices"
	"strings"

	"flintsoftware.vn/flint-nhan-su/internal/access"
	"flintsoftware.vn/flint-nhan-su/internal/platform/config"
	"flintsoftware.vn/flint-nhan-su/internal/platform/settings"
)

// What every product with accounts has: people, roles, a log, and settings that are changed on screen.

// addAccess gives a product accounts, a log and settings that are changed on screen.
func (s *Suite) addAccess(ctx context.Context, file []byte, policy *access.Policy, more []settings.Definition) (err error) {
	if err := s.migrate(ctx, part{"settings", settings.Migrations}, part{access.Name, access.Migrations}); err != nil {
		return err
	}
	if s.HR != nil {
		policy, more = s.HR.policy(policy), slices.Concat(hrSettings, more, menuPlace)
	}
	if s.settings, err = settings.New(s.DB, s.Config, file); err != nil {
		return err
	}
	s.Access = &access.Service{DB: s.DB, Live: s.Config, Settings: s.settings, Policy: policy, Demo: s.seed != nil}
	s.settings.Definitions = slices.Concat(more, settings.Common) // the first with a name counts
	s.settings.Derive = []func(context.Context, *config.Config) error{s.Access.DeriveRoles}
	s.settings.Guards = []func(context.Context, *config.Config, []string) error{func(_ context.Context, next *config.Config, _ []string) error { return settings.CheckTax(next) }}
	if _, err := s.settings.Refresh(ctx); err != nil {
		return err
	}
	s.Guard = &access.Guard{Service: s.Access, Router: s.Router}
	access.Routes(s.Router, s.Access)
	s.tables = append(s.tables, "settings", "requests", "users")
	return nil
}

func allBut(permissions []config.Option, left ...string) []string {
	out := []string{}
	for _, p := range permissions {
		if !slices.Contains(left, p.ID) {
			out = append(out, p.ID)
		}
	}
	return out
}

// accountRules are about the program itself.
var accountRules = []access.Rule{
	{Route: "GET /api/users", Can: "users"},
	{Route: "POST /api/users", Can: "users", Label: "Thêm tài khoản", Event: "user.changed"},
	{Route: "PUT /api/users/{id}", Can: "users", Label: "Sửa tài khoản", Event: "user.changed"},
	{Route: "PUT /api/roles", Can: "users", Label: "Sửa quyền", Event: "user.changed"},
	{Route: "PUT /api/settings", Can: "settings", Label: "Sửa cấu hình", Event: "settings.changed"},
	{Route: "GET /api/audit", Can: "settings"},
	{Route: "POST /api/demo/reset", Can: "settings", Label: "Nạp lại dữ liệu mẫu", Event: "demo.reset"},
}

func about(a *access.Action, things ...string) bool {
	return slices.ContainsFunc(things, func(t string) bool { return a.Path == "/api/"+t || strings.HasPrefix(a.Path, "/api/"+t+"/") })
}

// describe is the part of the log that is the same in every product.
func (s *Suite) describe(a *access.Action) string {
	switch {
	case about(a, "settings"):
		return s.settings.Names(access.SettingKeys(a))
	}
	return ""
}
