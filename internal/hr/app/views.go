package app

import (
	"flintsoftware.vn/flint-nhan-su/internal/hr/domain"
	"flintsoftware.vn/flint-nhan-su/internal/kernel"
)

// ---------- what the forms send ----------

type EmployeeInput struct {
	Code            string         `json:"code"`
	Name            string         `json:"name"`
	Phone           string         `json:"phone"`
	Position        string         `json:"position"`
	Team            string         `json:"team"`
	UserID          string         `json:"user_id"`
	SalesName       string         `json:"sales_name"`
	StartDay        string         `json:"start_day"`
	EndDay          string         `json:"end_day"`
	ContractEnd     string         `json:"contract_end"`
	LeaveDays       kernel.Num     `json:"leave_days"`
	Note            string         `json:"note"`
	BankName        string         `json:"bank_name"`
	BankAccount     string         `json:"bank_account"`
	Dependents      kernel.Num     `json:"dependents"`
	Insured         bool           `json:"insured"`
	InsuranceSalary kernel.Num     `json:"insurance_salary"`
	Tax             domain.TaxMode `json:"tax"`
	PlanID          string         `json:"plan_id"`
	Terms           *TermsInput    `json:"terms,omitempty"` // of somebody new
}
type TermsInput struct {
	FromMonth  string           `json:"from_month"`
	Kind       domain.PayKind   `json:"kind"`
	Base       kernel.Num       `json:"base"`
	Allowances []AllowanceInput `json:"allowances"`
}
type AllowanceInput struct {
	Label  string     `json:"label"`
	Amount kernel.Num `json:"amount"`
	PerDay bool       `json:"per_day"`
	Exempt bool       `json:"exempt"`
}
type StaffShiftInput struct {
	Name   string     `json:"name"`
	Start  string     `json:"start"`
	End    string     `json:"end"`
	Rest   kernel.Num `json:"rest"`
	Credit kernel.Num `json:"credit"`
	Active *bool      `json:"active,omitempty"`
}
type RosterInput struct {
	Changes []RosterChange `json:"changes"`
}
type RosterChange struct {
	EmployeeID string   `json:"employee_id"`
	Day        string   `json:"day"`
	Shifts     []string `json:"shifts"`
}
type CopyRosterInput struct {
	From string `json:"from"` // first day of the week to copy
	To   string `json:"to"`
}

// RecordInput is time written down by a manager. Times are those on the wall; an earlier time of leaving is the next day.
type RecordInput struct {
	EmployeeID string     `json:"employee_id"`
	Day        string     `json:"day"`
	ShiftID    string     `json:"shift_id"`
	In         string     `json:"in"`
	Out        string     `json:"out"`
	Overtime   kernel.Num `json:"overtime"` // minutes
	Credit     kernel.Num `json:"credit"`   // empty: from the times
	Note       string     `json:"note"`
}
type FillInput struct {
	Day string `json:"day"`
}
type LeaveInput struct {
	EmployeeID string           `json:"employee_id"` // ignored when somebody asks for themselves
	Kind       domain.LeaveKind `json:"kind"`
	Part       domain.LeavePart `json:"part"`
	FromDay    string           `json:"from_day"`
	ToDay      string           `json:"to_day"`
	Reason     string           `json:"reason"`
}
type LeaveAnswer struct {
	Granted bool   `json:"granted"`
	Note    string `json:"note"`
}
type CommissionPlanInput struct {
	Name   string      `json:"name"`
	Active *bool       `json:"active,omitempty"`
	Rules  []RuleInput `json:"rules"`
}
type RuleInput struct {
	Label    string       `json:"label"`
	Basis    domain.Basis `json:"basis"`
	Stepwise bool         `json:"stepwise"`
	Tiers    []TierInput  `json:"tiers"`
}
type TierInput struct {
	From kernel.Num `json:"from"`
	Pct  kernel.Num `json:"pct"`
}
type FigureInput struct {
	Month      string     `json:"month"`
	EmployeeID string     `json:"employee_id"`
	Amount     kernel.Num `json:"amount"`
}
type ExtraInput struct {
	Month       string           `json:"month"`
	EmployeeIDs []string         `json:"employee_ids"`
	Kind        domain.ExtraKind `json:"kind"`
	Label       string           `json:"label"`
	Amount      kernel.Num       `json:"amount"`
	Day         string           `json:"day"`
}
type PaidInput struct {
	EmployeeIDs []string `json:"employee_ids"`
	Method      string   `json:"method"`
	Undo        bool     `json:"undo"`
}

// ---------- what the screens show ----------

// Brief is an employee in a list of something else.
type Brief struct {
	ID       string `json:"id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Position string `json:"position"`
	Team     string `json:"team"`
}

func brief(e domain.Employee) Brief { return Brief{e.ID, e.Code, e.Name, e.Position, e.Team} }

type LeaveBalance struct {
	Entitled float64 `json:"entitled"`
	Used     float64 `json:"used"`
	Asked    float64 `json:"asked"`
	Left     float64 `json:"left"`
}
type EmployeeRow struct {
	domain.Employee
	Gone     bool          `json:"gone"`
	Account  string        `json:"account"` // name of who signs in
	PlanName string        `json:"plan_name"`
	Terms    *domain.Terms `json:"terms"` // nil also for people who may not see pay
	Leave    LeaveBalance  `json:"leave"`
}
type EmployeeList struct {
	Rows       []EmployeeRow  `json:"rows"`
	Accounts   []Account      `json:"accounts"` // that can be linked
	SalesNames []string       `json:"sales_names"`
	Plans      []domain.Plan  `json:"plans"`
	Bases      []domain.Basis `json:"bases"`
	Month      string         `json:"month"`
}
type EmployeeDetail struct {
	EmployeeRow
	AllTerms []domain.Terms `json:"all_terms"` // newest first
	Leaves   []LeaveRow     `json:"leaves"`
	Slips    []SlipBrief    `json:"slips"`
	Sheet    domain.Sheet   `json:"sheet"` // of this month
}
type SlipBrief struct {
	Month  string `json:"month"`
	Net    int64  `json:"net"`
	Gross  int64  `json:"gross"`
	PaidAt string `json:"paid_at"`
}

type CalendarDay struct {
	Day     string `json:"day"`
	Rest    bool   `json:"rest"`
	Holiday string `json:"holiday"`
}
type RosterCell struct {
	Shifts []string         `json:"shifts"`
	Leave  domain.LeaveKind `json:"leave"`
	Part   domain.LeavePart `json:"part"`
	Asked  bool             `json:"asked"`
	Off    bool             `json:"off"` // does not work here on that day
}
type RosterRow struct {
	Brief
	Cells   []RosterCell `json:"cells"`
	Minutes int          `json:"minutes"`
}
type RosterView struct {
	From   string         `json:"from"`
	Today  string         `json:"today"`
	Days   []CalendarDay  `json:"days"`
	Shifts []domain.Shift `json:"shifts"` // also those no longer used, for the names
	Rows   []RosterRow    `json:"rows"`
	Before bool           `json:"before"` // the week before has a roster to copy
}

// Presence is where somebody is on a day.
type Presence string

const (
	Here     Presence = "here"
	Done     Presence = "done"
	Expected Presence = "expected"
	Overdue  Presence = "overdue" // should have come by now
	Away     Presence = "away"    // on leave
	Missing  Presence = "missing"
	Off      Presence = "off"
)

var Presences = []Presence{Here, Done, Expected, Overdue, Away, Missing, Off}

type BoardRow struct {
	Brief
	State Presence       `json:"state"`
	Day   domain.DayView `json:"day"`
}
type DayBoard struct {
	CalendarDay
	Today  string         `json:"today"`
	Closed bool           `json:"closed"`
	Shifts []domain.Shift `json:"shifts"`
	Rows   []BoardRow     `json:"rows"`
	Blank  int            `json:"blank"` // on the roster without a record
}
type SheetRow struct {
	Brief
	Sheet domain.Sheet     `json:"sheet"`
	Days  []domain.DayView `json:"days"`
}
type Timesheet struct {
	Month  string         `json:"month"`
	Today  string         `json:"today"`
	Closed bool           `json:"closed"`
	Days   []CalendarDay  `json:"days"`
	Shifts []domain.Shift `json:"shifts"`
	Rows   []SheetRow     `json:"rows"`
}

type LeaveRow struct {
	domain.Leave
	Name string  `json:"name"`
	Days float64 `json:"days"` // without days of rest
	Left float64 `json:"left"` // paid days off that remain
}
type LeaveList struct {
	Year   string     `json:"year"`
	Asked  int        `json:"asked"`
	Rows   []LeaveRow `json:"rows"`
	People []Balance  `json:"people"`
}
type Balance struct {
	Brief
	LeaveBalance
}

type PayRow struct {
	domain.Slip
	ID      string         `json:"id"` // of the employee
	NoTerms bool           `json:"no_terms"`
	PaidAt  string         `json:"paid_at"`
	Method  string         `json:"method"`
	Extra   []domain.Extra `json:"extra"`
}
type PayrollView struct {
	Month   string    `json:"month"`
	Months  []string  `json:"months"` // that can be chosen, newest first
	Closing *Closing  `json:"closing"`
	Over    bool      `json:"over"` // the month has come to its last day
	Rows    []PayRow  `json:"rows"`
	Sum     PaySum    `json:"sum"`
	Issues  PayIssues `json:"issues"`
	Trend   []PaySum  `json:"trend"` // closed months, oldest first
}
type PaySum struct {
	Month       string `json:"month"`
	Wage        int64  `json:"wage"`
	Commissions int64  `json:"commissions"`
	Extras      int64  `json:"extras"`
	Gross       int64  `json:"gross"`
	Insurance   int64  `json:"insurance"`
	Tax         int64  `json:"tax"`
	Advances    int64  `json:"advances"`
	Net         int64  `json:"net"`
	Employer    int64  `json:"employer"`
	Unpaid      int64  `json:"unpaid"`
	People      int    `json:"people"`
}

// PayIssues are what should be put right before a month is closed.
type PayIssues struct {
	Open    int `json:"open"`    // records without a time of leaving
	Offered int `json:"offered"` // minutes of overtime nobody agreed to
	Absent  int `json:"absent"`
	Leaves  int `json:"leaves"` // asked for, not answered
	NoTerms int `json:"no_terms"`
}

func (s *PaySum) add(x domain.Slip, paid bool) {
	s.Wage, s.Commissions, s.Extras, s.Gross = s.Wage+x.Wage, s.Commissions+x.Commissions, s.Extras+x.Extras, s.Gross+x.Gross
	s.Insurance, s.Tax, s.Advances, s.Net, s.Employer = s.Insurance+x.Insurance, s.Tax+x.Tax, s.Advances+x.Advances, s.Net+x.Net, s.Employer+x.Employer
	s.People++
	if !paid {
		s.Unpaid += x.Net
	}
}

type CommissionRow struct {
	Brief
	PlanID    string          `json:"plan_id"`
	PlanName  string          `json:"plan_name"`
	SalesName string          `json:"sales_name"`
	Earned    []domain.Earned `json:"earned"`
	Total     int64           `json:"total"`
	Typed     int64           `json:"typed"`
	NeedsType bool            `json:"needs_type"`
}
type Unknown struct {
	Name   string       `json:"name"`
	Basis  domain.Basis `json:"basis"`
	Figure int64        `json:"figure"`
}
type CommissionView struct {
	Month   string          `json:"month"`
	Closed  bool            `json:"closed"`
	Bases   []domain.Basis  `json:"bases"`
	Rows    []CommissionRow `json:"rows"`
	Total   int64           `json:"total"`
	Unknown []Unknown       `json:"unknown"` // names on orders and jobs that belong to nobody here
	Plans   []domain.Plan   `json:"plans"`
}

// StaffHome is the overview of whoever runs the staff.
type StaffHome struct {
	Board    DayBoard   `json:"board"`
	Asked    []LeaveRow `json:"asked"`
	Issues   PayIssues  `json:"issues"`
	Month    string     `json:"month"`
	Pay      *PaySum    `json:"pay"`      // nil for people who may not see pay
	Trend    []PaySum   `json:"trend"`    // closed months
	ToClose  string     `json:"to_close"` // a month that is over and not closed
	ToPay    int64      `json:"to_pay"`   // of closed months
	Contract []Ending   `json:"contract"`
	Paid     float64    `json:"paid_days"`
	Late     int        `json:"late_times"`
	Overtime int        `json:"overtime"`
	People   int        `json:"people"`
	Unused   bool       `json:"unused"` // nobody has been added yet
	Rostered bool       `json:"rostered"`
}
type Ending struct {
	Brief
	Day string `json:"day"`
}

// Mine is what everybody sees about themselves.
type Mine struct {
	Employee *Brief           `json:"employee"` // nil: the account is not linked to anybody
	Today    string           `json:"today"`
	State    Presence         `json:"state"`
	Day      *domain.DayView  `json:"day"`
	Punch    bool             `json:"punch"` // may clock in on this device
	Refusal  string           `json:"refusal"`
	Address  string           `json:"address"` // of this device on the internet
	Shifts   []domain.Shift   `json:"shifts"`
	Ahead    []RosterDay      `json:"ahead"`
	Month    string           `json:"month"`
	Sheet    *domain.Sheet    `json:"sheet"`
	Days     []domain.DayView `json:"days"`
	Leave    LeaveBalance     `json:"leave"`
	Leaves   []LeaveRow       `json:"leaves"`
	Slips    []SlipBrief      `json:"slips"`
	Earned   []domain.Earned  `json:"earned"`
	Total    int64            `json:"total"`
}
type RosterDay struct {
	CalendarDay
	RosterCell
}
type PunchReply struct {
	ID    string `json:"id"`
	In    bool   `json:"in"` // came in; otherwise left
	At    string `json:"at"`
	Shift string `json:"shift"`
	Late  int    `json:"late"`
}
type FillReply struct {
	Count int `json:"count"`
}
