package domain

import (
	"testing"

	"flintsoftware.vn/flint-nhan-su/internal/kernel"
)

var vn = kernel.Clock{OffsetMinutes: 420}
var rules = Rules{DayHours: 8, Grace: 5, OvertimeFrom: 30}

// law is what holds from the middle of 2026.
var law = Law{SocialPct: 8, HealthPct: 1.5, JobPct: 1, EmployerPct: 21.5, InsuranceCap: 50_600_000, JobCap: 114_000_000, SelfRelief: 15_500_000, DependentRelief: 6_200_000,
	FlatPct: 10, FlatFrom: 5_000_000, OvertimePct: 150, RestPct: 200, HolidayPct: 300, DayHours: 8}

func same[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("%s: got %v, want %v", what, got, want)
	}
}
func at(day, hour string) string { return vn.At(day, hour+":00") }

func TestCountingTime(t *testing.T) {
	day := &Shift{ID: "d", Name: "Ca ngày", Start: "08:00", End: "17:00", Rest: 60, Credit: 1}
	night := &Shift{ID: "n", Name: "Ca đêm", Start: "22:00", End: "06:00", Rest: 0, Credit: 1}
	for _, c := range []struct {
		name                          string
		shift                         *Shift
		in, out                       string
		overtime                      int
		half                          bool
		credit                        float64
		late, early, minutes, offered int
		open                          bool
	}{
		{"on time", day, at("2026-12-01", "07:55"), at("2026-12-01", "17:03"), 0, false, 1, 0, 0, 480, 0, false},
		{"within the grace", day, at("2026-12-01", "08:05"), at("2026-12-01", "16:55"), 0, false, 1, 0, 0, 480, 0, false},
		{"late", day, at("2026-12-01", "08:24"), at("2026-12-01", "17:00"), 0, false, .95, 24, 0, 456, 0, false},
		{"left early", day, at("2026-12-01", "08:00"), at("2026-12-01", "15:00"), 0, false, .75, 0, 120, 360, 0, false},
		{"stayed on", day, at("2026-12-01", "08:00"), at("2026-12-01", "18:30"), 0, false, 1, 0, 0, 480, 90, false},
		{"overtime agreed", day, at("2026-12-01", "08:00"), at("2026-12-01", "18:30"), 90, false, 1, 0, 0, 480, 0, false},
		{"still here", day, at("2026-12-01", "08:00"), "", 0, false, 0, 0, 0, 0, 0, true},
		{"a night", night, at("2026-12-01", "21:58"), at("2026-12-02", "06:01"), 0, false, 1, 0, 0, 480, 0, false},
		{"half a day off", day, at("2026-12-01", "13:00"), at("2026-12-01", "17:00"), 0, true, .5, 0, 0, 240, 0, false},
		{"no shift", nil, at("2026-12-01", "09:00"), at("2026-12-01", "13:00"), 0, false, .5, 0, 0, 240, 0, false},
	} {
		r := TimeRecord{Day: "2026-12-01", InAt: c.in, OutAt: c.out, Overtime: c.overtime}
		got := r.Count(c.shift, rules, vn, c.half)
		same(t, c.name, got, Tally{c.late, c.early, c.minutes, c.credit, c.offered, c.open})
	}
	three := .5
	r := TimeRecord{Day: "2026-12-01", InAt: at("2026-12-01", "08:00"), Credit: &three}
	same(t, "set by hand", r.Count(day, rules, vn, false), Tally{0, 0, 240, .5, 0, false})
}

func TestNearestShift(t *testing.T) {
	morning, evening, night := Shift{ID: "m", Start: "08:00", End: "12:00"}, Shift{ID: "e", Start: "13:00", End: "17:00"}, Shift{ID: "n", Start: "22:00", End: "06:00"}
	for now, want := range map[string]string{"07:40": "m", "09:10": "m", "11:50": "e", "12:30": "e", "16:00": "e", "02:00": "", "20:00": ""} {
		s, _ := Nearest(Minutes(now), []Shift{morning, evening}, nil)
		got := ""
		if s != nil {
			got = s.ID
		}
		same(t, now, got, want)
	}
	s, yesterday := Nearest(Minutes("00:20"), []Shift{morning}, []Shift{night})
	same(t, "a night shift from the day before", s.ID+map[bool]string{true: "+"}[yesterday], "n+")
	a, b := Clash([]Shift{morning, evening})
	same(t, "one after the other", a == nil && b == nil, true)
	a, _ = Clash([]Shift{evening, {ID: "x", Start: "16:00", End: "20:00"}})
	same(t, "on top of each other", a != nil, true)
}

func TestMonthSheet(t *testing.T) {
	shift := Shift{ID: "d", Start: "08:00", End: "17:00", Rest: 60, Credit: 1}
	m := Month{Month: "2027-01", Until: "2027-01-31", Now: at("2027-02-01", "10:00"), Shifts: map[string]Shift{"d": shift}, Rules: rules, Clock: vn,
		Calendar: Calendar{RestDays: []int{0}, Holidays: map[string]string{"2027-01-01": "Tết Dương lịch"}}}
	same(t, "January 2027 has five Sundays", m.StandardDays(), 26)
	f := Facts{Employee: Employee{StartDay: "2026-01-01"}, Roster: map[string][]string{}, Leaves: []Leave{
		{Kind: Annual, Part: WholeDay, FromDay: "2027-01-02", ToDay: "2027-01-04"}, // over a Sunday
		{Kind: Unpaid, Part: WholeDay, FromDay: "2027-01-05", ToDay: "2027-01-05"}, {Kind: Annual, Part: Morning, FromDay: "2027-01-06", ToDay: "2027-01-06"}}}
	work := func(day, in, out string) {
		f.Records = append(f.Records, TimeRecord{Day: day, ShiftID: "d", InAt: at(day, in), OutAt: at(day, out)})
	}
	work("2027-01-01", "08:00", "17:00") // a holiday
	work("2027-01-06", "13:00", "17:00") // the other half
	work("2027-01-07", "08:30", "17:00")
	work("2027-01-10", "08:00", "17:00") // a Sunday
	f.Roster["2027-01-08"] = []string{"d"}
	sum, days := m.Sheet(f)
	same(t, "days", len(days), 31)
	same(t, "worked", sum.Worked, 1.44)
	same(t, "leave", sum.LeavePaid, 2.5)
	same(t, "unpaid", sum.LeaveUnpaid, 1)
	same(t, "holidays", sum.Holidays, 1)
	same(t, "work on a holiday", sum.HolidayWorked, 1)
	same(t, "work on a Sunday", sum.RestWorked, 1)
	same(t, "paid days", sum.Paid(), 4.94)
	same(t, "absent", sum.Absent, 1)
	same(t, "late", sum.LateMinutes, 30)
	m.Until, m.Now = "2027-01-08", at("2027-01-08", "12:00")
	sum, _ = m.Sheet(f)
	same(t, "nobody is absent before the shift is over", sum.Absent, 0)
}

func TestCommission(t *testing.T) {
	flat := Rule{Tiers: []Tier{{0, 1}, {100, 2}, {200, 3}}}
	steps := flat
	steps.Stepwise = true
	for figure, want := range map[int64][2]int64{0: {0, 0}, 50: {1, 1}, 1000: {30, 27}, 10_000: {300, 297}, -1000: {-10, -10}} {
		a, _ := flat.Pay(figure)
		b, _ := steps.Pay(figure)
		same(t, "the whole figure", a, want[0])
		same(t, "step by step", b, want[1])
	}
	late := Rule{Tiers: []Tier{{100, 5}}}
	n, pct := late.Pay(99)
	same(t, "below the first step", n == 0 && pct == 0 && late.Next(99).From == 100, true)
	wrong := Rule{Tiers: []Tier{{100, 5}, {100, 6}}}
	same(t, "two steps at one figure", wrong.Check() != nil, true)
}

// The brackets are those of article 9 of the law, written out by hand.
func TestIncomeTax(t *testing.T) {
	for income, want := range map[int64]int64{-5: 0, 0: 0, 10_000_000: 500_000, 30_000_000: 2_500_000, 60_000_000: 8_500_000, 100_000_000: 20_500_000, 120_000_000: 27_500_000} {
		same(t, "tax", IncomeTax(income), want)
	}
}

func TestSlips(t *testing.T) {
	full := Sheet{Standard: 26, Worked: 24, LeavePaid: 1, Holidays: 1, Overtime: 120, HolidayWorked: 1, Present: 25}
	e := Employee{StartDay: "2020-01-01", Insured: true, InsuranceSalary: 10_000_000, Tax: Steps, Dependents: 1}
	terms := &Terms{Kind: Monthly, Base: 26_000_000, Allowances: []Allowance{{"Ăn trưa", 30_000, true, true}, {"Trách nhiệm", 2_000_000, false, false}}}
	s := law.Slip(e, terms, "2027-01", full, []Earned{{Label: "Doanh số", Figure: 100_000_000, Pct: 5, Amount: 5_000_000}},
		[]Extra{{Kind: Bonus, Label: "Thưởng", Amount: 1_000_000}, {Kind: Advance, Label: "Tạm ứng", Amount: 3_000_000}, {Kind: Cut, Label: "Khác", Amount: 100_000}})
	same(t, "wage with overtime and a holiday", s.Wage, 26_000_000+375_000+3_000_000)
	same(t, "allowances and bonus", s.Extras, 750_000+2_000_000+1_000_000)
	same(t, "gross", s.Gross, 38_125_000)
	same(t, "insurance", s.Insurance, 1_050_000)
	same(t, "employer", s.Employer, 2_150_000)
	same(t, "taxable", s.Taxable, 38_125_000-375_000-3_000_000-750_000-1_050_000-15_500_000-6_200_000)
	same(t, "tax", s.Tax, 625_000)
	same(t, "net", s.Net, 38_125_000-1_050_000-625_000-3_100_000)

	e.Dependents, e.InsuranceSalary = 0, 200_000_000
	s = law.Slip(e, terms, "2027-01", full, nil, nil)
	same(t, "insurance stops at the caps", s.Insurance, kernel.Round(50_600_000*.095+114_000_000*.01))
	half := full
	half.Worked, half.LeavePaid, half.Holidays = 12, 0, 0
	same(t, "14 days without pay", law.Slip(e, terms, "2027-01", half, nil, nil).Insurance, 0)

	young := Employee{StartDay: "2027-01-17", Tax: Flat}
	s = law.Slip(young, &Terms{Kind: Daily, Base: 300_000, Allowances: []Allowance{{"Xăng xe", 310_000, false, false}}}, "2027-01", Sheet{Standard: 26, Worked: 12}, nil, nil)
	same(t, "by the day, half a month of allowance", s.Gross, 3_600_000+150_000)
	same(t, "too little for the flat tax", s.Tax, 0)
	s = law.Slip(young, &Terms{Kind: Hourly, Base: 50_000}, "2027-01", Sheet{Standard: 26, Minutes: 6000, RestMinutes: 60, Overtime: 60}, nil, nil)
	same(t, "by the hour", s.Wage, 5_000_000+100_000+75_000)
	same(t, "flat tax on ordinary hours only", s.Tax, 500_000)
	same(t, "nothing agreed", law.Slip(young, nil, "2027-01", full, nil, nil).Net, 0)
}

func TestLeaveEntitlement(t *testing.T) {
	e := Employee{StartDay: "2026-07-10", LeaveDays: 12}
	same(t, "from July on", e.Entitled("2026"), 6)
	same(t, "a full year", e.Entitled("2027"), 12)
	same(t, "before", e.Entitled("2025"), 0)
	e.EndDay = "2027-03-31"
	same(t, "until March", e.Entitled("2027"), 3)
}
