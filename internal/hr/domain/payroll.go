package domain

import (
	"math"
	"slices"

	"flintsoftware.vn/flint-nhan-su/internal/kernel"
)

// DayView is one person on one day.
type DayView struct {
	Day      string       `json:"day"`
	Shifts   []string     `json:"shifts"` // on the roster
	Credit   float64      `json:"credit"`
	Overtime int          `json:"overtime"`
	Offered  int          `json:"offered_overtime"`
	Late     int          `json:"late"`
	Early    int          `json:"early"`
	Leave    LeaveKind    `json:"leave"` // empty when there is none
	LeaveOf  float64      `json:"leave_of"`
	Rest     bool         `json:"rest"`
	Holiday  string       `json:"holiday"`
	Open     bool         `json:"open"`   // no time of leaving, and too long ago to be still at work
	Here     bool         `json:"here"`   // came and has not left yet
	Absent   bool         `json:"absent"` // on the roster, not here, nobody knows why
	Records  []TimeRecord `json:"records"`
}

// Sheet is what somebody's month comes to (bảng công).
type Sheet struct {
	Standard        float64 `json:"standard"` // days of work of a full month
	Worked          float64 `json:"worked"`
	Minutes         int     `json:"minutes"`
	RestWorked      float64 `json:"rest_worked"`
	RestMinutes     int     `json:"rest_minutes"`
	HolidayWorked   float64 `json:"holiday_worked"`
	HolidayMinutes  int     `json:"holiday_minutes"`
	Overtime        int     `json:"overtime"` // minutes on ordinary days
	RestOvertime    int     `json:"rest_overtime"`
	HolidayOvertime int     `json:"holiday_overtime"`
	LeavePaid       float64 `json:"leave_paid"`
	LeaveUnpaid     float64 `json:"leave_unpaid"`
	Holidays        float64 `json:"holidays"` // paid without working
	Present         int     `json:"present"`  // days with any work
	LateTimes       int     `json:"late_times"`
	LateMinutes     int     `json:"late_minutes"` // early leaving included
	Absent          int     `json:"absent"`
	Open            int     `json:"open"`
	Offered         int     `json:"offered_overtime"`
}

// Paid are the days that count for an agreed wage.
func (s Sheet) Paid() float64 { return round2(s.Worked + s.LeavePaid + s.Holidays) }

// Facts is everything about one person that a month is worked out from.
type Facts struct {
	Employee Employee
	Records  []TimeRecord
	Roster   map[string][]string // shifts by day
	Leaves   []Leave             // granted
}

// Month works out the days of a month up to and including until.
type Month struct {
	Month    string
	Until    string // later days have not happened yet
	Now      string // the moment, to tell who should have come by now
	Calendar Calendar
	Shifts   map[string]Shift
	Rules    Rules
	Standard float64 // zero: every day that is not a day of rest
	Clock    kernel.Clock
}

// StandardDays is how many days of work make a full month.
func (m Month) StandardDays() float64 {
	if m.Standard > 0 {
		return m.Standard
	}
	n := 0.0
	for _, d := range Days(m.Month) {
		if !m.Calendar.Rests(d) {
			n++
		}
	}
	return n
}

// StillHere is how long after coming in somebody without a time of leaving may still be at work.
const StillHere = 18 * 60

// atWork tells an unfinished record from a forgotten one. Once the month is over every unfinished record has to be completed.
func (m Month) atWork(r TimeRecord) bool {
	return r.OutAt == "" && m.Now != "" && m.Clock.Day(m.Now)[:7] == m.Month && between(r.InAt, m.Now) < StillHere
}

// Sheet adds up the month of one person.
func (m Month) Sheet(f Facts) (Sheet, []DayView) {
	sum, views := Sheet{Standard: m.StandardDays()}, []DayView{}
	records := map[string][]TimeRecord{}
	for _, r := range f.Records {
		records[r.Day] = append(records[r.Day], r)
	}
	for _, day := range Days(m.Month) {
		v := DayView{Day: day, Shifts: f.Roster[day], Rest: m.Calendar.Rests(day), Holiday: m.Calendar.Holidays[day], Records: records[day]}
		if v.Shifts == nil {
			v.Shifts = []string{}
		}
		if v.Records == nil {
			v.Records = []TimeRecord{}
		}
		if !f.Employee.On(day) && len(v.Records) == 0 {
			v.Shifts = []string{}
			views = append(views, v)
			continue
		}
		for _, l := range f.Leaves {
			if l.Covers(day) && !v.Rest && v.Holiday == "" {
				v.Leave, v.LeaveOf = l.Kind, math.Min(1, v.LeaveOf+l.Size())
				if day <= m.Until {
					if l.Kind.Paid() {
						sum.LeavePaid += l.Size()
					} else {
						sum.LeaveUnpaid += l.Size()
					}
				}
			}
		}
		minutes := 0
		for _, r := range v.Records {
			var shift *Shift
			if s, ok := m.Shifts[r.ShiftID]; ok {
				shift = &s
			}
			t := r.Count(shift, m.Rules, m.Clock, v.LeaveOf == .5)
			v.Credit, v.Overtime, v.Offered = v.Credit+t.Credit, v.Overtime+r.Overtime, v.Offered+t.OfferedOT
			v.Late, v.Early, v.Open = v.Late+t.Late, v.Early+t.Early, v.Open || t.Open && !m.atWork(r)
			v.Here = v.Here || t.Open && m.atWork(r)
			minutes += t.Minutes
			if t.Late > 0 || t.Early > 0 {
				sum.LateTimes++
				sum.LateMinutes += t.Late + t.Early
			}
		}
		if v.LeaveOf > 0 && v.LeaveOf < 1 { // the half that was taken off is not paid twice
			v.Credit = math.Min(v.Credit, 1-v.LeaveOf)
		}
		v.Credit = round2(v.Credit)
		if len(v.Records) > 0 {
			sum.Present++
		}
		if v.Open {
			sum.Open++
		}
		sum.Offered += v.Offered
		switch {
		case v.Holiday != "":
			sum.HolidayWorked, sum.HolidayMinutes, sum.HolidayOvertime = sum.HolidayWorked+v.Credit, sum.HolidayMinutes+minutes, sum.HolidayOvertime+v.Overtime
			if day <= m.Until && !v.Rest {
				sum.Holidays++
			}
		case v.Rest:
			sum.RestWorked, sum.RestMinutes, sum.RestOvertime = sum.RestWorked+v.Credit, sum.RestMinutes+minutes, sum.RestOvertime+v.Overtime
		default:
			sum.Worked, sum.Minutes, sum.Overtime = sum.Worked+v.Credit, sum.Minutes+minutes, sum.Overtime+v.Overtime
		}
		if v.Absent = m.missed(v); v.Absent {
			sum.Absent++
		}
		views = append(views, v)
	}
	for _, n := range []*float64{&sum.Worked, &sum.RestWorked, &sum.HolidayWorked, &sum.LeavePaid, &sum.LeaveUnpaid} {
		*n = round2(*n)
	}
	return sum, views
}

// missed: somebody stands on the roster and did not come, although the shift is over.
func (m Month) missed(v DayView) bool {
	if len(v.Records) > 0 || v.LeaveOf >= .5 || v.Holiday != "" || len(v.Shifts) == 0 {
		return false
	}
	return !slices.ContainsFunc(v.Shifts, func(id string) bool {
		s, ok := m.Shifts[id]
		_, to := s.Span()
		return !ok || between(m.Clock.Start(v.Day), m.Now) < to
	})
}

// ---------- pay ----------

type ExtraKind string

const (
	Bonus   ExtraKind = "bonus"
	Cut     ExtraKind = "cut"
	Advance ExtraKind = "advance"
)

var ExtraKinds = []ExtraKind{Bonus, Cut, Advance}

// Extra is money for one person in one month beside the agreed pay.
type Extra struct {
	ID         string    `json:"id"`
	EmployeeID string    `json:"employee_id"`
	Month      string    `json:"month"`
	Kind       ExtraKind `json:"kind"`
	Label      string    `json:"label"`
	Amount     int64     `json:"amount"`
	Day        string    `json:"day"`
	By         string    `json:"by"`
	CreatedAt  string    `json:"created_at"`
}

// Law is what the state asks for. All of it can be changed in the settings, because it changes every other year.
type Law struct {
	SocialPct, HealthPct, JobPct float64 // from the wage of the employee
	EmployerPct                  float64 // on top of it, paid by the shop
	InsuranceCap, JobCap         int64   // the highest wage that insurance is taken from
	SelfRelief, DependentRelief  int64   // a month, free of tax
	FlatPct                      float64
	FlatFrom                     int64 // payments below this are not taxed at the flat rate
	OvertimePct, RestPct         float64
	HolidayPct                   float64
	DayHours                     float64
}

// brackets of the law on personal income tax 109/2025/QH15, article 9, for one month.
var brackets = []Tier{{0, 5}, {10_000_000, 10}, {30_000_000, 20}, {60_000_000, 30}, {100_000_000, 35}}

// IncomeTax is the tax on a month's taxable income.
func IncomeTax(income int64) int64 {
	if income <= 0 {
		return 0
	}
	tax, _ := Rule{Stepwise: true, Tiers: brackets}.Pay(income)
	return tax
}

// SlipLine is a line of a payslip. What is taken off is written as a positive amount in Cuts.
type SlipLine struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Detail string `json:"detail"`
	Amount int64  `json:"amount"`
}

// Slip is what one person gets for a month (phiếu lương).
type Slip struct {
	EmployeeID  string     `json:"employee_id"`
	Code        string     `json:"code"`
	Name        string     `json:"name"`
	Position    string     `json:"position"`
	Team        string     `json:"team"`
	Bank        string     `json:"bank"`
	Account     string     `json:"account"`
	Month       string     `json:"month"`
	Kind        PayKind    `json:"kind"`
	Base        int64      `json:"base"`
	Sheet       Sheet      `json:"sheet"`
	Earnings    []SlipLine `json:"earnings"`
	Cuts        []SlipLine `json:"cuts"`
	Commission  []Earned   `json:"commission"`
	Wage        int64      `json:"wage"` // for the days of work, overtime included
	Commissions int64      `json:"commissions"`
	Extras      int64      `json:"extras"` // allowances and bonuses
	Gross       int64      `json:"gross"`
	Taxable     int64      `json:"taxable"` // after what is free of tax
	Insurance   int64      `json:"insurance"`
	Tax         int64      `json:"tax"`
	Advances    int64      `json:"advances"`
	Net         int64      `json:"net"`
	Employer    int64      `json:"employer"` // insurance that the shop pays on top
}

func days(v float64) string { return kernel.FormatVN(v) + " công" }
func hours(minutes int) string {
	return kernel.FormatVN(round2(float64(minutes)/60)) + " giờ"
}

// Work out the slip of a month.
func (law Law) Slip(e Employee, terms *Terms, m string, sheet Sheet, earned []Earned, extras []Extra) Slip {
	s := Slip{EmployeeID: e.ID, Code: e.Code, Name: e.Name, Position: e.Position, Team: e.Team, Bank: e.BankName, Account: e.BankAccount, Month: m, Sheet: sheet, Earnings: []SlipLine{}, Cuts: []SlipLine{}, Commission: earned}
	if earned == nil {
		s.Commission = []Earned{}
	}
	free := int64(0)
	earn := func(key, label, detail string, amount float64) int64 {
		n := kernel.Round(amount)
		if n != 0 {
			s.Earnings = append(s.Earnings, SlipLine{key, label, detail, n})
			s.Gross += n
		}
		return n
	}
	cut := func(key, label, detail string, amount int64) {
		if amount != 0 {
			s.Cuts = append(s.Cuts, SlipLine{key, label, detail, amount})
			s.Net -= amount
		}
	}
	if terms != nil {
		s.Kind, s.Base = terms.Kind, terms.Base
		s.wages(law, terms, earn, &free)
		for _, a := range terms.Allowances {
			amount, detail := float64(a.Amount), ""
			if a.PerDay {
				amount, detail = amount*float64(sheet.Present), kernel.FormatVN(float64(sheet.Present))+" ngày"
			} else if n, all := employed(e, m), len(Days(m)); n < all {
				amount *= float64(n) / float64(all)
				detail = kernel.FormatVN(float64(n)) + "/" + kernel.FormatVN(float64(all)) + " ngày"
			}
			n := earn("allowance", a.Label, detail, amount)
			s.Extras += n
			if a.Exempt {
				free += n
			}
		}
	}
	for _, x := range earned {
		detail := kernel.FormatVN(x.Pct) + "% của " + kernel.FormatVN(float64(x.Figure))
		s.Commissions += earn("commission", x.Label, detail, float64(x.Amount))
	}
	for _, x := range extras {
		if x.Kind == Bonus {
			s.Extras += earn("bonus", x.Label, "", float64(x.Amount))
		}
	}
	s.Net = s.Gross

	// Nobody is insured for a month with 14 or more unpaid days of work.
	if e.Insured && sheet.Standard-sheet.Paid() < 14 {
		wage := min(e.InsuranceSalary, law.InsuranceCap)
		s.Insurance = kernel.Round(float64(wage)*(law.SocialPct+law.HealthPct)/100 + float64(min(e.InsuranceSalary, law.JobCap))*law.JobPct/100)
		s.Employer = kernel.Round(float64(wage) * law.EmployerPct / 100)
		cut("insurance", "Bảo hiểm bắt buộc", kernel.FormatVN(law.SocialPct+law.HealthPct+law.JobPct)+"% của "+kernel.FormatVN(float64(e.InsuranceSalary)), s.Insurance)
	}
	income := s.Gross - free
	switch e.Tax {
	case Steps:
		s.Taxable = max(0, income-s.Insurance-law.SelfRelief-int64(e.Dependents)*law.DependentRelief)
		s.Tax = IncomeTax(s.Taxable)
		cut("tax", "Thuế thu nhập cá nhân", "thu nhập tính thuế "+kernel.FormatVN(float64(s.Taxable)), s.Tax)
	case Flat:
		if income >= law.FlatFrom {
			s.Taxable = income
			s.Tax = kernel.Round(float64(income) * law.FlatPct / 100)
			cut("tax", "Thuế thu nhập cá nhân", kernel.FormatVN(law.FlatPct)+"% của "+kernel.FormatVN(float64(income)), s.Tax)
		}
	}
	for _, kind := range []ExtraKind{Cut, Advance} {
		for _, x := range extras {
			if x.Kind == kind {
				cut(string(kind), x.Label, "", x.Amount)
				if kind == Advance {
					s.Advances += x.Amount
				}
			}
		}
	}
	return s
}

// wages turns days and hours into money. Overtime, and work on days off, is free of tax.
func (s *Slip) wages(law Law, t *Terms, earn func(key, label, detail string, amount float64) int64, free *int64) {
	x := s.Sheet
	var perDay, perHour float64
	add := func(n int64) { s.Wage += n }
	switch t.Kind {
	case Monthly:
		perDay = float64(t.Base) / x.Standard
		perHour = perDay / law.DayHours
		add(earn("wage", "Lương theo công", days(x.Paid())+" trên "+kernel.FormatVN(x.Standard), perDay*x.Paid()))
	case Daily:
		perDay = float64(t.Base)
		perHour = perDay / law.DayHours
		add(earn("wage", "Lương theo ngày", days(x.Paid()), perDay*x.Paid()))
	case Hourly:
		perHour = float64(t.Base)
		minutes := x.Minutes + int(math.Round(x.LeavePaid*law.DayHours*60))
		add(earn("wage", "Lương theo giờ", hours(minutes), perHour*float64(minutes)/60))
	}
	extra := func(key, label, detail string, amount float64) {
		n := earn(key, label, detail, amount)
		add(n)
		*free += n
	}
	pct := func(p float64) string { return ", " + kernel.FormatVN(p) + "%" }
	if t.Kind == Hourly {
		extra("rest", "Làm ngày nghỉ", hours(x.RestMinutes)+pct(law.RestPct), perHour*float64(x.RestMinutes)/60*law.RestPct/100)
		extra("holiday", "Làm ngày lễ", hours(x.HolidayMinutes)+pct(law.HolidayPct), perHour*float64(x.HolidayMinutes)/60*law.HolidayPct/100)
	} else {
		extra("rest", "Làm ngày nghỉ", days(x.RestWorked)+pct(law.RestPct), perDay*x.RestWorked*law.RestPct/100)
		extra("holiday", "Làm ngày lễ", days(x.HolidayWorked)+pct(law.HolidayPct), perDay*x.HolidayWorked*law.HolidayPct/100)
	}
	extra("overtime", "Tăng ca", hours(x.Overtime)+pct(law.OvertimePct), perHour*float64(x.Overtime)/60*law.OvertimePct/100)
	extra("overtime", "Tăng ca ngày nghỉ", hours(x.RestOvertime)+pct(law.RestPct), perHour*float64(x.RestOvertime)/60*law.RestPct/100)
	extra("overtime", "Tăng ca ngày lễ", hours(x.HolidayOvertime)+pct(law.HolidayPct), perHour*float64(x.HolidayOvertime)/60*law.HolidayPct/100)
}

// employed is how many days of a month somebody worked here.
func employed(e Employee, month string) int {
	from, to := max(e.StartDay, month+"-01"), LastDay(month)
	if e.EndDay != "" {
		to = min(to, e.EndDay)
	}
	return max(0, kernel.DaysBetween(from, to)+1)
}
