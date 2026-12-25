package app

import (
	"cmp"
	"context"
	"math"
	"net/netip"
	"slices"
	"strings"
	"time"

	"flintsoftware.vn/flint-nhan-su/internal/hr/domain"
	"flintsoftware.vn/flint-nhan-su/internal/kernel"
	"flintsoftware.vn/flint-nhan-su/internal/platform/config"
)

type Service struct {
	Store
	People  People
	Results Results // nil without sales or repairs
	Config  *config.Live
	Asker   func(context.Context) Viewer
	Now     func() time.Time // for the tests; nil is the real time
}

func (s *Service) clock() kernel.Clock { return s.Config.Get().Clock() }
func (s *Service) now() string {
	if s.Now != nil {
		return kernel.Stamp(s.Now())
	}
	return kernel.Now()
}
func (s *Service) today() string { return s.clock().Day(s.now()) }

func (s *Service) rules() domain.Rules {
	hr := s.Config.Get().HR
	return domain.Rules{DayHours: hr.DayHours, Grace: int(hr.Grace), OvertimeFrom: int(hr.OvertimeFrom)}
}
func (s *Service) law() domain.Law {
	hr := s.Config.Get().HR
	return domain.Law{SocialPct: hr.SocialPct, HealthPct: hr.HealthPct, JobPct: hr.JobPct, EmployerPct: hr.EmployerPct, InsuranceCap: int64(hr.InsuranceCap), JobCap: int64(hr.JobCap),
		SelfRelief: int64(hr.SelfRelief), DependentRelief: int64(hr.DependentRelief), FlatPct: hr.FlatPct, FlatFrom: int64(hr.FlatFrom),
		OvertimePct: hr.OvertimePct, RestPct: hr.RestPct, HolidayPct: hr.HolidayPct, DayHours: hr.DayHours}
}
func (s *Service) calendar() domain.Calendar {
	hr := s.Config.Get().HR
	c := domain.Calendar{Holidays: map[string]string{}}
	for _, d := range hr.RestDays {
		c.RestDays = append(c.RestDays, int(d))
	}
	for _, h := range hr.Holidays {
		c.Holidays[h.Day] = h.Label
	}
	return c
}

// readMonth reads a month such as 2026-12. Empty is this month.
func (s *Service) readMonth(typed string) (string, error) {
	if typed == "" {
		return s.today()[:7], nil
	}
	if _, err := time.Parse("2006-01", typed); err != nil {
		return "", kernel.Invalid("Tháng không hợp lệ.")
	}
	return typed, nil
}
func readDay(typed, label string) (string, error) {
	if day := kernel.DayOr(typed); day != "" {
		return day, nil
	}
	return "", kernel.Invalid("Chọn %s.", label)
}

func (s *Service) closing(ctx context.Context, month string) (*Closing, error) {
	list, err := s.Closings(ctx)
	for i := range list {
		if list[i].Month == month {
			return &list[i], err
		}
	}
	return nil, err
}

// stillOpen refuses to change what a closed month was worked out from.
func (s *Service) stillOpen(ctx context.Context, months ...string) error {
	list, err := s.Closings(ctx)
	for _, c := range list {
		if slices.Contains(months, c.Month) {
			return kernel.Invalid("Lương tháng %s/%s đã chốt. Mở lại bảng lương trước khi sửa.", c.Month[5:], c.Month[:4])
		}
	}
	return err
}

func (s *Service) employee(ctx context.Context, id string) (*domain.Employee, error) {
	list, err := s.Employees(ctx)
	for i := range list {
		if list[i].ID == id {
			return &list[i], nil
		}
	}
	if err == nil {
		err = kernel.NotFound("nhân viên")
	}
	return nil, err
}

func (s *Service) shiftMap(ctx context.Context) (map[string]domain.Shift, []domain.Shift, error) {
	list, err := s.Shifts(ctx)
	out := make(map[string]domain.Shift, len(list))
	for _, x := range list {
		out[x.ID] = x
	}
	return out, list, err
}

// ---------- employees ----------

func number(f *kernel.Fields, n kernel.Num, label string, most float64) float64 {
	v, ok := n.Within(0, most)
	if !ok && f.Err == nil {
		f.Err = kernel.Invalid("%s từ 0 đến %s.", label, kernel.FormatVN(most))
	}
	return v
}

func (s *Service) SaveEmployee(ctx context.Context, id string, in EmployeeInput) (string, error) {
	err := s.Tx(ctx, func(ctx context.Context) error {
		me, isNew := s.Asker(ctx), id == ""
		e := &domain.Employee{ID: kernel.NewID(), CreatedAt: s.now(), Tax: domain.NoTax}
		if !isNew {
			var err error
			if e, err = s.employee(ctx, id); err != nil {
				return err
			}
		}
		f := &kernel.Fields{}
		e.Name, e.Phone = f.Required(in.Name, "tên nhân viên", 80), f.Text(in.Phone, "Số điện thoại", 30)
		e.Position, e.Team = f.Text(in.Position, "Vị trí", 60), f.Text(in.Team, "Bộ phận", 60)
		e.Note = f.Text(in.Note, "Ghi chú", 500)
		e.LeaveDays = number(f, in.LeaveDays, "Số ngày phép", 60)
		code := f.Text(in.Code, "Mã nhân viên", 30)
		if f.Err != nil {
			return f.Err
		}
		if e.StartDay = kernel.DayOr(in.StartDay); e.StartDay == "" {
			return kernel.Invalid("Chọn ngày vào làm.")
		}
		e.EndDay, e.ContractEnd = kernel.DayOr(in.EndDay), kernel.DayOr(in.ContractEnd)
		if e.EndDay != "" && e.EndDay < e.StartDay {
			return kernel.Invalid("Ngày nghỉ việc phải sau ngày vào làm.")
		}
		if code == "" {
			code = e.Code
		}
		if code == "" {
			var err error
			if code, err = s.NextCode(ctx); err != nil {
				return err
			}
		}
		e.Code = code
		if me.Payroll { // what others cannot see they cannot change either
			if err := s.readPay(ctx, e, in); err != nil {
				return err
			}
		}
		all, err := s.Employees(ctx)
		if err != nil {
			return err
		}
		for _, x := range all {
			switch {
			case x.ID == e.ID:
			case strings.EqualFold(x.Code, e.Code):
				return kernel.Invalid("Mã %s đã dùng cho %s.", e.Code, x.Name)
			case e.UserID != "" && x.UserID == e.UserID:
				return kernel.Invalid("Tài khoản này đang gắn với %s.", x.Name)
			case e.SalesName != "" && x.SalesName == e.SalesName && overlap(x, *e):
				return kernel.Invalid("Tên \"%s\" trên đơn đang tính hoa hồng cho %s.", e.SalesName, x.Name)
			}
		}
		if err := s.Store.SaveEmployee(ctx, *e, isNew); err != nil {
			return err
		}
		id = e.ID
		if isNew && in.Terms != nil && me.Payroll {
			if in.Terms.FromMonth == "" {
				in.Terms.FromMonth = e.StartDay[:7]
			}
			return s.SetTerms(ctx, id, *in.Terms)
		}
		return nil
	})
	return id, err
}

// overlap: two people may only share a name on orders when one had left before the other came.
func overlap(a, b domain.Employee) bool {
	return (a.EndDay == "" || a.EndDay >= b.StartDay) && (b.EndDay == "" || b.EndDay >= a.StartDay)
}

// readPay reads what only people who run the pay may set. The account is part of it, because whoever signs in with it
// sees the payslips, and so is the name on orders, which commission is paid by.
func (s *Service) readPay(ctx context.Context, e *domain.Employee, in EmployeeInput) error {
	f := &kernel.Fields{}
	e.UserID, e.SalesName = in.UserID, f.Text(in.SalesName, "Tên trên đơn", 60)
	e.BankName, e.BankAccount = f.Text(in.BankName, "Ngân hàng", 80), f.Text(in.BankAccount, "Số tài khoản", 40)
	e.Dependents, e.Insured, e.InsuranceSalary = int(number(f, in.Dependents, "Số người phụ thuộc", 20)), in.Insured, f.Money(in.InsuranceSalary, "Lương đóng bảo hiểm")
	e.Tax, e.PlanID = cmp.Or(in.Tax, domain.NoTax), in.PlanID
	if f.Err != nil {
		return f.Err
	}
	if !slices.Contains(domain.TaxModes, e.Tax) {
		return kernel.Invalid("Chọn cách tính thuế.")
	}
	if e.Insured && e.InsuranceSalary == 0 {
		return kernel.Invalid("Nhập mức lương đóng bảo hiểm.")
	}
	if e.PlanID != "" {
		plans, err := s.Plans(ctx)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(plans, func(p domain.Plan) bool { return p.ID == e.PlanID }) {
			return kernel.NotFound("cách tính hoa hồng")
		}
	}
	return nil
}

// RemoveEmployee is for somebody added by mistake. Who has worked here gets a last day instead.
func (s *Service) RemoveEmployee(ctx context.Context, id string) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		if _, err := s.employee(ctx, id); err != nil {
			return err
		}
		used, err := s.Used(ctx, id)
		if err != nil {
			return err
		}
		if used {
			return kernel.Invalid("Nhân viên đã có chấm công, nghỉ phép hoặc lương. Ghi ngày nghỉ việc thay cho xóa.")
		}
		return s.DropEmployee(ctx, id)
	})
}

// SetTerms agrees on pay from a month on.
func (s *Service) SetTerms(ctx context.Context, id string, in TermsInput) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		if _, err := s.employee(ctx, id); err != nil {
			return err
		}
		month, err := s.readMonth(in.FromMonth)
		if err != nil {
			return err
		}
		f := &kernel.Fields{}
		t := domain.Terms{EmployeeID: id, FromMonth: month, Kind: in.Kind, Base: f.Money(in.Base, "Mức lương"), Allowances: []domain.Allowance{}}
		for _, a := range in.Allowances {
			x := domain.Allowance{Label: f.Required(a.Label, "tên phụ cấp", 60), Amount: f.Money(a.Amount, "Phụ cấp"), PerDay: a.PerDay, Exempt: a.Exempt}
			t.Allowances = append(t.Allowances, x)
		}
		switch {
		case f.Err != nil:
			return f.Err
		case !slices.Contains(domain.PayKinds, t.Kind):
			return kernel.Invalid("Chọn cách tính lương.")
		case len(t.Allowances) > 20:
			return kernel.Invalid("Tối đa 20 khoản phụ cấp.")
		}
		if err := s.termsOpen(ctx, month); err != nil {
			return err
		}
		return s.SaveTerms(ctx, t)
	})
}

// termsOpen: terms reach into every month after them, so the last closed month is the limit.
func (s *Service) termsOpen(ctx context.Context, month string) error {
	list, err := s.Closings(ctx)
	if err == nil && len(list) > 0 && list[0].Month >= month {
		last := list[0].Month
		err = kernel.Invalid("Lương tháng %s/%s đã chốt. Mức mới áp dụng từ tháng sau đó.", last[5:], last[:4])
	}
	return err
}
func (s *Service) RemoveTerms(ctx context.Context, id, month string) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		if err := s.termsOpen(ctx, month); err != nil {
			return err
		}
		return s.DropTerms(ctx, id, month)
	})
}

// ---------- shifts and the roster ----------

func (s *Service) SaveShift(ctx context.Context, id string, in StaffShiftInput) (string, error) {
	err := s.Tx(ctx, func(ctx context.Context) error {
		known, all, err := s.shiftMap(ctx)
		if err != nil {
			return err
		}
		x, isNew := domain.Shift{ID: kernel.NewID(), Active: true}, id == ""
		if !isNew {
			old, ok := known[id]
			if !ok {
				return kernel.NotFound("ca làm")
			}
			x = old
		}
		f := &kernel.Fields{}
		before := x
		x.Name, x.Start, x.End = f.Required(in.Name, "tên ca", 40), in.Start, in.End
		x.Rest, x.Credit = int(number(f, in.Rest, "Phút nghỉ giữa ca", 600)), in.Credit.Or(1).Float()
		if in.Active != nil {
			x.Active = *in.Active
		}
		if f.Err != nil {
			return f.Err
		}
		if err := x.Check(); err != nil {
			return err
		}
		if slices.ContainsFunc(all, func(o domain.Shift) bool {
			return o.ID != x.ID && o.Active && x.Active && kernel.Fold(o.Name) == kernel.Fold(x.Name)
		}) {
			return kernel.Invalid("Đã có ca tên %s.", x.Name)
		}
		id = x.ID
		// Days that were worked keep the times they were worked with: a shift in use is put aside and a new one takes its place.
		if !isNew && (before.Start != x.Start || before.End != x.End || before.Rest != x.Rest || before.Credit != x.Credit) {
			past, err := s.Records(ctx, "", s.today())
			if err != nil {
				return err
			}
			if slices.ContainsFunc(past, func(r domain.TimeRecord) bool { return r.ShiftID == x.ID }) {
				before.Active = false
				if err := s.Store.SaveShift(ctx, before, false); err != nil {
					return err
				}
				x.ID = kernel.NewID()
				id = x.ID
				if err := s.Store.SaveShift(ctx, x, true); err != nil {
					return err
				}
				return s.moveAhead(ctx, before.ID, x.ID)
			}
		}
		return s.Store.SaveShift(ctx, x, isNew)
	})
	return id, err
}

// moveAhead puts a new shift in the place of an old one on the roster, from tomorrow on.
func (s *Service) moveAhead(ctx context.Context, from, to string) error {
	slots, err := s.Roster(ctx, kernel.AddDays(s.today(), 1), "9999-12-31")
	if err != nil {
		return err
	}
	days := map[[2]string][]string{}
	for _, x := range slots {
		k := [2]string{x.EmployeeID, x.Day}
		days[k] = append(days[k], x.ShiftID)
	}
	for k, list := range days {
		if i := slices.Index(list, from); i >= 0 {
			list[i] = to
			if err := s.SetRoster(ctx, k[0], k[1], list); err != nil {
				return err
			}
		}
	}
	return nil
}

// Arrange writes the roster: for each person and day the shifts they work.
func (s *Service) Arrange(ctx context.Context, in RosterInput) (n int, err error) {
	if len(in.Changes) > 2000 {
		return 0, kernel.Invalid("Quá nhiều thay đổi trong một lần.")
	}
	err = s.Tx(ctx, func(ctx context.Context) error {
		shifts, _, err := s.shiftMap(ctx)
		if err != nil {
			return err
		}
		people, err := s.Employees(ctx)
		if err != nil {
			return err
		}
		byID := map[string]domain.Employee{}
		for _, e := range people {
			byID[e.ID] = e
		}
		months := map[string]bool{}
		for _, c := range in.Changes {
			day, err := readDay(c.Day, "ngày")
			if err != nil {
				return err
			}
			e, ok := byID[c.EmployeeID]
			if !ok {
				return kernel.NotFound("nhân viên")
			}
			if len(c.Shifts) > 0 && !e.On(day) {
				return kernel.Invalid("%s không làm việc ngày %s.", e.Name, dayVN(day))
			}
			if !months[day[:7]] {
				if err := s.stillOpen(ctx, day[:7]); err != nil {
					return err
				}
				months[day[:7]] = true
			}
			list, picked := []string{}, []domain.Shift{}
			for _, id := range c.Shifts {
				x, ok := shifts[id]
				if !ok {
					return kernel.NotFound("ca làm")
				}
				if !slices.Contains(list, id) {
					list, picked = append(list, id), append(picked, x)
				}
			}
			if a, b := domain.Clash(picked); a != nil {
				return kernel.Invalid("%s: %s và %s trùng giờ nhau.", e.Name, a.Name, b.Name)
			}
			if err := s.SetRoster(ctx, e.ID, day, list); err != nil {
				return err
			}
			n++
		}
		return nil
	})
	return n, err
}

func dayVN(day string) string { return day[8:] + "/" + day[5:7] }

// CopyWeek takes the roster of one week over to another. Days that already have shifts stay as they are.
func (s *Service) CopyWeek(ctx context.Context, in CopyRosterInput) (n int, err error) {
	from, err := readDay(in.From, "tuần để chép")
	if err != nil {
		return 0, err
	}
	to, err := readDay(in.To, "tuần nhận lịch")
	if err != nil {
		return 0, err
	}
	err = s.Tx(ctx, func(ctx context.Context) error {
		old, err := s.Roster(ctx, from, kernel.AddDays(from, 6))
		if err != nil {
			return err
		}
		if len(old) == 0 {
			return kernel.Invalid("Tuần trước chưa có lịch để chép.")
		}
		have, err := s.Roster(ctx, to, kernel.AddDays(to, 6))
		if err != nil {
			return err
		}
		taken := map[[2]string]bool{}
		for _, x := range have {
			taken[[2]string{x.EmployeeID, x.Day}] = true
		}
		people, err := s.Employees(ctx)
		if err != nil {
			return err
		}
		shifts, _, err := s.shiftMap(ctx)
		if err != nil {
			return err
		}
		days, holidays := map[[2]string][]string{}, s.calendar().Holidays
		for _, x := range old {
			day := kernel.AddDays(to, kernel.DaysBetween(from, x.Day))
			k := [2]string{x.EmployeeID, day}
			i := slices.IndexFunc(people, func(e domain.Employee) bool { return e.ID == x.EmployeeID })
			if !taken[k] && holidays[day] == "" && shifts[x.ShiftID].Active && i >= 0 && people[i].On(day) {
				days[k] = append(days[k], x.ShiftID)
			}
		}
		in := RosterInput{}
		for k, list := range days {
			in.Changes = append(in.Changes, RosterChange{k[0], k[1], list})
		}
		n, err = s.Arrange(ctx, in)
		return err
	})
	return n, err
}

// ---------- time ----------

// SaveRecord writes down the time of one person by hand.
func (s *Service) SaveRecord(ctx context.Context, id string, in RecordInput) (string, error) {
	err := s.Tx(ctx, func(ctx context.Context) error {
		r, isNew := &domain.TimeRecord{ID: kernel.NewID()}, id == ""
		if !isNew {
			var err error
			if r, err = s.Record(ctx, id); err != nil {
				return err
			}
			if r == nil {
				return kernel.NotFound("lần chấm công")
			}
			in.EmployeeID, in.Day = r.EmployeeID, r.Day
		}
		day, err := readDay(in.Day, "ngày")
		if err != nil {
			return err
		}
		if day > s.today() {
			return kernel.Invalid("Chưa đến ngày %s.", dayVN(day))
		}
		if err := s.stillOpen(ctx, day[:7]); err != nil {
			return err
		}
		e, err := s.employee(ctx, in.EmployeeID)
		if err != nil {
			return err
		}
		if !e.On(day) {
			return kernel.Invalid("%s không làm việc ngày %s.", e.Name, dayVN(day))
		}
		shifts, _, err := s.shiftMap(ctx)
		if err != nil {
			return err
		}
		if _, ok := shifts[in.ShiftID]; in.ShiftID != "" && !ok {
			return kernel.NotFound("ca làm")
		}
		from, to := domain.Minutes(in.In), domain.Minutes(in.Out)
		if from < 0 || in.Out != "" && to < 0 {
			return kernel.Invalid("Nhập giờ vào.")
		}
		f := &kernel.Fields{}
		r.EmployeeID, r.Day, r.ShiftID, r.Source = e.ID, day, in.ShiftID, domain.Manager
		r.Overtime, r.Note = int(math.Round(number(f, in.Overtime, "Số phút tăng ca", 960))), f.Text(in.Note, "Ghi chú", 200)
		r.InAt, r.OutAt, r.Credit = s.clock().At(day, in.In+":00"), "", nil
		if in.Out != "" {
			end := day
			if to <= from {
				end = kernel.AddDays(day, 1)
			}
			r.OutAt = s.clock().At(end, in.Out+":00")
		}
		if in.Credit.Filled() {
			v := number(f, in.Credit, "Số công", 3)
			r.Credit = &v
		}
		if f.Err != nil {
			return f.Err
		}
		others, err := s.Records(ctx, day, day)
		if err != nil {
			return err
		}
		for _, o := range others {
			if o.ID == r.ID || o.EmployeeID != e.ID {
				continue
			}
			if o.ShiftID == r.ShiftID && r.ShiftID != "" {
				return kernel.Invalid("%s đã được chấm ca này.", e.Name)
			}
			if o.InAt < cmp.Or(r.OutAt, "9") && r.InAt < cmp.Or(o.OutAt, "9") {
				return kernel.Invalid("Giờ này trùng với lần chấm công khác trong ngày.")
			}
		}
		id = r.ID
		return s.Store.SaveRecord(ctx, *r, isNew)
	})
	return id, err
}

func (s *Service) RemoveRecord(ctx context.Context, id string) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		r, err := s.Record(ctx, id)
		if err != nil {
			return err
		}
		if r == nil {
			return kernel.NotFound("lần chấm công")
		}
		if err := s.stillOpen(ctx, r.Day[:7]); err != nil {
			return err
		}
		return s.DropRecord(ctx, id)
	})
}

// Fill writes down everybody on the roster of a day who has no record yet as having worked their shift. Shifts that
// are not over and people on leave are left alone.
func (s *Service) Fill(ctx context.Context, day string) (n int, err error) {
	if day, err = readDay(day, "ngày"); err != nil {
		return 0, err
	}
	if day > s.today() {
		return 0, kernel.Invalid("Chưa đến ngày %s.", dayVN(day))
	}
	err = s.Tx(ctx, func(ctx context.Context) error {
		if err := s.stillOpen(ctx, day[:7]); err != nil {
			return err
		}
		b, err := s.Board(ctx, day)
		if err != nil {
			return err
		}
		shifts, _, err := s.shiftMap(ctx)
		if err != nil {
			return err
		}
		for _, row := range b.Rows {
			if row.Day.LeaveOf > 0 {
				continue
			}
			for _, id := range row.Day.Shifts {
				x := shifts[id]
				_, to := x.Span()
				end := day
				if to > 1440 {
					end = kernel.AddDays(day, 1)
				}
				r := domain.TimeRecord{ID: kernel.NewID(), EmployeeID: row.ID, Day: day, ShiftID: id, InAt: s.clock().At(day, x.Start+":00"), OutAt: s.clock().At(end, x.End+":00"), Source: domain.Manager}
				if r.OutAt > s.now() || slices.ContainsFunc(row.Day.Records, func(o domain.TimeRecord) bool { return o.ShiftID == id || o.ShiftID == "" }) {
					continue
				}
				if err := s.Store.SaveRecord(ctx, r, true); err != nil {
					return err
				}
				n++
			}
		}
		return nil
	})
	return n, err
}

// ---------- leave ----------

func (s *Service) SaveLeave(ctx context.Context, in LeaveInput, own bool) (string, error) {
	id := kernel.NewID()
	err := s.Tx(ctx, func(ctx context.Context) error {
		me := s.Asker(ctx)
		var e *domain.Employee
		var err error
		if own {
			if e, err = s.mine(ctx); err == nil && e == nil {
				err = kernel.Invalid("Tài khoản của bạn chưa gắn với hồ sơ nhân viên.")
			}
		} else {
			e, err = s.employee(ctx, in.EmployeeID)
		}
		if err != nil {
			return err
		}
		l := domain.Leave{ID: id, EmployeeID: e.ID, Kind: in.Kind, Part: cmp.Or(in.Part, domain.WholeDay), State: domain.Asked, CreatedAt: s.now()}
		if l.FromDay, err = readDay(in.FromDay, "ngày bắt đầu nghỉ"); err != nil {
			return err
		}
		l.ToDay = cmp.Or(kernel.DayOr(in.ToDay), l.FromDay)
		if l.Reason, err = kernel.Text(in.Reason, "Lý do", 300); err != nil {
			return err
		}
		if l.Part != domain.WholeDay {
			l.ToDay = l.FromDay
		}
		switch {
		case !slices.Contains(domain.LeaveKinds, l.Kind) || !slices.Contains(domain.LeaveParts, l.Part):
			return kernel.Invalid("Chọn loại nghỉ.")
		case l.ToDay < l.FromDay || kernel.DaysBetween(l.FromDay, l.ToDay) > 200:
			return kernel.Invalid("Ngày kết thúc phải sau ngày bắt đầu.")
		case !e.On(l.FromDay) || !e.On(l.ToDay):
			return kernel.Invalid("%s không làm việc trong những ngày này.", e.Name)
		case s.calendar().Counted(l, l.FromDay, l.ToDay) == 0:
			return kernel.Invalid("Những ngày này vốn là ngày nghỉ.")
		}
		if err := s.leaveFits(ctx, *e, l); err != nil {
			return err
		}
		if !own { // whoever runs the staff agrees by writing it down
			l.State, l.AnsweredBy = domain.Granted, me.Name
		}
		return s.Store.SaveLeave(ctx, l, true)
	})
	return id, err
}

func monthsOf(l domain.Leave) (out []string) {
	for m := l.FromDay[:7]; m <= l.ToDay[:7]; m = kernel.AddMonths(m, 1) {
		out = append(out, m)
	}
	return out
}

// leaveFits refuses days that are taken already, closed, or more than somebody has left.
func (s *Service) leaveFits(ctx context.Context, e domain.Employee, l domain.Leave) error {
	if err := s.stillOpen(ctx, monthsOf(l)...); err != nil {
		return err
	}
	near, err := s.Leaves(ctx, l.FromDay, l.ToDay)
	if err != nil {
		return err
	}
	for _, o := range near {
		if o.EmployeeID != e.ID || o.ID == l.ID || o.State == domain.Refused {
			continue
		}
		if o.Part == domain.WholeDay || l.Part == domain.WholeDay || o.Part == l.Part {
			return kernel.Invalid("%s đã xin nghỉ ngày %s.", e.Name, dayVN(max(o.FromDay, l.FromDay)))
		}
	}
	if l.Kind != domain.Annual {
		return nil
	}
	for year := l.FromDay[:4]; year <= l.ToDay[:4]; {
		b, err := s.balance(ctx, e, year)
		if err != nil {
			return err
		}
		want := s.calendar().Counted(l, year+"-01-01", year+"-12-31")
		if want > b.Entitled-b.Used {
			return kernel.Invalid("%s còn %s ngày phép năm %s. Chọn nghỉ không lương cho phần còn lại.", e.Name, kernel.FormatVN(max(0, b.Entitled-b.Used)), year)
		}
		year = kernel.AddMonths(year+"-01", 12)[:4]
	}
	return nil
}

func (s *Service) balance(ctx context.Context, e domain.Employee, year string) (LeaveBalance, error) {
	all, err := s.Leaves(ctx, year+"-01-01", year+"-12-31")
	return s.balanceOf(e, year, all), err
}
func (s *Service) balanceOf(e domain.Employee, year string, all []domain.Leave) LeaveBalance {
	b := LeaveBalance{Entitled: e.Entitled(year)}
	for _, l := range all {
		if l.EmployeeID != e.ID || l.Kind != domain.Annual {
			continue
		}
		n := s.calendar().Counted(l, year+"-01-01", year+"-12-31")
		switch l.State {
		case domain.Granted:
			b.Used += n
		case domain.Asked:
			b.Asked += n
		}
	}
	b.Left = b.Entitled - b.Used
	return b
}

func (s *Service) leave(ctx context.Context, id string) (*domain.Leave, error) {
	l, err := s.Leave(ctx, id)
	if err == nil && l == nil {
		err = kernel.NotFound("đơn nghỉ")
	}
	return l, err
}

func (s *Service) AnswerLeave(ctx context.Context, id string, in LeaveAnswer) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		l, err := s.leave(ctx, id)
		if err != nil {
			return err
		}
		e, err := s.employee(ctx, l.EmployeeID)
		if err != nil {
			return err
		}
		if l.State == domain.Granted {
			if err := s.stillOpen(ctx, monthsOf(*l)...); err != nil {
				return err
			}
		}
		if l.Answer, err = kernel.Text(in.Note, "Ghi chú", 300); err != nil {
			return err
		}
		l.State, l.AnsweredBy = domain.Refused, s.Asker(ctx).Name
		if in.Granted {
			if err := s.leaveFits(ctx, *e, *l); err != nil {
				return err
			}
			l.State = domain.Granted
		}
		return s.Store.SaveLeave(ctx, *l, false)
	})
}

// RemoveLeave takes back leave. People take back their own while nobody has answered.
func (s *Service) RemoveLeave(ctx context.Context, id string, own bool) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		l, err := s.leave(ctx, id)
		if err != nil {
			return err
		}
		if own {
			e, err := s.mine(ctx)
			if err != nil {
				return err
			}
			if e == nil || e.ID != l.EmployeeID {
				return kernel.NotFound("đơn nghỉ")
			}
			if l.State != domain.Asked {
				return kernel.Invalid("Đơn đã được trả lời. Nhờ quản lý hủy giúp.")
			}
		}
		if l.State == domain.Granted {
			if err := s.stillOpen(ctx, monthsOf(*l)...); err != nil {
				return err
			}
		}
		return s.DropLeave(ctx, id)
	})
}

// ---------- commission ----------

func (s *Service) bases() []domain.Basis {
	if s.Results == nil {
		return []domain.Basis{domain.Typed}
	}
	return append(slices.Clone(s.Results.Bases()), domain.Typed)
}

func (s *Service) SavePlan(ctx context.Context, id string, in CommissionPlanInput) (string, error) {
	err := s.Tx(ctx, func(ctx context.Context) error {
		p, isNew := domain.Plan{ID: kernel.NewID(), Active: true}, id == ""
		if !isNew {
			plans, err := s.Plans(ctx)
			if err != nil {
				return err
			}
			i := slices.IndexFunc(plans, func(x domain.Plan) bool { return x.ID == id })
			if i < 0 {
				return kernel.NotFound("cách tính hoa hồng")
			}
			p = plans[i]
		}
		var err error
		if p.Name, err = kernel.RequiredText(in.Name, "tên cách tính", 60); err != nil {
			return err
		}
		if in.Active != nil {
			p.Active = *in.Active
		}
		if len(in.Rules) == 0 || len(in.Rules) > 10 {
			return kernel.Invalid("Thêm ít nhất một khoản hoa hồng.")
		}
		p.Rules = []domain.Rule{}
		typed := 0
		for _, x := range in.Rules {
			f := &kernel.Fields{}
			r := domain.Rule{Label: f.Required(x.Label, "tên khoản hoa hồng", 60), Basis: x.Basis, Stepwise: x.Stepwise, Tiers: []domain.Tier{}}
			for _, t := range x.Tiers {
				r.Tiers = append(r.Tiers, domain.Tier{From: f.Money(t.From, "Mốc"), Pct: number(f, t.Pct, "Tỷ lệ hoa hồng", 100)})
			}
			if f.Err != nil {
				return f.Err
			}
			if !slices.Contains(s.bases(), r.Basis) {
				return kernel.Invalid("Chọn hoa hồng tính trên số nào.")
			}
			if r.Basis == domain.Typed {
				typed++
			}
			if err := r.Check(); err != nil {
				return err
			}
			p.Rules = append(p.Rules, r)
		}
		if typed > 1 {
			return kernel.Invalid("Mỗi cách tính chỉ có một khoản nhập tay.")
		}
		id = p.ID
		return s.Store.SavePlan(ctx, p, isNew)
	})
	return id, err
}

func (s *Service) TypeFigure(ctx context.Context, in FigureInput) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		month, err := s.readMonth(in.Month)
		if err != nil {
			return err
		}
		if err := s.stillOpen(ctx, month); err != nil {
			return err
		}
		if _, err := s.employee(ctx, in.EmployeeID); err != nil {
			return err
		}
		amount, err := in.Amount.Money("Doanh số")
		if err != nil {
			return err
		}
		return s.SetFigure(ctx, month, in.EmployeeID, amount)
	})
}

// ---------- pay ----------

func (s *Service) AddExtras(ctx context.Context, in ExtraInput) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		month, err := s.readMonth(in.Month)
		if err != nil {
			return err
		}
		if err := s.stillOpen(ctx, month); err != nil {
			return err
		}
		names := map[domain.ExtraKind]string{domain.Bonus: "Thưởng", domain.Cut: "Khấu trừ", domain.Advance: "Tạm ứng"}
		if names[in.Kind] == "" {
			return kernel.Invalid("Chọn thưởng, khấu trừ hoặc tạm ứng.")
		}
		f := &kernel.Fields{}
		x := domain.Extra{Month: month, Kind: in.Kind, Label: cmp.Or(f.Text(in.Label, "Nội dung", 80), names[in.Kind]), Amount: f.Money(in.Amount, "Số tiền"), Day: cmp.Or(kernel.DayOr(in.Day), s.today()), By: s.Asker(ctx).Name, CreatedAt: s.now()}
		if f.Err != nil {
			return f.Err
		}
		if x.Amount == 0 {
			return kernel.Invalid("Nhập số tiền.")
		}
		if len(in.EmployeeIDs) == 0 {
			return kernel.Invalid("Chọn nhân viên.")
		}
		for _, id := range in.EmployeeIDs {
			e, err := s.employee(ctx, id)
			if err != nil {
				return err
			}
			if !e.During(month) {
				return kernel.Invalid("%s không làm việc trong tháng này.", e.Name)
			}
			x.ID, x.EmployeeID = kernel.NewID(), id
			if err := s.SaveExtra(ctx, x); err != nil {
				return err
			}
		}
		return nil
	})
}
func (s *Service) RemoveExtra(ctx context.Context, id string) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		x, err := s.Extra(ctx, id)
		if err != nil {
			return err
		}
		if x == nil {
			return kernel.NotFound("khoản này")
		}
		if err := s.stillOpen(ctx, x.Month); err != nil {
			return err
		}
		return s.DropExtra(ctx, id)
	})
}

// CloseMonth settles the pay of a month. From then on nothing it was worked out from can change.
func (s *Service) CloseMonth(ctx context.Context, typed string) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		v, err := s.Payroll(ctx, typed)
		if err != nil {
			return err
		}
		label := v.Month[5:] + "/" + v.Month[:4]
		switch {
		case v.Closing != nil:
			return kernel.Invalid("Lương tháng %s đã chốt.", label)
		case !v.Over:
			return kernel.Invalid("Chốt lương tháng %s từ ngày %s.", label, dayVN(domain.LastDay(v.Month)))
		case len(v.Rows) == 0:
			return kernel.Invalid("Tháng %s chưa có nhân viên nào.", label)
		case v.Issues.Open > 0:
			return kernel.Invalid("Còn %d lần chấm công thiếu giờ ra.", v.Issues.Open)
		case v.Issues.Leaves > 0:
			return kernel.Invalid("Còn %d đơn nghỉ chưa trả lời.", v.Issues.Leaves)
		}
		slips := []domain.Slip{}
		for _, r := range v.Rows {
			if r.Net < 0 {
				return kernel.Invalid("%s đang âm %s. Chuyển bớt tạm ứng hoặc khấu trừ sang tháng sau.", r.Name, kernel.FormatVN(float64(-r.Net)))
			}
			slips = append(slips, r.Slip)
		}
		return s.Close(ctx, Closing{v.Month, s.now(), s.Asker(ctx).Name}, slips)
	})
}

// OpenMonth takes the closing back, as long as nobody has been paid.
func (s *Service) OpenMonth(ctx context.Context, month string) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		list, err := s.Closings(ctx)
		if err != nil {
			return err
		}
		if len(list) == 0 || !slices.ContainsFunc(list, func(c Closing) bool { return c.Month == month }) {
			return kernel.Invalid("Tháng này chưa chốt lương.")
		}
		if last := list[0].Month; last != month {
			return kernel.Invalid("Mở lại tháng %s/%s trước.", last[5:], last[:4])
		}
		slips, err := s.Kept(ctx, month, "")
		if err != nil {
			return err
		}
		if i := slices.IndexFunc(slips, func(k Kept) bool { return k.PaidAt != "" }); i >= 0 {
			return kernel.Invalid("Đã trả lương cho %s. Bỏ đánh dấu đã trả trước khi mở lại.", slips[i].Slip.Name)
		}
		return s.Reopen(ctx, month)
	})
}

// MarkPaid notes who has got their money.
func (s *Service) MarkPaid(ctx context.Context, month string, in PaidInput) error {
	return s.Tx(ctx, func(ctx context.Context) error {
		c, err := s.closing(ctx, month)
		if err != nil {
			return err
		}
		if c == nil {
			return kernel.Invalid("Chốt lương tháng này trước khi trả.")
		}
		method := cmp.Or(in.Method, s.Config.Get().PaymentMethods[0])
		if !slices.Contains(s.Config.Get().PaymentMethods, method) {
			return kernel.Invalid("Chọn hình thức trả.")
		}
		for _, id := range in.EmployeeIDs {
			at := s.now()
			if in.Undo {
				at, method = "", ""
			}
			if err := s.SetPaid(ctx, month, id, at, method); err != nil {
				return err
			}
		}
		return nil
	})
}

// ---------- everybody for themselves ----------

func (s *Service) mine(ctx context.Context) (*domain.Employee, error) {
	me := s.Asker(ctx)
	if me.ID == "" {
		return nil, nil
	}
	list, err := s.Employees(ctx)
	for i := range list {
		if list[i].UserID == me.ID {
			return &list[i], err
		}
	}
	return nil, err
}

const outside = "Chỉ chấm công được khi dùng mạng của cửa hàng."

// mayPunch says why somebody cannot clock in here, or nothing.
func (s *Service) mayPunch(address string) string {
	hr := s.Config.Get().HR
	switch {
	case !hr.SelfPunch:
		return "Quản lý chấm công cho cả cửa hàng."
	case len(hr.Networks) > 0 && !slices.ContainsFunc(hr.Networks, func(known string) bool { return sameNetwork(known, address) }):
		return outside
	}
	return ""
}

// sameNetwork compares two internet addresses. With the long kind (IPv6) every phone has one of its own, and the first
// half stands for the shop.
func sameNetwork(known, address string) bool {
	a, err := netip.ParseAddr(known)
	b, err2 := netip.ParseAddr(address)
	if err != nil || err2 != nil {
		return false
	}
	if a, b = a.Unmap(), b.Unmap(); a.Is4() || b.Is4() {
		return a == b
	}
	half, _ := a.WithZone("").Prefix(64)
	return half.Contains(b.WithZone(""))
}

// Punch is one touch on the phone: coming in, or leaving when they are here.
func (s *Service) Punch(ctx context.Context, address string) (out *PunchReply, err error) {
	if no := s.mayPunch(address); no != "" {
		return nil, kernel.Invalid("%s", no)
	}
	err = s.Tx(ctx, func(ctx context.Context) error {
		e, err := s.mine(ctx)
		if err != nil {
			return err
		}
		today, now := s.today(), s.now()
		if e == nil || !e.On(today) {
			return kernel.Invalid("Tài khoản của bạn chưa gắn với hồ sơ nhân viên đang làm việc.")
		}
		if err := s.stillOpen(ctx, today[:7]); err != nil {
			return err
		}
		yesterday := kernel.AddDays(today, -1)
		records, err := s.Records(ctx, yesterday, today)
		if err != nil {
			return err
		}
		shifts, _, err := s.shiftMap(ctx)
		if err != nil {
			return err
		}
		t, _ := time.Parse(time.RFC3339, now)
		done := map[string]bool{}
		for _, r := range records {
			if r.EmployeeID != e.ID {
				continue
			}
			came, _ := time.Parse(time.RFC3339, r.InAt)
			if r.OutAt == "" && t.Sub(came) < domain.StillHere*time.Minute {
				if t.Sub(came) < 3*time.Minute {
					return kernel.Invalid("Bạn vừa chấm vào. Chạm lại khi ra về.")
				}
				r.OutAt = now
				out = &PunchReply{ID: r.ID, At: now, Shift: shifts[r.ShiftID].Name}
				return s.Store.SaveRecord(ctx, r, false)
			}
			if left, err := time.Parse(time.RFC3339, r.OutAt); err == nil && t.Sub(left) < 3*time.Minute {
				return kernel.Invalid("Bạn vừa chấm ra.")
			}
			done[r.Day+r.ShiftID] = true
		}
		slots, err := s.Roster(ctx, yesterday, today)
		if err != nil {
			return err
		}
		var here, before []domain.Shift
		for _, x := range slots {
			if x.EmployeeID != e.ID || done[x.Day+x.ShiftID] {
				continue
			}
			if x.Day == today {
				here = append(here, shifts[x.ShiftID])
			} else {
				before = append(before, shifts[x.ShiftID])
			}
		}
		r := domain.TimeRecord{ID: kernel.NewID(), EmployeeID: e.ID, Day: today, InAt: now, Source: domain.Self}
		shift, old := domain.Nearest(domain.Minutes(s.clock().Hour(now)[:5]), here, before)
		if shift != nil {
			r.ShiftID = shift.ID
			if old {
				r.Day = yesterday
			}
		}
		out = &PunchReply{ID: r.ID, In: true, At: now}
		if shift != nil {
			out.Shift, out.Late = shift.Name, r.Count(shift, s.rules(), s.clock(), false).Late
		}
		return s.Store.SaveRecord(ctx, r, true)
	})
	return out, err
}
