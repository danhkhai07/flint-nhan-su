package suite

import (
	"context"
	"fmt"
	"slices"
	"time"

	people "flintsoftware.vn/flint-nhan-su/internal/hr/app"
	"flintsoftware.vn/flint-nhan-su/internal/hr/domain"
	"flintsoftware.vn/flint-nhan-su/internal/kernel"
	"flintsoftware.vn/flint-nhan-su/internal/platform/config"
	"flintsoftware.vn/flint-nhan-su/internal/platform/database"
)

// hrSeed is the part "hr" of the sample data. Shifts and plans go by a key, people by the name they sign in with or by
// their code. Time is made up from the week each person works, back to the start of the month before last.
type hrSeed struct {
	Shifts []struct {
		Key string `json:"key"`
		people.StaffShiftInput
	} `json:"shifts"`
	Plans []struct {
		Key string `json:"key"`
		people.CommissionPlanInput
	} `json:"plans"`
	People []struct {
		people.EmployeeInput
		User    string    `json:"user"`
		Plan    string    `json:"plan"`
		Since   int       `json:"since"`   // days ago
		Ending  int       `json:"ending"`  // contract, days from now
		Week    [7]string `json:"week"`    // the shift of each day, Sunday first
		Figures [3]int64  `json:"figures"` // this month so far, last month, the one before
		Missing bool      `json:"missing"` // has not come today
		Forgot  bool      `json:"forgot"`  // to clock out yesterday
	} `json:"people"`
	Leaves []struct {
		Code   string            `json:"code"`
		In     int               `json:"in"` // days from now
		Days   int               `json:"days"`
		Kind   domain.LeaveKind  `json:"kind"`
		Part   domain.LeavePart  `json:"part"`
		State  domain.LeaveState `json:"state"`
		Reason string            `json:"reason"`
	} `json:"leaves"`
	Extras []struct {
		MonthsAgo int      `json:"monthsAgo"`
		Codes     []string `json:"codes"`
		people.ExtraInput
	} `json:"extras"`
}

func (data hrSeed) load(ctx context.Context, h *HR) error {
	clock, real := h.Config.Get().Clock(), time.Now()
	if h.Now != nil {
		real = h.Now()
	}
	now := kernel.Stamp(real)
	today := clock.Day(now)
	month := today[:7]
	first := kernel.AddMonths(month, -2) + "-01"
	shifts, plans, codes, users := map[string]domain.Shift{}, map[string]string{"": ""}, map[string]string{}, map[string]string{"": ""}
	accounts, err := database.All[struct {
		ID       string `json:"id"`
		Username string `json:"username"`
	}](ctx, h.suite.DB, "SELECT id,username FROM users")
	if err != nil {
		return err
	}
	for _, u := range accounts {
		users[u.Username] = u.ID
	}
	for _, x := range data.Shifts {
		id, err := h.SaveShift(ctx, "", x.StaffShiftInput)
		if err != nil {
			return err
		}
		shifts[x.Key] = domain.Shift{ID: id, Start: x.Start, End: x.End}
	}
	for _, x := range data.Plans {
		if plans[x.Key], err = h.SavePlan(ctx, "", x.CommissionPlanInput); err != nil {
			return err
		}
	}
	for i, x := range data.People {
		in := x.EmployeeInput
		in.UserID, in.PlanID, in.StartDay = users[x.User], plans[x.Plan], kernel.AddDays(today, -x.Since)
		if x.Ending > 0 {
			in.ContractEnd = kernel.AddDays(today, x.Ending)
		}
		id, err := h.SaveEmployee(ctx, "", in)
		if err != nil {
			return fmt.Errorf("sample employee %s: %w", in.Name, err)
		}
		codes[in.Code] = id
		for ago, amount := range x.Figures {
			if m := kernel.AddMonths(month, -ago); amount > 0 {
				if ago == 0 { // grows as the month goes on
					amount = kernel.Round(float64(amount)*float64(kernel.DaysBetween(month+"-01", today)+1)/30/1e5) * 1e5
				}
				if err := h.SetFigure(ctx, m, id, amount); err != nil {
					return err
				}
			}
		}
		away := map[string]bool{}
		for _, l := range data.Leaves {
			if l.Code == in.Code && l.State == domain.Granted && l.Part == "" {
				for d := range max(1, l.Days) {
					away[kernel.AddDays(today, l.In+d)] = true
				}
			}
		}
		for day := max(first, in.StartDay); day <= kernel.AddDays(today, 13); day = kernel.AddDays(day, 1) {
			weekday, _ := time.Parse("2006-01-02", day)
			shift, works := shifts[x.Week[weekday.Weekday()]]
			if !works || h.holiday(day) {
				continue
			}
			if err := h.SetRoster(ctx, id, day, []string{shift.ID}); err != nil {
				return err
			}
			if away[day] || day > today || day == today && x.Missing {
				continue
			}
			r := madeUp(i, day, shift, clock)
			if r.InAt > now {
				continue
			}
			if day == kernel.AddDays(today, -1) && x.Forgot || r.OutAt > now {
				r.OutAt, r.Overtime = "", 0
			}
			r.EmployeeID = id
			if kernel.DaysBetween(day, today) < 3 { // nobody has looked at it yet
				r.Overtime = 0
			}
			if err := h.Store.SaveRecord(ctx, r, true); err != nil {
				return err
			}
		}
	}
	for _, l := range data.Leaves {
		from := kernel.AddDays(today, l.In)
		row := domain.Leave{ID: kernel.NewID(), EmployeeID: codes[l.Code], Kind: l.Kind, Part: domain.WholeDay, FromDay: from, ToDay: kernel.AddDays(from, max(1, l.Days)-1), Reason: l.Reason, State: l.State,
			CreatedAt: min(now, clock.At(kernel.AddDays(from, -4), "19:20:00"))}
		if l.Part != "" {
			row.Part = l.Part
		}
		if l.State != domain.Asked {
			row.AnsweredBy = "Hoàng Lan"
		}
		if err := h.Store.SaveLeave(ctx, row, true); err != nil {
			return err
		}
	}
	for _, x := range data.Extras {
		in := x.ExtraInput
		in.Month = kernel.AddMonths(month, -x.MonthsAgo)
		in.Day = min(today, in.Month+"-20")
		for _, code := range x.Codes {
			in.EmployeeIDs = append(in.EmployeeIDs, codes[code])
		}
		if err := h.AddExtras(ctx, in); err != nil {
			return err
		}
	}
	if len(data.People) == 0 { // another module has sample data, this one starts empty
		return nil
	}
	return data.settle(ctx, h, month, today)
}

// settle closes the months that are over: early in a month the last one is still to be done, as in a real shop.
func (data hrSeed) settle(ctx context.Context, h *HR, month, today string) error {
	then := *h.Service
	for ago := 2; ago > 0; ago-- {
		m := kernel.AddMonths(month, -ago)
		if ago == 1 && today[8:] < "03" {
			break
		}
		at, _ := time.Parse(time.RFC3339, h.Config.Get().Clock().At(kernel.AddMonths(m, 1)+"-02", "10:15:00"))
		then.Now = func() time.Time { return at }
		if err := then.CloseMonth(ctx, m); err != nil {
			return err
		}
		if ago == 1 && today[8:] < "06" {
			break
		}
		slips, err := h.Kept(ctx, m, "")
		if err != nil {
			return err
		}
		at = at.AddDate(0, 0, 3)
		for _, k := range slips {
			if err := h.SetPaid(ctx, m, k.Slip.EmployeeID, kernel.Stamp(at), "Chuyển khoản"); err != nil {
				return err
			}
		}
	}
	return nil
}

func (h *HR) holiday(day string) bool {
	return slices.ContainsFunc(h.Config.Get().HR.Holidays, func(x config.Holiday) bool { return x.Day == day })
}

// madeUp is a believable time for a person on a day: mostly on time, now and then late or staying on. It is the same
// every time the sample data is loaded on a day.
func madeUp(person int, day string, shift domain.Shift, clock kernel.Clock) domain.TimeRecord {
	n := kernel.DaysBetween("2024-01-01", day)
	luck := (n*7919 + person*104729 + n*person*31) % 97
	from, to := shift.Span()
	in, out, over := from-9+luck%11, to+1+luck%9, 0
	switch {
	case luck%17 == 3:
		in = from + 11 + luck%23
	case luck%13 == 5:
		over = 45 + luck%4*15
		out = to + over + 2
	}
	at := func(minute int) string {
		d := day
		if minute >= 1440 {
			d = kernel.AddDays(day, 1)
		}
		return clock.At(d, fmt.Sprintf("%s:%02d", domain.ClockText(minute), luck%60))
	}
	return domain.TimeRecord{ID: kernel.NewID(), Day: day, ShiftID: shift.ID, InAt: at(in), OutAt: at(out), Overtime: over, Source: domain.Self}
}
