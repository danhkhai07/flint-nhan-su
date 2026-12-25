// Package app holds the use cases of looking after staff.
package app

import (
	"context"

	"flintsoftware.vn/flint-nhan-su/internal/hr/domain"
	"flintsoftware.vn/flint-nhan-su/internal/platform/config"
)

// Viewer is who is asking. Staff runs the roster and the time sheets, Payroll sees and sets what people earn.
type Viewer struct {
	ID, Name       string
	Staff, Payroll bool
}

// Account is somebody who can sign in.
type Account struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

// People knows the accounts.
type People interface {
	Accounts(ctx context.Context) ([]Account, error)
}

// Result is what somebody brought in, by the name that stands on the orders or jobs.
type Result struct {
	Name   string
	Basis  domain.Basis
	Amount int64
}

// Results is the part of the program that sells or repairs. It is nil when staff is all there is.
type Results interface {
	Bases() []domain.Basis
	Names(cfg *config.Config) []string // that can stand on orders and jobs
	Results(ctx context.Context, from, to string) ([]Result, error)
}

// Slot is one shift of one person on the roster.
type Slot struct {
	EmployeeID string `json:"employee_id"`
	Day        string `json:"day"`
	ShiftID    string `json:"shift_id"`
}

// Closing is a month whose pay is settled (chốt lương).
type Closing struct {
	Month    string `json:"month"`
	ClosedAt string `json:"closed_at"`
	ClosedBy string `json:"closed_by"`
}

// Kept is a payslip of a closed month.
type Kept struct {
	Slip   domain.Slip
	PaidAt string
	Method string
}

type Store interface {
	Tx(ctx context.Context, fn func(ctx context.Context) error) error
	NextCode(ctx context.Context) (string, error)

	Employees(ctx context.Context) ([]domain.Employee, error)
	SaveEmployee(ctx context.Context, e domain.Employee, isNew bool) error
	DropEmployee(ctx context.Context, id string) error
	Used(ctx context.Context, employeeID string) (bool, error) // has time, leave or pay on record

	Terms(ctx context.Context) ([]domain.Terms, error)
	SaveTerms(ctx context.Context, t domain.Terms) error
	DropTerms(ctx context.Context, employeeID, month string) error

	Shifts(ctx context.Context) ([]domain.Shift, error)
	SaveShift(ctx context.Context, s domain.Shift, isNew bool) error
	Roster(ctx context.Context, from, to string) ([]Slot, error)
	SetRoster(ctx context.Context, employeeID, day string, shifts []string) error

	Records(ctx context.Context, from, to string) ([]domain.TimeRecord, error)
	Record(ctx context.Context, id string) (*domain.TimeRecord, error)
	SaveRecord(ctx context.Context, r domain.TimeRecord, isNew bool) error
	DropRecord(ctx context.Context, id string) error

	Leaves(ctx context.Context, from, to string) ([]domain.Leave, error)
	Leave(ctx context.Context, id string) (*domain.Leave, error)
	SaveLeave(ctx context.Context, l domain.Leave, isNew bool) error
	DropLeave(ctx context.Context, id string) error

	Plans(ctx context.Context) ([]domain.Plan, error)
	SavePlan(ctx context.Context, p domain.Plan, isNew bool) error
	Figures(ctx context.Context, month string) (map[string]int64, error)
	SetFigure(ctx context.Context, month, employeeID string, amount int64) error

	Extras(ctx context.Context, month string) ([]domain.Extra, error)
	Extra(ctx context.Context, id string) (*domain.Extra, error)
	SaveExtra(ctx context.Context, x domain.Extra) error
	DropExtra(ctx context.Context, id string) error

	Closings(ctx context.Context) ([]Closing, error) // newest first
	Close(ctx context.Context, c Closing, slips []domain.Slip) error
	Reopen(ctx context.Context, month string) error
	Kept(ctx context.Context, month, employeeID string) ([]Kept, error) // empty is all of them
	SetPaid(ctx context.Context, month, employeeID, at, method string) error
}
