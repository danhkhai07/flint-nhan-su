package suite

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"slices"
	"strings"

	"flintsoftware.vn/flint-nhan-su/internal/access"
	"flintsoftware.vn/flint-nhan-su/internal/hr"
	people "flintsoftware.vn/flint-nhan-su/internal/hr/app"
	"flintsoftware.vn/flint-nhan-su/internal/hr/domain"
	"flintsoftware.vn/flint-nhan-su/internal/kernel"
	"flintsoftware.vn/flint-nhan-su/internal/platform/config"
	"flintsoftware.vn/flint-nhan-su/internal/platform/database"
	"flintsoftware.vn/flint-nhan-su/internal/platform/settings"
)

// HR is looking after staff: shifts, attendance, leave, commission and pay.
type HR struct {
	*people.Service
	suite *Suite
}

func (s *Suite) addHR(ctx context.Context, file []byte) error {
	if err := s.migrate(ctx, part{hr.Name, hr.Migrations}); err != nil {
		return err
	}
	s.HR = &HR{hr.New(s.DB, s.Config, s.numbers, accounts{s}, func(ctx context.Context) people.Viewer {
		p := access.Asker(ctx)
		if p == nil {
			return people.Viewer{Name: "Hệ thống", Staff: true, Payroll: true}
		}
		return people.Viewer{ID: p.ID, Name: p.Name, Staff: access.May(p, "staff"), Payroll: access.May(p, "payroll")}
	}), s}
	if err := s.addAccess(ctx, file, &access.Policy{Permissions: ownPermissions, Rules: accountRules, Targets: []access.Target{{Prefix: "users", Table: "users", Column: "name"}},
		Roles:  []config.Role{{ID: access.Owner, Label: "Chủ cửa hàng", MaxDiscount: 100}, {ID: "manager", Label: "Quản lý"}, {ID: "accountant", Label: "Kế toán", Can: []string{"staff", "payroll"}}, {ID: "staff", Label: "Nhân viên", Can: []string{}}},
		Detail: func(_ context.Context, a *access.Action) (string, error) { return s.describe(a), nil }}, nil); err != nil {
		return err
	}
	s.tables = append(slices.Clone(hr.Tables), s.tables...)
	hr.Routes(s.Router, s.HR.Service)
	return nil
}

// accounts tells the HR module who can sign in.
type accounts struct{ *Suite }

func (s accounts) Accounts(ctx context.Context) ([]people.Account, error) {
	return database.All[people.Account](ctx, s.DB, "SELECT id,name,active FROM users ORDER BY active DESC, created_at")
}

// ---------- settings ----------

func readHolidays(raw json.RawMessage) (any, bool) {
	var list []config.Holiday
	if json.Unmarshal(raw, &list) != nil || len(list) > 200 {
		return nil, false
	}
	out := []config.Holiday{}
	for _, h := range list {
		day, label := kernel.DayOr(h.Day), kernel.Clip(h.Label, 60)
		if day == "" || label == "" {
			return nil, false
		}
		if !slices.ContainsFunc(out, func(o config.Holiday) bool { return o.Day == day }) {
			out = append(out, config.Holiday{Day: day, Label: label})
		}
	}
	slices.SortFunc(out, func(a, b config.Holiday) int { return strings.Compare(a.Day, b.Day) })
	return out, true
}

// readRestDays takes days of the week. A week needs at least one day of work.
func readRestDays(raw json.RawMessage) (any, bool) {
	var list []float64
	if json.Unmarshal(raw, &list) != nil || list == nil {
		return nil, false
	}
	slices.Sort(list)
	list = slices.Compact(list)
	return list, len(list) < 7 && !slices.ContainsFunc(list, func(d float64) bool { return d != float64(int(d)) || d < 0 || d > 6 })
}
func readNetworks(raw json.RawMessage) (any, bool) {
	list, ok := settings.Words(0)(raw)
	if !ok {
		return nil, false
	}
	return list, !slices.ContainsFunc(list.([]string), func(a string) bool { _, err := netip.ParseAddr(a); return err != nil })
}

// menuPlace is for a program without the sales pages, which have the same setting of their own.
var menuPlace = []settings.Definition{{Key: "layout", Name: "Vị trí menu", Check: settings.OneOf("side", "top")}}

var hrSettings = func() []settings.Definition {
	percent, money := settings.Number(0, 100), settings.Number(0, 1e10)
	more := settings.Number(100, 1000) // of the ordinary hour
	return []settings.Definition{{Key: "hr", Name: "Quy định công và lương", Check: settings.Shape(map[string]settings.Check{
		"positions": settings.Words(0), "teams": settings.Words(0), "standardDays": settings.Number(0, 31), "restDays": readRestDays, "holidays": readHolidays,
		"dayHours": settings.Number(1, 24), "grace": settings.Number(0, 240), "overtimeFrom": settings.Number(0, 480), "selfPunch": settings.Flag, "networks": readNetworks, "showEarned": settings.Flag,
		"payDay": settings.Number(1, 28), "overtimePct": more, "restPct": more, "holidayPct": more, "socialPct": percent, "healthPct": percent, "jobPct": percent, "employerPct": percent,
		"insuranceCap": money, "jobCap": money, "selfRelief": money, "dependentRelief": money, "flatPct": percent, "flatFrom": money})}}
}()

// ---------- who may do what ----------

var hrPermissions = []config.Option{{ID: "staff", Label: "Nhân viên, lịch ca, chấm công, nghỉ phép"}, {ID: "payroll", Label: "Xem và tính lương, hoa hồng"}}

var ownPermissions = []config.Option{{ID: "settings", Label: "Cấu hình, nhật ký, sao lưu"}, {ID: "users", Label: "Quản lý tài khoản"}}

var hrRules = []access.Rule{
	{Route: "GET /api/hr/me /api/hr/me/payslips/{month}", Can: access.Anyone},
	{Route: "POST /api/hr/me/punch", Can: access.Anyone, Event: "staff.punched"},
	{Route: "POST /api/hr/me/leaves", Can: access.Anyone, Label: "Xin nghỉ", Event: "leave.asked"},
	{Route: "DELETE /api/hr/me/leaves/{id}", Can: access.Anyone, Label: "Rút đơn nghỉ", Event: "leave.changed"},

	{Route: "GET /api/hr/overview /api/hr/roster /api/hr/attendance /api/hr/timesheet /api/hr/timesheet.csv /api/hr/leaves", Can: "staff"},
	{Route: "GET /api/hr/employees /api/hr/employees/{id}", Can: "staff|payroll"},
	{Route: "GET /api/hr/payroll /api/hr/payroll.csv /api/hr/commission", Can: "payroll"},

	{Route: "POST /api/hr/employees", Can: "staff", Label: "Thêm nhân viên", Event: "staff.changed"},
	{Route: "PUT /api/hr/employees/{id}", Can: "staff", Label: "Sửa hồ sơ nhân viên", Event: "staff.changed"},
	{Route: "DELETE /api/hr/employees/{id}", Can: "staff", Label: "Xóa nhân viên", Event: "staff.changed"},
	{Route: "POST /api/hr/employees/{id}/pay", Can: "payroll", Label: "Sửa mức lương", Event: "staff.changed"},
	{Route: "DELETE /api/hr/employees/{id}/pay/{month}", Can: "payroll", Label: "Xóa mức lương", Event: "staff.changed"},
	{Route: "POST /api/hr/shifts", Can: "staff", Label: "Thêm ca làm", Event: "roster.changed"},
	{Route: "PUT /api/hr/shifts/{id}", Can: "staff", Label: "Sửa ca làm", Event: "roster.changed"},
	{Route: "PUT /api/hr/roster", Can: "staff", Event: "roster.changed"},
	{Route: "POST /api/hr/roster/copy", Can: "staff", Label: "Chép lịch ca", Event: "roster.changed"},
	{Route: "POST /api/hr/attendance", Can: "staff", Label: "Chấm công tay", Event: "attendance.changed"},
	{Route: "PUT /api/hr/attendance/{id}", Can: "staff", Label: "Sửa chấm công", Event: "attendance.changed"},
	{Route: "DELETE /api/hr/attendance/{id}", Can: "staff", Label: "Xóa chấm công", Event: "attendance.changed"},
	{Route: "POST /api/hr/fill", Can: "staff", Label: "Chấm đủ công theo lịch", Event: "attendance.changed"},
	{Route: "POST /api/hr/leaves", Can: "staff", Label: "Ghi nghỉ phép", Event: "leave.changed"},
	{Route: "POST /api/hr/leaves/{id}/answer", Event: "leave.answered", Choose: func(a *access.Action) (can, label string) {
		var in people.LeaveAnswer
		if a.Decode(&in); in.Granted {
			return "staff", "Duyệt nghỉ phép"
		}
		return "staff", "Từ chối nghỉ phép"
	}},
	{Route: "DELETE /api/hr/leaves/{id}", Can: "staff", Label: "Xóa đơn nghỉ", Event: "leave.changed"},
	{Route: "PUT /api/hr/commission", Can: "payroll", Label: "Nhập doanh số", Event: "payroll.changed"},
	{Route: "POST /api/hr/plans", Can: "payroll", Label: "Thêm cách tính hoa hồng", Event: "payroll.changed"},
	{Route: "PUT /api/hr/plans/{id}", Can: "payroll", Label: "Sửa cách tính hoa hồng", Event: "payroll.changed"},
	{Route: "POST /api/hr/extras", Event: "payroll.changed", Choose: func(a *access.Action) (can, label string) {
		var in people.ExtraInput
		a.Decode(&in)
		return "payroll", cmp.Or(map[domain.ExtraKind]string{domain.Cut: "Ghi khấu trừ", domain.Advance: "Ghi tạm ứng"}[in.Kind], "Ghi thưởng")
	}},
	{Route: "DELETE /api/hr/extras/{id}", Can: "payroll", Label: "Xóa khoản thưởng, trừ", Event: "payroll.changed"},
	{Route: "POST /api/hr/payroll/{month}/close", Can: "payroll", Label: "Chốt lương", Event: "payroll.closed"},
	{Route: "POST /api/hr/payroll/{month}/reopen", Can: "payroll", Label: "Mở lại bảng lương", Event: "payroll.reopened"},
	{Route: "POST /api/hr/payroll/{month}/pay", Event: "payroll.paid", Choose: func(a *access.Action) (can, label string) {
		var in people.PaidInput
		if a.Decode(&in); in.Undo {
			return "payroll", "Bỏ đánh dấu đã trả lương"
		}
		return "payroll", "Đánh dấu đã trả lương"
	}},
}

// ofEmployee names who a row is about.
const ofEmployee = "(SELECT name FROM hr_employees e WHERE e.id=employee_id)"

// policy puts the HR module on top of what a product says. A manager runs the staff but only sees pay when the owner
// allows it.
func (h *HR) policy(under *access.Policy) *access.Policy {
	p := *under
	p.Permissions = slices.Concat(hrPermissions, under.Permissions)
	p.Roles = slices.Clone(under.Roles)
	p.Roles[0].Can = allBut(p.Permissions)
	if i := slices.IndexFunc(p.Roles, func(r config.Role) bool { return r.ID == "manager" }); i >= 0 {
		p.Roles[i].Can = append([]string{"staff"}, p.Roles[i].Can...)
	}
	p.Rules = slices.Concat(hrRules, under.Rules)
	p.Targets = append([]access.Target{{Prefix: "hr/employees", Table: "hr_employees", Column: "name"}, {Prefix: "hr/shifts", Table: "hr_shifts", Column: "name"}, {Prefix: "hr/plans", Table: "hr_plans", Column: "name"},
		{Prefix: "hr/attendance", Table: "hr_records", Column: ofEmployee}, {Prefix: "hr/leaves", Table: "hr_leaves", Column: ofEmployee}, {Prefix: "hr/me/leaves", Table: "hr_leaves", Column: ofEmployee}, {Prefix: "hr/extras", Table: "hr_extras", Column: ofEmployee}}, under.Targets...)
	p.Detail = func(ctx context.Context, a *access.Action) (string, error) {
		if about(a, "hr") {
			return h.detail(a), nil
		}
		return under.Detail(ctx, a)
	}
	return &p
}

// detail tells the log what was done, but never an amount: the log is read by people who may not see pay.
func (h *HR) detail(a *access.Action) string {
	month := func(m string) string {
		if len(m) != 7 {
			return ""
		}
		return "tháng " + m[5:] + "/" + m[:4]
	}
	day := func(d string) string {
		if d = kernel.DayOr(d); d == "" {
			return ""
		}
		return "ngày " + d[8:] + "/" + d[5:7] + "/" + d[:4]
	}
	var in struct {
		Month     string   `json:"month"`
		FromMonth string   `json:"from_month"`
		Day       string   `json:"day"`
		FromDay   string   `json:"from_day"`
		Label     string   `json:"label"`
		People    []string `json:"employee_ids"`
	}
	a.Decode(&in)
	parts := strings.Split(a.Path, "/")
	switch {
	case about(a, "hr/payroll"):
		if out := month(parts[4]); len(in.People) > 0 {
			return fmt.Sprintf("%s, %d người", out, len(in.People))
		}
		return month(parts[4])
	case about(a, "hr/extras") && len(in.People) > 0:
		return fmt.Sprintf("%d người, %s", len(in.People), month(in.Month))
	case strings.HasSuffix(a.Path, "/pay"):
		return "từ " + month(in.FromMonth)
	case about(a, "hr/commission"):
		return month(in.Month)
	case about(a, "hr/leaves", "hr/me/leaves"):
		return day(in.FromDay)
	case about(a, "hr/fill", "hr/attendance"):
		return day(in.Day)
	}
	return ""
}
