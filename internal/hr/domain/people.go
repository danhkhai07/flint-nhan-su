// Package domain holds the rules of looking after staff: who works here, their shifts, the time they put in, their
// commission and what they are paid. It knows nothing about databases or HTTP.
package domain

import (
	"flintsoftware.vn/flint-nhan-su/internal/kernel"
)

// TaxMode says how income tax is held back: by the steps of the law, at a flat rate for people without a contract
// of three months or more, or not at all.
type TaxMode string

const (
	Steps TaxMode = "steps"
	Flat  TaxMode = "flat"
	NoTax TaxMode = "none"
)

// PayKind is what the agreed wage is counted in.
type PayKind string

const (
	Monthly PayKind = "month"
	Daily   PayKind = "day"
	Hourly  PayKind = "hour"
)

var (
	TaxModes = []TaxMode{Steps, Flat, NoTax}
	PayKinds = []PayKind{Monthly, Daily, Hourly}
)

// Employee is somebody who works here. Those who sign in are linked to their account; SalesName is the name that
// stands on their orders and repair jobs.
type Employee struct {
	ID              string  `json:"id"`
	Code            string  `json:"code"`
	Name            string  `json:"name"`
	Phone           string  `json:"phone"`
	Position        string  `json:"position"`
	Team            string  `json:"team"`
	UserID          string  `json:"user_id"`
	SalesName       string  `json:"sales_name"`
	StartDay        string  `json:"start_day"`
	EndDay          string  `json:"end_day"`
	ContractEnd     string  `json:"contract_end"`
	BankName        string  `json:"bank_name"`
	BankAccount     string  `json:"bank_account"`
	Dependents      int     `json:"dependents"`
	Insured         bool    `json:"insured"`
	InsuranceSalary int64   `json:"insurance_salary"`
	Tax             TaxMode `json:"tax"`
	PlanID          string  `json:"plan_id"`
	LeaveDays       float64 `json:"leave_days"` // paid days off for a full year
	Note            string  `json:"note"`
	CreatedAt       string  `json:"created_at"`
}

// On reports whether the employee works here on a day.
func (e Employee) On(day string) bool {
	return e.StartDay <= day && (e.EndDay == "" || day <= e.EndDay)
}

// During reports whether they work here at any time of a month.
func (e Employee) During(month string) bool {
	return e.StartDay <= LastDay(month) && (e.EndDay == "" || month+"-01" <= e.EndDay)
}

// Allowance is money on top of the wage, for each month or for each day of work.
type Allowance struct {
	Label  string `json:"label"`
	Amount int64  `json:"amount"`
	PerDay bool   `json:"per_day"`
	Exempt bool   `json:"exempt"` // from income tax
}

// Terms are what was agreed about pay, from a month on.
type Terms struct {
	EmployeeID string      `json:"employee_id"`
	FromMonth  string      `json:"from_month"`
	Kind       PayKind     `json:"kind"`
	Base       int64       `json:"base"`
	Allowances []Allowance `json:"allowances"`
}

// TermsIn picks the terms that hold in a month. Without any it is nil.
func TermsIn(list []Terms, month string) (found *Terms) {
	for i, t := range list {
		if t.FromMonth <= month && (found == nil || t.FromMonth > found.FromMonth) {
			found = &list[i]
		}
	}
	return found
}

// LastDay is the last day of a month such as 2026-12.
func LastDay(month string) string { return kernel.AddDays(kernel.AddMonths(month, 1)+"-01", -1) }

// Days are the days of a month.
func Days(month string) []string {
	out := []string{}
	for d := month + "-01"; d[:7] == month; d = kernel.AddDays(d, 1) {
		out = append(out, d)
	}
	return out
}

// round2 keeps two decimals, as days of work are written.
func round2(v float64) float64 { return kernel.Precision(2).Round(v) }
