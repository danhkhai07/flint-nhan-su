package app

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"flintsoftware.vn/flint-nhan-su/internal/hr/domain"
	"flintsoftware.vn/flint-nhan-su/internal/kernel"
)

// book is everything a month is worked out from, read once.
type book struct {
	month     domain.Month
	people    []domain.Employee // who worked here in the month
	shifts    []domain.Shift
	facts     map[string]domain.Facts
	asked     int
	calendar  []CalendarDay
	allLeaves []domain.Leave
}

func (s *Service) days(from string, n int) []CalendarDay {
	cal, out := s.calendar(), []CalendarDay{}
	for i := range n {
		d := kernel.AddDays(from, i)
		out = append(out, CalendarDay{d, cal.Rests(d), cal.Holidays[d]})
	}
	return out
}

// open reads the month. until is the last day that counts, which for a month going on is today.
func (s *Service) open(ctx context.Context, month string) (*book, error) {
	first, last := month+"-01", domain.LastDay(month)
	hr := s.Config.Get().HR
	b := &book{facts: map[string]domain.Facts{}, calendar: s.days(first, len(domain.Days(month)))}
	shifts, list, err := s.shiftMap(ctx)
	if err != nil {
		return nil, err
	}
	b.shifts = list
	b.month = domain.Month{Month: month, Until: min(last, s.today()), Now: s.now(), Calendar: s.calendar(), Shifts: shifts, Rules: s.rules(), Standard: hr.StandardDays, Clock: s.clock()}
	people, err := s.Employees(ctx)
	if err != nil {
		return nil, err
	}
	for _, e := range people {
		if e.During(month) {
			b.people = append(b.people, e)
			b.facts[e.ID] = domain.Facts{Employee: e, Roster: map[string][]string{}}
		}
	}
	records, err := s.Records(ctx, first, last)
	if err != nil {
		return nil, err
	}
	for _, r := range records {
		if f, ok := b.facts[r.EmployeeID]; ok {
			f.Records = append(f.Records, r)
			b.facts[r.EmployeeID] = f
		}
	}
	slots, err := s.Roster(ctx, first, last)
	if err != nil {
		return nil, err
	}
	for _, x := range slots {
		if f, ok := b.facts[x.EmployeeID]; ok {
			f.Roster[x.Day] = append(f.Roster[x.Day], x.ShiftID)
		}
	}
	if b.allLeaves, err = s.Leaves(ctx, first, last); err != nil {
		return nil, err
	}
	for _, l := range b.allLeaves {
		f, ok := b.facts[l.EmployeeID]
		if ok && l.State == domain.Granted {
			f.Leaves = append(f.Leaves, l)
			b.facts[l.EmployeeID] = f
		}
		if ok && l.State == domain.Asked {
			b.asked++
		}
	}
	return b, nil
}

func (b *book) sheet(id string) (domain.Sheet, []domain.DayView) { return b.month.Sheet(b.facts[id]) }

// ---------- employees ----------

func (s *Service) row(e domain.Employee, terms []domain.Terms, plans []domain.Plan, accounts []Account, leaves []domain.Leave, payroll bool) EmployeeRow {
	today := s.today()
	out := EmployeeRow{Employee: e, Gone: e.EndDay != "" && e.EndDay < today, Leave: s.balanceOf(e, today[:4], leaves)}
	for _, a := range accounts {
		if a.ID == e.UserID {
			out.Account = a.Name
		}
	}
	if !payroll {
		out.BankName, out.BankAccount, out.Dependents, out.Insured, out.InsuranceSalary, out.PlanID, out.Tax = "", "", 0, false, 0, "", domain.NoTax
		return out
	}
	for _, p := range plans {
		if p.ID == e.PlanID {
			out.PlanName = p.Name
		}
	}
	own := []domain.Terms{}
	for _, t := range terms {
		if t.EmployeeID == e.ID {
			own = append(own, t)
		}
	}
	out.Terms = domain.TermsIn(own, today[:7])
	if out.Terms == nil && len(own) > 0 { // agreed for later
		out.Terms = &own[0]
	}
	return out
}

func (s *Service) EmployeeList(ctx context.Context) (*EmployeeList, error) {
	me := s.Asker(ctx)
	today := s.today()
	out := &EmployeeList{Rows: []EmployeeRow{}, SalesNames: []string{}, Plans: []domain.Plan{}, Bases: s.bases(), Month: today[:7]}
	people, err := s.Employees(ctx)
	if err != nil {
		return nil, err
	}
	terms, err := s.Terms(ctx)
	if err != nil {
		return nil, err
	}
	if me.Payroll {
		if out.Plans, err = s.Plans(ctx); err != nil {
			return nil, err
		}
	}
	if out.Accounts, err = s.People.Accounts(ctx); err != nil {
		return nil, err
	}
	leaves, err := s.Leaves(ctx, today[:4]+"-01-01", today[:4]+"-12-31")
	if err != nil {
		return nil, err
	}
	if s.Results != nil {
		out.SalesNames = s.Results.Names(s.Config.Get())
	}
	for _, e := range people {
		out.Rows = append(out.Rows, s.row(e, terms, out.Plans, out.Accounts, leaves, me.Payroll))
	}
	return out, nil
}

func (s *Service) EmployeeDetail(ctx context.Context, id string) (*EmployeeDetail, error) {
	list, err := s.EmployeeList(ctx)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(list.Rows, func(r EmployeeRow) bool { return r.ID == id })
	if i < 0 {
		return nil, kernel.NotFound("nhân viên")
	}
	out := &EmployeeDetail{EmployeeRow: list.Rows[i], AllTerms: []domain.Terms{}, Leaves: []LeaveRow{}, Slips: []SlipBrief{}}
	if s.Asker(ctx).Payroll {
		terms, err := s.Terms(ctx)
		if err != nil {
			return nil, err
		}
		for _, t := range slices.Backward(terms) {
			if t.EmployeeID == id {
				out.AllTerms = append(out.AllTerms, t)
			}
		}
		if out.Slips, err = s.slips(ctx, id); err != nil {
			return nil, err
		}
	}
	if out.Leaves, err = s.leavesOf(ctx, out.Employee, 12); err != nil {
		return nil, err
	}
	b, err := s.open(ctx, list.Month)
	if err != nil {
		return nil, err
	}
	if _, ok := b.facts[id]; ok {
		out.Sheet, _ = b.sheet(id)
	}
	return out, nil
}

func (s *Service) slips(ctx context.Context, id string) ([]SlipBrief, error) {
	kept, err := s.Kept(ctx, "", id)
	out := []SlipBrief{}
	for _, k := range kept {
		out = append(out, SlipBrief{k.Slip.Month, k.Slip.Net, k.Slip.Gross, k.PaidAt})
	}
	return out, err
}

func (s *Service) leavesOf(ctx context.Context, e domain.Employee, most int) ([]LeaveRow, error) {
	all, err := s.Leaves(ctx, "", "9999-12-31")
	out := []LeaveRow{}
	for _, l := range all {
		if l.EmployeeID == e.ID && len(out) < most {
			out = append(out, LeaveRow{Leave: l, Name: e.Name, Days: s.calendar().Counted(l, l.FromDay, l.ToDay)})
		}
	}
	return out, err
}

// ---------- roster and time ----------

func monday(day string) string {
	for kernel.DaysBetween("2024-01-01", day)%7 != 0 { // a Monday
		day = kernel.AddDays(day, -1)
	}
	return day
}

// Week is the roster of the week a day lies in.
func (s *Service) Week(ctx context.Context, day string) (*RosterView, error) {
	from := monday(cmp.Or(kernel.DayOr(day), s.today()))
	to := kernel.AddDays(from, 6)
	out := &RosterView{From: from, Today: s.today(), Days: s.days(from, 7), Rows: []RosterRow{}}
	shifts, list, err := s.shiftMap(ctx)
	if err != nil {
		return nil, err
	}
	out.Shifts = list
	slots, err := s.Roster(ctx, kernel.AddDays(from, -7), to)
	if err != nil {
		return nil, err
	}
	leaves, err := s.Leaves(ctx, from, to)
	if err != nil {
		return nil, err
	}
	people, err := s.Employees(ctx)
	if err != nil {
		return nil, err
	}
	for _, x := range slots {
		out.Before = out.Before || x.Day < from
	}
	for _, e := range people {
		if e.EndDay != "" && e.EndDay < from || e.StartDay > to {
			continue
		}
		row := RosterRow{Brief: brief(e)}
		for _, d := range out.Days {
			cell := RosterCell{Shifts: []string{}, Off: !e.On(d.Day)}
			for _, x := range slots {
				if x.EmployeeID == e.ID && x.Day == d.Day {
					cell.Shifts = append(cell.Shifts, x.ShiftID)
					row.Minutes += shifts[x.ShiftID].Length()
				}
			}
			for _, l := range leaves {
				if l.EmployeeID == e.ID && l.Covers(d.Day) && l.State != domain.Refused {
					cell.Leave, cell.Part, cell.Asked = l.Kind, l.Part, l.State == domain.Asked
				}
			}
			row.Cells = append(row.Cells, cell)
		}
		out.Rows = append(out.Rows, row)
	}
	return out, nil
}

// presence says where somebody is.
func (s *Service) presence(b *book, v domain.DayView) Presence {
	switch {
	case v.Here:
		return Here
	case len(v.Records) > 0:
		return Done
	case v.LeaveOf >= 1:
		return Away
	case v.Absent:
		return Missing
	case len(v.Shifts) == 0:
		if v.LeaveOf > 0 {
			return Away
		}
		return Off
	}
	now, today := b.month.Now, s.today()
	for _, id := range v.Shifts {
		from, _ := b.month.Shifts[id].Span()
		if v.Day == today && domain.Minutes(s.clock().Hour(now)[:5]) > from+b.month.Rules.Grace && v.LeaveOf == 0 && v.Holiday == "" {
			return Overdue
		}
	}
	return Expected
}

func (s *Service) Board(ctx context.Context, day string) (*DayBoard, error) {
	day = cmp.Or(kernel.DayOr(day), s.today())
	b, err := s.open(ctx, day[:7])
	if err != nil {
		return nil, err
	}
	closed, err := s.closing(ctx, day[:7])
	if err != nil {
		return nil, err
	}
	return s.board(b, day, closed != nil), nil
}

func (s *Service) board(b *book, day string, closed bool) *DayBoard {
	out := &DayBoard{CalendarDay: s.days(day, 1)[0], Today: s.today(), Closed: closed, Shifts: b.shifts, Rows: []BoardRow{}}
	for _, e := range b.people {
		if !e.On(day) {
			continue
		}
		_, views := b.sheet(e.ID)
		v := views[kernel.DaysBetween(day[:7]+"-01", day)]
		if v.LeaveOf == 0 && len(v.Shifts) > len(v.Records) {
			out.Blank++
		}
		out.Rows = append(out.Rows, BoardRow{brief(e), s.presence(b, v), v})
	}
	order := func(r BoardRow) int {
		return slices.Index([]Presence{Overdue, Missing, Here, Expected, Done, Away, Off}, r.State)
	}
	slices.SortStableFunc(out.Rows, func(a, b BoardRow) int { return order(a) - order(b) })
	return out
}

func (s *Service) Timesheet(ctx context.Context, typed string) (*Timesheet, error) {
	month, err := s.readMonth(typed)
	if err != nil {
		return nil, err
	}
	b, err := s.open(ctx, month)
	if err != nil {
		return nil, err
	}
	closed, err := s.closing(ctx, month)
	out := &Timesheet{Month: month, Today: s.today(), Closed: closed != nil, Days: b.calendar, Shifts: b.shifts, Rows: []SheetRow{}}
	for _, e := range b.people {
		sheet, days := b.sheet(e.ID)
		out.Rows = append(out.Rows, SheetRow{brief(e), sheet, days})
	}
	return out, err
}

func (s *Service) TimesheetCSV(ctx context.Context, month string) (string, error) {
	t, err := s.Timesheet(ctx, month)
	if err != nil {
		return "", err
	}
	head := []any{"Mã", "Nhân viên", "Vị trí"}
	for _, d := range t.Days {
		head = append(head, dayVN(d.Day))
	}
	lines := []string{kernel.CSVRow(append(head, "Công làm", "Phép có lương", "Ngày lễ", "Tổng công", "Công chuẩn", "Công ngày nghỉ", "Công ngày lễ", "Tăng ca (giờ)", "Lần trễ, về sớm", "Phút trễ, về sớm", "Vắng")...)}
	for _, r := range t.Rows {
		cells := []any{r.Code, r.Name, r.Position}
		for _, d := range r.Days {
			switch {
			case d.Credit > 0:
				cells = append(cells, d.Credit)
			case d.Leave != "":
				cells = append(cells, map[domain.LeaveKind]string{domain.Annual: "P", domain.Personal: "R", domain.Sick: "O", domain.Unpaid: "KL"}[d.Leave])
			case d.Absent:
				cells = append(cells, "V")
			default:
				cells = append(cells, "")
			}
		}
		x := r.Sheet
		over := kernel.Precision(2).Round(float64(x.Overtime+x.RestOvertime+x.HolidayOvertime) / 60)
		lines = append(lines, kernel.CSVRow(append(cells, x.Worked, x.LeavePaid, x.Holidays, x.Paid(), x.Standard, x.RestWorked, x.HolidayWorked, over, x.LateTimes, x.LateMinutes, x.Absent)...))
	}
	return "\ufeff" + strings.Join(lines, "\r\n") + "\r\n", nil
}

func (s *Service) LeaveList(ctx context.Context, year string) (*LeaveList, error) {
	today := s.today()
	if kernel.DayOr(year+"-01-01") == "" {
		year = today[:4]
	}
	out := &LeaveList{Year: year, Rows: []LeaveRow{}, People: []Balance{}}
	people, err := s.Employees(ctx)
	if err != nil {
		return nil, err
	}
	all, err := s.Leaves(ctx, year+"-01-01", year+"-12-31")
	if err != nil {
		return nil, err
	}
	left, names := map[string]float64{}, map[string]string{}
	for _, e := range people {
		b := s.balanceOf(e, year, all)
		left[e.ID], names[e.ID] = b.Left, e.Name
		if e.StartDay[:4] <= year && (e.EndDay == "" || e.EndDay >= today) {
			out.People = append(out.People, Balance{brief(e), b})
		}
	}
	for _, l := range all {
		if l.State == domain.Asked {
			out.Asked++
		}
		out.Rows = append(out.Rows, LeaveRow{l, names[l.EmployeeID], s.calendar().Counted(l, l.FromDay, l.ToDay), left[l.EmployeeID]})
	}
	return out, nil
}

// ---------- commission and pay ----------

// earnings works out what everybody brought in during a month.
type earnings struct {
	of      map[string]map[domain.Basis]int64 // by the name on orders and jobs
	typed   map[string]int64                  // by employee
	plans   []domain.Plan
	results []Result
}

func (s *Service) earnings(ctx context.Context, month string) (*earnings, error) {
	out := &earnings{of: map[string]map[domain.Basis]int64{}}
	var err error
	if s.Results != nil {
		clock := s.clock()
		if out.results, err = s.Results.Results(ctx, clock.Start(month+"-01"), clock.Start(kernel.AddMonths(month, 1)+"-01")); err != nil {
			return nil, err
		}
		for _, r := range out.results {
			if out.of[r.Name] == nil {
				out.of[r.Name] = map[domain.Basis]int64{}
			}
			out.of[r.Name][r.Basis] += r.Amount
		}
	}
	if out.typed, err = s.Figures(ctx, month); err != nil {
		return nil, err
	}
	out.plans, err = s.Plans(ctx)
	return out, err
}
func (x *earnings) earn(e domain.Employee) (plan domain.Plan, earned []domain.Earned, total int64) {
	i := slices.IndexFunc(x.plans, func(p domain.Plan) bool { return p.ID == e.PlanID })
	if i < 0 {
		return plan, []domain.Earned{}, 0
	}
	plan = x.plans[i]
	earned, total = plan.Earn(func(b domain.Basis) int64 {
		if b == domain.Typed {
			return x.typed[e.ID]
		}
		if e.SalesName == "" {
			return 0
		}
		return x.of[e.SalesName][b]
	})
	return plan, earned, total
}

func (s *Service) Commission(ctx context.Context, typed string) (*CommissionView, error) {
	month, err := s.readMonth(typed)
	if err != nil {
		return nil, err
	}
	x, err := s.earnings(ctx, month)
	if err != nil {
		return nil, err
	}
	closed, err := s.closing(ctx, month)
	if err != nil {
		return nil, err
	}
	people, err := s.Employees(ctx)
	if err != nil {
		return nil, err
	}
	out := &CommissionView{Month: month, Closed: closed != nil, Bases: s.bases(), Rows: []CommissionRow{}, Unknown: []Unknown{}, Plans: x.plans}
	kept := map[string]domain.Slip{}
	if closed != nil { // as it was paid
		slips, err := s.Kept(ctx, month, "")
		if err != nil {
			return nil, err
		}
		for _, k := range slips {
			kept[k.Slip.EmployeeID] = k.Slip
		}
	}
	known := map[string]bool{}
	for _, e := range people {
		if !e.During(month) {
			continue
		}
		if e.SalesName != "" {
			known[e.SalesName] = true
		}
		plan, earned, total := x.earn(e)
		if slip, ok := kept[e.ID]; ok {
			earned, total = slip.Commission, slip.Commissions
		}
		row := CommissionRow{Brief: brief(e), PlanID: plan.ID, PlanName: plan.Name, SalesName: e.SalesName, Earned: earned, Total: total, Typed: x.typed[e.ID]}
		row.NeedsType = slices.ContainsFunc(plan.Rules, func(r domain.Rule) bool { return r.Basis == domain.Typed })
		out.Rows, out.Total = append(out.Rows, row), out.Total+total
	}
	slices.SortStableFunc(out.Rows, func(a, b CommissionRow) int { return cmp.Compare(b.Total, a.Total) })
	for _, r := range x.results {
		if r.Name != "" && !known[r.Name] && r.Amount != 0 && r.Basis != domain.Margin {
			out.Unknown = append(out.Unknown, Unknown{r.Name, r.Basis, r.Amount})
		}
	}
	return out, nil
}

// Payroll is the pay of a month: worked out afresh while it is open, as it was settled once it is closed.
func (s *Service) Payroll(ctx context.Context, typed string) (*PayrollView, error) {
	month, err := s.readMonth(typed)
	if err != nil {
		return nil, err
	}
	closings, err := s.Closings(ctx)
	if err != nil {
		return nil, err
	}
	out := &PayrollView{Month: month, Over: s.today() >= domain.LastDay(month), Rows: []PayRow{}, Sum: PaySum{Month: month}}
	if out.Trend, err = s.trend(ctx, closings); err != nil {
		return nil, err
	}
	people, err := s.Employees(ctx)
	if err != nil {
		return nil, err
	}
	first := s.today()[:7]
	for _, e := range people {
		first = min(first, e.StartDay[:7])
	}
	first = max(first, kernel.AddMonths(s.today()[:7], -23))
	for m := s.today()[:7]; m >= first; m = kernel.AddMonths(m, -1) {
		out.Months = append(out.Months, m)
	}
	extras, err := s.Extras(ctx, month)
	if err != nil {
		return nil, err
	}
	extrasOf := func(id string) []domain.Extra {
		own := []domain.Extra{}
		for _, x := range extras {
			if x.EmployeeID == id {
				own = append(own, x)
			}
		}
		return own
	}
	for i := range closings {
		if closings[i].Month == month {
			out.Closing = &closings[i]
		}
	}
	if out.Closing != nil {
		kept, err := s.Kept(ctx, month, "")
		if err != nil {
			return nil, err
		}
		for _, k := range kept {
			out.Rows = append(out.Rows, PayRow{Slip: k.Slip, ID: k.Slip.EmployeeID, PaidAt: k.PaidAt, Method: k.Method, Extra: extrasOf(k.Slip.EmployeeID)})
			out.Sum.add(k.Slip, k.PaidAt != "")
		}
		return out, nil
	}
	b, err := s.open(ctx, month)
	if err != nil {
		return nil, err
	}
	x, err := s.earnings(ctx, month)
	if err != nil {
		return nil, err
	}
	terms, err := s.Terms(ctx)
	if err != nil {
		return nil, err
	}
	law := s.law()
	out.Issues.Leaves = b.asked
	for _, e := range b.people {
		sheet, _ := b.sheet(e.ID)
		out.Issues.add(sheet)
		own := []domain.Terms{}
		for _, t := range terms {
			if t.EmployeeID == e.ID {
				own = append(own, t)
			}
		}
		agreed := domain.TermsIn(own, month)
		if agreed == nil {
			out.Issues.NoTerms++
		}
		_, earned, _ := x.earn(e)
		mine := extrasOf(e.ID)
		slip := law.Slip(e, agreed, month, sheet, earned, mine)
		out.Rows = append(out.Rows, PayRow{Slip: slip, ID: e.ID, NoTerms: agreed == nil, Extra: mine})
		out.Sum.add(slip, false)
	}
	return out, nil
}
func (i *PayIssues) add(x domain.Sheet) {
	i.Open, i.Offered, i.Absent = i.Open+x.Open, i.Offered+x.Offered, i.Absent+x.Absent
}

func (s *Service) trend(ctx context.Context, closings []Closing) ([]PaySum, error) {
	out := []PaySum{}
	for _, c := range closings[:min(6, len(closings))] {
		kept, err := s.Kept(ctx, c.Month, "")
		if err != nil {
			return nil, err
		}
		sum := PaySum{Month: c.Month}
		for _, k := range kept {
			sum.add(k.Slip, k.PaidAt != "")
		}
		out = append(out, sum)
	}
	slices.Reverse(out)
	return out, nil
}

func (s *Service) PayrollCSV(ctx context.Context, month string) (string, error) {
	v, err := s.Payroll(ctx, month)
	if err != nil {
		return "", err
	}
	lines := []string{kernel.CSVRow("Mã", "Nhân viên", "Vị trí", "Công", "Công chuẩn", "Lương", "Hoa hồng", "Phụ cấp, thưởng", "Tổng thu nhập", "Bảo hiểm", "Thuế TNCN", "Tạm ứng", "Khấu trừ khác", "Thực nhận", "Ngân hàng", "Số tài khoản", "Nội dung chuyển khoản", "Đã trả")}
	for _, r := range v.Rows {
		other := r.Gross - r.Insurance - r.Tax - r.Advances - r.Net
		paid := ""
		if r.PaidAt != "" {
			paid = s.clock().Day(r.PaidAt)
		}
		lines = append(lines, kernel.CSVRow(r.Code, r.Name, r.Position, r.Sheet.Paid(), r.Sheet.Standard, r.Wage, r.Commissions, r.Extras, r.Gross, r.Insurance, r.Tax, r.Advances, other, r.Net, r.Bank, r.Account,
			fmt.Sprintf("Luong thang %s %s", v.Month[5:]+"/"+v.Month[:4], r.Code), paid))
	}
	return "\ufeff" + strings.Join(lines, "\r\n") + "\r\n", nil
}

// ---------- overviews ----------

func (s *Service) Home(ctx context.Context) (*StaffHome, error) {
	me, today := s.Asker(ctx), s.today()
	month := today[:7]
	b, err := s.open(ctx, month)
	if err != nil {
		return nil, err
	}
	closings, err := s.Closings(ctx)
	if err != nil {
		return nil, err
	}
	closed := func(m string) bool {
		return slices.ContainsFunc(closings, func(c Closing) bool { return c.Month == m })
	}
	out := &StaffHome{Board: *s.board(b, today, closed(month)), Asked: []LeaveRow{}, Month: month, Trend: []PaySum{}, Contract: []Ending{}, People: len(b.people)}
	all, err := s.LeaveList(ctx, today[:4])
	if err != nil {
		return nil, err
	}
	for _, l := range all.Rows {
		if l.State == domain.Asked {
			out.Asked = append(out.Asked, l)
		}
	}
	people, err := s.Employees(ctx)
	if err != nil {
		return nil, err
	}
	out.Unused = len(people) == 0
	limit := kernel.AddDays(today, 30)
	for _, e := range b.people {
		sheet, days := b.sheet(e.ID)
		out.Issues.add(sheet)
		out.Paid += sheet.Paid() + sheet.RestWorked + sheet.HolidayWorked
		out.Late, out.Overtime = out.Late+sheet.LateTimes, out.Overtime+sheet.Overtime+sheet.RestOvertime+sheet.HolidayOvertime
		out.Rostered = out.Rostered || slices.ContainsFunc(days, func(d domain.DayView) bool { return len(d.Shifts) > 0 })
		if e.ContractEnd != "" && e.ContractEnd <= limit && e.On(today) {
			out.Contract = append(out.Contract, Ending{brief(e), e.ContractEnd})
		}
	}
	slices.SortFunc(out.Contract, func(a, b Ending) int { return strings.Compare(a.Day, b.Day) })
	out.Issues.Leaves = len(out.Asked)
	if me.Payroll {
		v, err := s.Payroll(ctx, month)
		if err != nil {
			return nil, err
		}
		out.Pay, out.Trend, out.Issues.NoTerms = &v.Sum, v.Trend, v.Issues.NoTerms
		for _, t := range v.Trend {
			out.ToPay += t.Unpaid
		}
		if last := kernel.AddMonths(month, -1); !closed(last) && slices.ContainsFunc(people, func(e domain.Employee) bool { return e.During(last) }) {
			out.ToClose = last
		}
	}
	return out, nil
}

func (s *Service) Mine(ctx context.Context, address string) (*Mine, error) {
	today := s.today()
	out := &Mine{Today: today, Address: address, Month: today[:7], State: Off, Shifts: []domain.Shift{}, Ahead: []RosterDay{}, Days: []domain.DayView{}, Leaves: []LeaveRow{}, Slips: []SlipBrief{}, Earned: []domain.Earned{}}
	e, err := s.mine(ctx)
	if err != nil || e == nil {
		return out, err
	}
	me := brief(*e)
	out.Employee = &me
	b, err := s.open(ctx, out.Month)
	if err != nil {
		return nil, err
	}
	out.Shifts = b.shifts
	if _, ok := b.facts[e.ID]; ok {
		sheet, days := b.sheet(e.ID)
		out.Sheet, out.Days = &sheet, days
		day := days[kernel.DaysBetween(out.Month+"-01", today)]
		out.Day, out.State = &day, s.presence(b, day)
	}
	if out.State != Here { // a night shift that began yesterday
		past, err := s.Records(ctx, kernel.AddDays(today, -1), kernel.AddDays(today, -1))
		if err != nil {
			return nil, err
		}
		for _, r := range past {
			if r.EmployeeID == e.ID && r.OutAt == "" && s.today() == today {
				if shift, ok := b.month.Shifts[r.ShiftID]; ok {
					if _, to := shift.Span(); to > 1440 {
						out.State = Here
						out.Day.Records = append([]domain.TimeRecord{r}, out.Day.Records...)
					}
				}
			}
		}
	}
	out.Refusal = s.mayPunch(address)
	out.Punch = out.Refusal == "" && e.On(today)
	slots, err := s.Roster(ctx, today, kernel.AddDays(today, 7))
	if err != nil {
		return nil, err
	}
	coming, err := s.Leaves(ctx, today, kernel.AddDays(today, 7))
	if err != nil {
		return nil, err
	}
	for _, d := range s.days(today, 8) {
		x := RosterDay{CalendarDay: d, RosterCell: RosterCell{Shifts: []string{}, Off: !e.On(d.Day)}}
		for _, slot := range slots {
			if slot.EmployeeID == e.ID && slot.Day == d.Day {
				x.Shifts = append(x.Shifts, slot.ShiftID)
			}
		}
		for _, l := range coming {
			if l.EmployeeID == e.ID && l.Covers(d.Day) && l.State != domain.Refused {
				x.Leave, x.Part, x.Asked = l.Kind, l.Part, l.State == domain.Asked
			}
		}
		out.Ahead = append(out.Ahead, x)
	}
	if out.Leave, err = s.balance(ctx, *e, today[:4]); err != nil {
		return nil, err
	}
	if out.Leaves, err = s.leavesOf(ctx, *e, 6); err != nil {
		return nil, err
	}
	if out.Slips, err = s.slips(ctx, e.ID); err != nil {
		return nil, err
	}
	if s.Config.Get().HR.ShowEarned && e.PlanID != "" {
		x, err := s.earnings(ctx, out.Month)
		if err != nil {
			return nil, err
		}
		_, out.Earned, out.Total = x.earn(*e)
	}
	return out, nil
}

// MySlip is a payslip of a closed month, for the person it belongs to.
func (s *Service) MySlip(ctx context.Context, month string) (*PayRow, error) {
	e, err := s.mine(ctx)
	if err != nil {
		return nil, err
	}
	if e == nil {
		return nil, kernel.NotFound("phiếu lương")
	}
	return s.keptSlip(ctx, month, e.ID)
}
func (s *Service) keptSlip(ctx context.Context, month, id string) (*PayRow, error) {
	kept, err := s.Kept(ctx, month, id)
	if err != nil {
		return nil, err
	}
	if len(kept) == 0 {
		return nil, kernel.NotFound("phiếu lương")
	}
	return &PayRow{Slip: kept[0].Slip, ID: id, PaidAt: kept[0].PaidAt, Method: kept[0].Method, Extra: []domain.Extra{}}, nil
}
