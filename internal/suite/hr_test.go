package suite

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"flintsoftware.vn/flint-nhan-su/internal/kernel"
	"flintsoftware.vn/flint-nhan-su/internal/platform/router"
)

// The HR module, asked as an owner (chu), a manager who does not see pay
// (ql), an accountant (kt) and two who only see themselves (an, binh). The shop's clock is set by the tests.

type crew struct {
	*shop
	day, late string // shifts
	who       map[string]string
}

func (c *crew) at(day, hour string) {
	t, err := time.Parse(time.RFC3339, kernel.Clock{OffsetMinutes: 420}.At(day, hour+":00"))
	if err != nil {
		c.Fatal(err)
	}
	c.HR.Now = func() time.Time { return t }
}

// hire adds somebody with an account of the same name.
func (c *crew) hire(name string, over M) string {
	c.Helper()
	body := with(M{"name": name, "start_day": "2026-01-01", "leave_days": 12, "tax": "none", "user_id": c.ids[name], "terms": M{"kind": "month", "base": 13000000}}, over)
	c.who[name] = c.ok("chu", "POST", "/api/hr/employees", body)["id"].(string)
	return c.who[name]
}

func (c *crew) prepare() *crew {
	c.at("2027-03-10", "07:50") // a Wednesday
	c.day = c.ok("ql", "POST", "/api/hr/shifts", M{"name": "Ca ngày", "start": "08:00", "end": "17:00", "rest": 60})["id"].(string)
	c.late = c.ok("ql", "POST", "/api/hr/shifts", M{"name": "Ca đêm", "start": "22:00", "end": "06:00", "rest": 0})["id"].(string)
	return c
}

// crewed is an empty shop with nothing but staff.
func crewed(t *testing.T) *crew {
	t.Helper()
	s := &shop{T: t, Suite: openProduct(t, "nhan-su", memory(t), nil, nil), ids: map[string]string{}}
	s.people([][2]string{{"chu", "owner"}, {"ql", "manager"}, {"kt", "accountant"}, {"an", "staff"}, {"binh", "staff"}})
	return (&crew{shop: s, who: map[string]string{}}).prepare()
}

func (c *crew) roster(name, day string, shifts ...any) {
	c.Helper()
	c.ok("ql", "PUT", "/api/hr/roster", M{"changes": L{M{"employee_id": c.who[name], "day": day, "shifts": append(L{}, shifts...)}}})
}
func (c *crew) record(name, day, in, out string) M {
	c.Helper()
	return c.ok("ql", "POST", "/api/hr/attendance", M{"employee_id": c.who[name], "day": day, "shift_id": c.day, "in": in, "out": out})
}

// pay is a row of the payroll.
func (c *crew) pay(name, month string) M {
	c.Helper()
	for _, r := range c.list("kt", "/api/hr/payroll?month="+month) {
		if r.(M)["id"] == c.who[name] {
			return r.(M)
		}
	}
	c.Fatalf("%s is not on the payroll of %s", name, month)
	return nil
}

func TestAnEmptyShopStartsWithStaff(t *testing.T) {
	c := crewed(t)
	home := c.ok("chu", "GET", "/api/hr/overview", nil)
	c.same("nobody yet", home["unused"], true)
	for _, page := range []string{"employees", "roster", "attendance", "timesheet", "leaves", "payroll", "commission"} {
		if rows := c.list("chu", "/api/hr/"+page); rows == nil || len(rows) != 0 {
			t.Fatalf("%s of an empty shop: %v", page, rows)
		}
	}
	c.same("the account has nobody behind it", c.ok("an", "GET", "/api/hr/me", nil)["employee"], nil)
	c.no(400, "chưa gắn", "an", "POST", "/api/hr/me/punch", M{})
	c.hire("an", nil)
	c.same("first code", c.list("ql", "/api/hr/employees")[0].(M)["code"], "NV001")
	c.no(400, "nv001 đã dùng", "chu", "POST", "/api/hr/employees", M{"name": "Khác", "code": "nv001", "start_day": "2026-01-01"})
	c.no(400, "đang gắn", "chu", "POST", "/api/hr/employees", M{"name": "Khác", "user_id": c.ids["an"], "start_day": "2026-01-01"})
	c.ok("ql", "DELETE", "/api/hr/employees/"+c.who["an"], M{})
}

func TestPayIsSecret(t *testing.T) {
	c := crewed(t)
	an := c.hire("an", M{"bank_account": "123", "insured": true, "insurance_salary": 6000000})
	page := "/api/hr/employees/" + an
	for _, path := range []string{"payroll", "commission", "payroll.csv"} {
		c.no(403, "", "ql", "GET", "/api/hr/"+path, nil)
	}
	seen := c.ok("ql", "GET", page, nil)
	c.same("wage", seen["terms"], nil)
	c.same("wages", len(seen["all_terms"].(L)), 0)
	c.same("bank", seen["bank_account"], "")
	c.same("pay on the overview", c.ok("ql", "GET", "/api/hr/overview", nil)["pay"], nil)
	// a manager without the right changes the name and leaves the rest as it was, also the account that sees the payslips
	c.ok("ql", "PUT", page, M{"name": "An mới", "start_day": "2026-01-01", "user_id": c.ids["binh"], "bank_account": "999"})
	kept := c.ok("chu", "GET", page, nil)
	c.same("name", kept["name"], "An mới")
	c.same("bank", kept["bank_account"], "123")
	c.same("account", kept["user_id"], c.ids["an"])
	c.no(403, "", "ql", "POST", page+"/pay", M{"kind": "month", "base": 1})
	for _, path := range []string{"overview", "employees", "roster", "attendance", "timesheet", "leaves", "payroll"} {
		c.no(403, "", "an", "GET", "/api/hr/"+path, nil)
	}
	c.no(403, "", "an", "POST", "/api/hr/attendance", M{})
	for _, e := range c.ok("chu", "GET", "/api/audit", nil)["rows"].(L) {
		if text := marshal(t, e); strings.Contains(text, "13000000") || strings.Contains(text, "13.000.000") {
			t.Fatalf("the log tells a wage: %s", text)
		}
	}
}

func TestClockingIn(t *testing.T) {
	c := crewed(t)
	c.hire("an", nil)
	punch := func(who, day, hour string) M {
		c.Helper()
		c.at(day, hour)
		return c.ok(who, "POST", "/api/hr/me/punch", M{})
	}
	c.roster("an", "2027-03-10", c.day)
	in := punch("an", "2027-03-10", "08:12")
	c.same("in", in["in"], true)
	c.same("shift", in["shift"], "Ca ngày")
	c.same("late", in["late"], 12)
	c.at("2027-03-10", "08:13")
	c.no(400, "vừa chấm vào", "an", "POST", "/api/hr/me/punch", M{})
	c.same("on the board", c.list("ql", "/api/hr/attendance")[0].(M)["state"], "here")
	c.same("out", punch("an", "2027-03-10", "17:01")["in"], false)
	c.same("done", c.ok("an", "GET", "/api/hr/me", nil)["state"], "done")

	c.roster("an", "2027-03-11", c.late) // over midnight
	punch("an", "2027-03-11", "21:50")
	c.at("2027-03-12", "05:00")
	c.same("still here after midnight", c.ok("an", "GET", "/api/hr/me", nil)["state"], "here")
	c.same("out in the morning", punch("an", "2027-03-12", "06:02")["in"], false)
	days := c.list("ql", "/api/hr/timesheet?month=2027-03")[0].(M)["days"].(L)
	c.same("the night counts for the day it began", days[10].(M)["credit"], 1)
	c.same("nothing on the next", days[11].(M)["credit"], 0)

	c.ok("chu", "PUT", "/api/settings", M{"hr": M{"networks": L{"203.0.113.7", "2001:db8:1:2::1"}}})
	c.at("2027-03-12", "14:00")
	c.no(400, "mạng của cửa hàng", "an", "POST", "/api/hr/me/punch", M{})
	p, _ := c.Access.Find(context.Background(), c.ids["an"])
	for address, status := range map[string]int{"203.0.113.8": 400, "2001:db8:1:2:aaaa::9": 200} {
		if r := c.Answer(context.Background(), &router.Request{Method: "POST", Path: "/api/hr/me/punch", Address: address}, p); r.Status != status {
			t.Fatalf("from %s: %d %v", address, r.Status, r.Body)
		}
	}
	c.no(400, "", "chu", "PUT", "/api/settings", M{"hr": M{"networks": L{"nhà"}}})
	c.ok("chu", "PUT", "/api/settings", M{"hr": M{"selfPunch": false}})
	c.ok("chu", "PUT", "/api/settings", M{"layout": "top"})
	c.no(400, "", "chu", "PUT", "/api/settings", M{"layout": "grid"})
	c.no(403, "", "an", "PUT", "/api/settings", M{"layout": "side"})
	c.no(400, "Quản lý chấm công", "an", "POST", "/api/hr/me/punch", M{})
}

func TestRosterAndTheBoard(t *testing.T) {
	c := crewed(t)
	c.hire("an", nil)
	c.hire("binh", nil)
	c.roster("an", "2027-03-08", c.day)
	c.roster("an", "2027-03-09", c.day)
	c.roster("binh", "2027-03-09", c.day)
	c.no(400, "trùng giờ", "ql", "PUT", "/api/hr/roster", M{"changes": L{M{"employee_id": c.who["an"], "day": "2027-03-10", "shifts": L{c.day, c.ok("ql", "POST", "/api/hr/shifts", M{"name": "Ca gãy", "start": "16:00", "end": "20:00"})["id"]}}}})
	c.same("copied", c.ok("ql", "POST", "/api/hr/roster/copy", M{"from": "2027-03-08", "to": "2027-03-15"})["count"], 3)
	c.same("copying twice adds nothing", c.ok("ql", "POST", "/api/hr/roster/copy", M{"from": "2027-03-08", "to": "2027-03-15"})["count"], 0)
	week := c.ok("ql", "GET", "/api/hr/roster?day=2027-03-17", nil)
	c.same("a week begins on Monday", week["from"], "2027-03-15")

	board := c.ok("ql", "GET", "/api/hr/attendance?day=2027-03-09", nil)
	c.same("did not come", board["rows"].(L)[0].(M)["state"], "missing")
	c.same("without a record", board["blank"], 2)
	c.record("an", "2027-03-09", "08:00", "17:00")
	c.no(400, "đã được chấm", "ql", "POST", "/api/hr/attendance", M{"employee_id": c.who["an"], "day": "2027-03-09", "shift_id": c.day, "in": "08:00"})
	c.no(400, "Chưa đến", "ql", "POST", "/api/hr/attendance", M{"employee_id": c.who["an"], "day": "2027-03-11", "in": "08:00"})
	c.same("the rest at once", c.ok("ql", "POST", "/api/hr/fill", M{"day": "2027-03-09"})["count"], 1)
	c.same("today's shift is not over", c.ok("ql", "POST", "/api/hr/fill", M{"day": "2027-03-10"})["count"], 0)

	// a shift that was worked keeps its times; the roster ahead takes the new ones
	fresh := c.ok("ql", "PUT", "/api/hr/shifts/"+c.day, M{"name": "Ca ngày", "start": "09:00", "end": "18:00", "rest": 60})["id"]
	c.same("another shift", fresh != c.day, true)
	c.same("yesterday", c.list("ql", "/api/hr/timesheet?month=2027-03")[0].(M)["sheet"].(M)["late_times"], 0)
	cell := c.list("ql", "/api/hr/roster?day=2027-03-15")[0].(M)["cells"].(L)[0].(M)
	c.same("next week", cell["shifts"], L{fresh})
}

func TestLeave(t *testing.T) {
	c := crewed(t)
	c.hire("an", M{"leave_days": 3})
	ask := M{"kind": "annual", "from_day": "2027-03-15", "to_day": "2027-03-16", "employee_id": "ignored"}
	id := c.ok("an", "POST", "/api/hr/me/leaves", ask)["id"].(string)
	c.no(400, "đã xin nghỉ", "an", "POST", "/api/hr/me/leaves", ask)
	c.no(400, "chưa gắn", "binh", "POST", "/api/hr/me/leaves", ask)
	c.no(404, "", "ql", "DELETE", "/api/hr/me/leaves/"+id, M{})
	c.same("waiting", len(c.ok("ql", "GET", "/api/hr/overview", nil)["asked"].(L)), 1)
	c.ok("ql", "POST", "/api/hr/leaves/"+id+"/answer", M{"granted": true})
	c.no(400, "Nhờ quản lý", "an", "DELETE", "/api/hr/me/leaves/"+id, M{})
	c.same("left", c.ok("an", "GET", "/api/hr/me", nil)["leave"].(M)["left"], 1)
	c.no(400, "còn 1 ngày phép", "an", "POST", "/api/hr/me/leaves", M{"kind": "annual", "from_day": "2027-03-22", "to_day": "2027-03-23"})
	c.ok("an", "POST", "/api/hr/me/leaves", M{"kind": "annual", "part": "morning", "from_day": "2027-03-22"})
	c.no(400, "vốn là ngày nghỉ", "an", "POST", "/api/hr/me/leaves", M{"kind": "annual", "from_day": "2027-04-30", "to_day": "2027-05-01"})
	c.ok("ql", "POST", "/api/hr/leaves", M{"employee_id": c.who["an"], "kind": "unpaid", "from_day": "2027-03-25"})
	c.no(400, "nghỉ việc", "ql", "DELETE", "/api/hr/employees/"+c.who["an"], M{})
}

func TestAMonthOfPay(t *testing.T) {
	c := crewed(t)
	plan := c.ok("kt", "POST", "/api/hr/plans", M{"name": "Bán", "rules": L{M{"label": "Doanh số", "basis": "typed", "tiers": L{M{"from": 0, "pct": 1}, M{"from": 1e8, "pct": 2}}}}})["id"]
	c.no(400, "tính trên số nào", "kt", "POST", "/api/hr/plans", M{"name": "Sai", "rules": L{M{"label": "x", "basis": "revenue", "tiers": L{M{"from": 0, "pct": 1}}}}})
	c.hire("an", M{"plan_id": plan})
	c.hire("binh", M{"start_day": "2027-02-01", "terms": M{"kind": "day", "base": 300000}})
	for _, day := range []string{"2027-02-01", "2027-02-02", "2027-02-03"} {
		c.record("an", day, "08:00", "17:00")
		c.record("binh", day, "08:00", "17:00")
	}
	r := c.record("an", "2027-02-10", "08:00", "")
	c.ok("kt", "PUT", "/api/hr/commission", M{"month": "2027-02", "employee_id": c.who["an"], "amount": 12e7})
	c.ok("kt", "POST", "/api/hr/extras", M{"month": "2027-02", "employee_ids": L{c.who["an"], c.who["binh"]}, "kind": "bonus", "amount": 200000})
	c.ok("kt", "POST", "/api/hr/extras", M{"month": "2027-02", "employee_ids": L{c.who["binh"]}, "kind": "advance", "amount": 5000000})

	an := c.pay("an", "2027-02") // three days and five holidays of Tết, out of 26
	c.same("wage", an["wage"], 4000000)
	c.same("commission", an["commissions"], 2400000)
	c.same("net", an["net"], 6600000)
	c.no(400, "thiếu giờ ra", "kt", "POST", "/api/hr/payroll/2027-02/close", M{})
	c.ok("ql", "PUT", "/api/hr/attendance/"+r["id"].(string), M{"shift_id": c.day, "in": "08:00", "out": "12:00"})
	c.no(400, "đang âm", "kt", "POST", "/api/hr/payroll/2027-02/close", M{})
	extra := c.pay("binh", "2027-02")["extra"].(L)
	for _, x := range extra {
		if x.(M)["kind"] == "advance" {
			c.ok("kt", "DELETE", "/api/hr/extras/"+x.(M)["id"].(string), M{})
		}
	}
	c.no(400, "Chốt lương tháng 03/2027 từ ngày 31/03", "kt", "POST", "/api/hr/payroll/2027-03/close", M{})
	c.no(400, "trước khi trả", "kt", "POST", "/api/hr/payroll/2027-02/pay", M{"employee_ids": L{c.who["an"]}})
	c.same("to be closed", c.ok("kt", "GET", "/api/hr/overview", nil)["to_close"], "2027-02")
	c.ok("kt", "POST", "/api/hr/payroll/2027-02/close", M{})

	net := c.pay("an", "2027-02")["net"]
	c.no(400, "đã chốt", "ql", "POST", "/api/hr/attendance", M{"employee_id": c.who["an"], "day": "2027-02-11", "in": "08:00", "out": "17:00"})
	c.no(400, "đã chốt", "kt", "POST", "/api/hr/extras", M{"month": "2027-02", "employee_ids": L{c.who["an"]}, "kind": "bonus", "amount": 1})
	c.no(400, "đã chốt", "kt", "PUT", "/api/hr/commission", M{"month": "2027-02", "employee_id": c.who["an"], "amount": 1})
	c.no(400, "đã chốt", "kt", "POST", "/api/hr/employees/"+c.who["an"]+"/pay", M{"from_month": "2027-02", "kind": "month", "base": 1})
	c.no(400, "đã chốt", "ql", "POST", "/api/hr/leaves", M{"employee_id": c.who["an"], "kind": "unpaid", "from_day": "2027-02-25"})
	c.ok("kt", "PUT", "/api/hr/plans/"+plan.(string), M{"name": "Bán", "rules": L{M{"label": "Doanh số", "basis": "typed", "tiers": L{M{"from": 0, "pct": 50}}}}})
	c.ok("kt", "POST", "/api/hr/employees/"+c.who["an"]+"/pay", M{"from_month": "2027-03", "kind": "month", "base": 26000000})
	c.same("a closed month stays as it was", c.pay("an", "2027-02")["net"], net)

	c.ok("kt", "POST", "/api/hr/payroll/2027-02/pay", M{"employee_ids": L{c.who["an"]}})
	slip := c.ok("an", "GET", "/api/hr/me/payslips/2027-02", nil)
	c.same("their own payslip", slip["net"], net)
	c.same("nobody else's", slip["name"], "an")
	c.no(404, "", "kt", "GET", "/api/hr/me/payslips/2027-02", nil)
	c.no(400, "Đã trả lương cho an", "kt", "POST", "/api/hr/payroll/2027-02/reopen", M{})
	c.ok("kt", "POST", "/api/hr/payroll/2027-02/pay", M{"employee_ids": L{c.who["an"]}, "undo": true})
	c.ok("kt", "POST", "/api/hr/payroll/2027-02/reopen", M{})
	c.same("the new share once it is open", c.pay("an", "2027-02")["commissions"], 6e7)
	status, csv := c.ask("kt", "GET", "/api/hr/payroll.csv?month=2027-02", nil)
	if text, _ := csv.(string); status != 200 || strings.Count(text, "\r\n") != 3 || !strings.HasPrefix(text, "\ufeff") {
		t.Fatalf("payroll as a file: %d %q", status, csv)
	}
	if _, csv = c.ask("ql", "GET", "/api/hr/timesheet.csv?month=2027-02", nil); strings.Count(csv.(string), "\r\n") != 3 {
		t.Fatalf("time sheet as a file: %q", csv)
	}
}

func TestSampleStaff(t *testing.T) {
	seed, err := os.ReadFile("../../configs/nhan-su/demo.json")
	if err != nil {
		t.Fatal(err)
	}
	s := openProduct(t, "nhan-su", memory(t), nil, seed)
	c := &crew{shop: &shop{T: t, Suite: s, ids: map[string]string{"chu": "demo-owner", "ql": "demo-manager", "tho": "demo-staff"}}}
	home := c.ok("chu", "GET", "/api/hr/overview", nil)
	c.same("people", home["people"], 8)
	for _, r := range c.list("chu", "/api/hr/payroll?month="+kernel.AddMonths(time.Now().Format("2006-01"), -2)) {
		if net := r.(M)["net"].(float64); net < 1e6 || net > 4e7 {
			t.Fatalf("%v gets %v", r.(M)["name"], net)
		}
	}
	c.same("a mechanic sees himself", c.ok("tho", "GET", "/api/hr/me", nil)["employee"].(M)["name"], "Trọng Nghĩa")
	c.ok("chu", "POST", "/api/demo/reset", M{})
	c.same("loaded again", len(c.list("ql", "/api/hr/employees")), 8)
	for _, moment := range [][2]string{{"2027-01-01", "09:30"}, {"2027-02-03", "07:00"}, {"2027-03-02", "18:00"}, {"2027-03-04", "23:30"}, {"2027-03-31", "00:10"}, {"2027-05-02", "12:00"}, {"2028-02-29", "15:00"}} {
		c.at(moment[0], moment[1]) // whatever day a visitor comes
		if err := s.LoadDemo(context.Background()); err != nil {
			t.Fatalf("on %s at %s: %v", moment[0], moment[1], err)
		}
		c.ok("chu", "GET", "/api/hr/overview", nil)
		c.ok("tho", "GET", "/api/hr/me", nil)
	}
}

func TestAtWorkIsNotForgotten(t *testing.T) {
	c := crewed(t)
	c.hire("an", nil)
	missing := func() any { return c.ok("chu", "GET", "/api/hr/overview", nil)["issues"].(M)["open"] }
	c.roster("an", "2027-03-31", c.day)
	c.at("2027-03-31", "08:00")
	c.ok("an", "POST", "/api/hr/me/punch", M{})
	c.at("2027-03-31", "14:00")
	c.same("still at work", missing(), 0)
	c.at("2027-04-01", "09:00")
	c.same("yesterday", c.ok("ql", "GET", "/api/hr/attendance?day=2027-03-31", nil)["rows"].(L)[0].(M)["day"].(M)["open"], true)
	c.no(400, "thiếu giờ ra", "chu", "POST", "/api/hr/payroll/2027-03/close", M{})
}
