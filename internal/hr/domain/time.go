package domain

import (
	"fmt"
	"math"
	"slices"
	"time"

	"flintsoftware.vn/flint-nhan-su/internal/kernel"
)

// Shift is a working time that comes back (ca làm). One that ends at or before its start goes on into the next day.
type Shift struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Start  string  `json:"start"` // 08:00
	End    string  `json:"end"`
	Rest   int     `json:"rest"`   // minutes of break that are not paid
	Credit float64 `json:"credit"` // days of work it counts for
	Active bool    `json:"active"`
}

// Minutes reads a time of day such as 08:30. Anything else is -1.
func Minutes(clock string) int {
	t, err := time.Parse("15:04", clock)
	if err != nil {
		return -1
	}
	return t.Hour()*60 + t.Minute()
}

// ClockText writes minutes of a day as 08:30.
func ClockText(minutes int) string {
	minutes = ((minutes % 1440) + 1440) % 1440
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}

// Span is when the shift begins and ends, in minutes from the start of its day.
func (s Shift) Span() (from, to int) {
	from, to = Minutes(s.Start), Minutes(s.End)
	if to <= from {
		to += 1440
	}
	return from, to
}

// Length is how many minutes of it are work.
func (s Shift) Length() int { from, to := s.Span(); return max(0, to-from-s.Rest) }

// Check refuses a shift that cannot be worked.
func (s Shift) Check() error {
	switch {
	case Minutes(s.Start) < 0 || Minutes(s.End) < 0:
		return kernel.Invalid("Nhập giờ bắt đầu và giờ kết thúc của ca.")
	case s.Rest < 0 || s.Length() < 30:
		return kernel.Invalid("Giờ nghỉ giữa ca dài hơn giờ làm.")
	case !(s.Credit > 0 && s.Credit <= 3):
		return kernel.Invalid("Ca tính từ 0,25 đến 3 công.")
	}
	return nil
}

// Clash returns two shifts of one day that lie on top of each other.
func Clash(shifts []Shift) (a, b *Shift) {
	for i := range shifts {
		for j := i + 1; j < len(shifts); j++ {
			af, at := shifts[i].Span()
			bf, bt := shifts[j].Span()
			if af < bt && bf < at {
				return &shifts[i], &shifts[j]
			}
		}
	}
	return nil, nil
}

// Source is how a record came about.
type Source string

const (
	Self    Source = "self"
	Manager Source = "manager"
)

var Sources = []Source{Self, Manager}

// TimeRecord is the time one person was here (chấm công): once for each shift of a day.
type TimeRecord struct {
	ID         string   `json:"id"`
	EmployeeID string   `json:"employee_id"`
	Day        string   `json:"day"`
	ShiftID    string   `json:"shift_id"` // empty for work outside the roster
	InAt       string   `json:"in_at"`
	OutAt      string   `json:"out_at"`   // empty while they are here
	Overtime   int      `json:"overtime"` // minutes that a manager agreed to
	Credit     *float64 `json:"credit"`   // set by hand, wins over what the times come to
	Source     Source   `json:"source"`
	Note       string   `json:"note"`
}

// Tally is what a record comes to.
type Tally struct {
	Late      int     `json:"late"`    // minutes
	Early     int     `json:"early"`   // minutes
	Minutes   int     `json:"minutes"` // of paid work, without overtime
	Credit    float64 `json:"credit"`
	OfferedOT int     `json:"offered_overtime"` // stayed on for so long, nobody agreed yet
	Open      bool    `json:"open"`             // no time of leaving
}

// Rules are the parts of the settings that decide how time is counted.
type Rules struct {
	DayHours     float64 // hours of one full day of work
	Grace        int     // minutes late or early that are overlooked
	OvertimeFrom int     // staying on for less than this is no overtime
}

func between(from, to string) int {
	a, err := time.Parse(time.RFC3339, from)
	b, err2 := time.Parse(time.RFC3339, to)
	if err != nil || err2 != nil {
		return 0
	}
	return int(math.Floor(b.Sub(a).Minutes()))
}

// Count works out one record. With half a day off nobody is late for the other half.
func (r TimeRecord) Count(shift *Shift, rules Rules, clock kernel.Clock, halfOff bool) Tally {
	t := Tally{Open: r.OutAt == ""}
	full := rules.DayHours * 60
	if shift == nil {
		if !t.Open {
			t.Minutes = max(0, between(r.InAt, r.OutAt)-r.Overtime)
			t.Credit = round2(math.Min(1, float64(t.Minutes)/full))
			if extra := t.Minutes - int(full); extra >= max(1, rules.OvertimeFrom) && r.Overtime == 0 {
				t.OfferedOT = extra
			}
			t.Minutes = min(t.Minutes, int(full))
		}
	} else {
		from, to := shift.Span()
		in := between(clock.Start(r.Day), r.InAt)
		if t.Late = max(0, in-from); t.Late <= rules.Grace {
			t.Late = 0
		}
		if !t.Open {
			out := between(clock.Start(r.Day), r.OutAt)
			if t.Early = max(0, to-out); t.Early <= rules.Grace {
				t.Early = 0
			}
			if extra := out - to; extra >= max(1, rules.OvertimeFrom) && r.Overtime == 0 {
				t.OfferedOT = extra
			}
			length := shift.Length()
			t.Minutes = max(0, length-t.Late-t.Early)
			if halfOff { // the other half is what they owe, whichever it is
				if t.Minutes = max(0, min(length/2, min(out, to)-max(in, from))); length/2-t.Minutes <= rules.Grace {
					t.Minutes = length / 2
				}
			}
			t.Credit = round2(shift.Credit * float64(t.Minutes) / float64(length))
		}
		if halfOff {
			t.Late, t.Early = 0, 0
		}
	}
	if r.Credit != nil {
		t.Credit = *r.Credit
		t.Minutes = int(math.Round(*r.Credit * full))
		if shift != nil {
			t.Minutes = int(math.Round(*r.Credit / shift.Credit * float64(shift.Length())))
		}
		t.Open = false
	}
	return t
}

// Nearest finds the shift somebody means when they come in: one that has begun or begins soon, on this day or, for a
// night shift, on the day before. now is in minutes from the start of today.
func Nearest(now int, today, before []Shift) (shift *Shift, yesterday bool) {
	best := math.MaxInt
	look := func(list []Shift, shift24 int, old bool) {
		for i := range list {
			from, to := list[i].Span()
			from, to = from-shift24, to-shift24
			if now < from-240 || now >= to {
				continue
			}
			away := from - now
			if away < 0 {
				away = -away
			}
			if away < best {
				best, shift, yesterday = away, &list[i], old
			}
		}
	}
	look(today, 0, false)
	look(before, 1440, true)
	return shift, yesterday
}

// ---------- leave ----------

type LeaveKind string

const (
	Annual   LeaveKind = "annual"
	Personal LeaveKind = "personal" // a wedding or a death in the family, paid by law
	Sick     LeaveKind = "sick"     // paid by the social insurance
	Unpaid   LeaveKind = "unpaid"
)

type LeavePart string

const (
	WholeDay  LeavePart = "day"
	Morning   LeavePart = "morning"
	Afternoon LeavePart = "afternoon"
)

type LeaveState string

const (
	Asked   LeaveState = "asked"
	Granted LeaveState = "granted"
	Refused LeaveState = "refused"
)

var (
	LeaveKinds  = []LeaveKind{Annual, Personal, Sick, Unpaid}
	LeaveParts  = []LeavePart{WholeDay, Morning, Afternoon}
	LeaveStates = []LeaveState{Asked, Granted, Refused}
)

func (k LeaveKind) Paid() bool { return k == Annual || k == Personal }

// Leave is time off that somebody asks for. Half a day off is always a single day.
type Leave struct {
	ID         string     `json:"id"`
	EmployeeID string     `json:"employee_id"`
	Kind       LeaveKind  `json:"kind"`
	Part       LeavePart  `json:"part"`
	FromDay    string     `json:"from_day"`
	ToDay      string     `json:"to_day"`
	Reason     string     `json:"reason"`
	State      LeaveState `json:"state"`
	Answer     string     `json:"answer"`
	AnsweredBy string     `json:"answered_by"`
	CreatedAt  string     `json:"created_at"`
}

// Size is how much of a day is taken.
func (l Leave) Size() float64 {
	if l.Part == WholeDay {
		return 1
	}
	return .5
}
func (l Leave) Covers(day string) bool { return l.FromDay <= day && day <= l.ToDay }

// ---------- calendar ----------

// Calendar knows the days the shop is closed.
type Calendar struct {
	RestDays []int             // of the week, Sunday is 0
	Holidays map[string]string // day and name
}

func (c Calendar) Rests(day string) bool {
	t, _ := time.Parse("2006-01-02", day)
	return slices.Contains(c.RestDays, int(t.Weekday()))
}

// Counted are the days of leave that are taken from the days of work.
func (c Calendar) Counted(l Leave, from, to string) (days float64) {
	for d := max(l.FromDay, from); d <= min(l.ToDay, to); d = kernel.AddDays(d, 1) {
		if !c.Rests(d) && c.Holidays[d] == "" {
			days += l.Size()
		}
	}
	return days
}

// Entitled is how many paid days off somebody has in a year: the full number, or a part for a year not worked in full.
func (e Employee) Entitled(year string) float64 {
	from, to := max(e.StartDay, year+"-01-01"), year+"-12-31"
	if e.EndDay != "" {
		to = min(to, e.EndDay)
	}
	if from > to {
		return 0
	}
	months := 0
	for m := from[:7]; m <= to[:7]; m = kernel.AddMonths(m, 1) {
		first, last := max(from, m+"-01"), min(to, LastDay(m))
		if kernel.DaysBetween(first, last)+1 >= 15 { // half a month counts
			months++
		}
	}
	return math.Round(e.LeaveDays*float64(months)/12*2) / 2
}
