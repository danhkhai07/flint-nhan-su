// Package hr is the domain of looking after staff (nhân sự): shifts, attendance, leave, commission and pay. It works by
// itself, and beside sales or a garage it takes the commission from what was really sold and repaired.
package hr

import (
	"context"

	"flintsoftware.vn/flint-nhan-su/internal/hr/app"
	"flintsoftware.vn/flint-nhan-su/internal/hr/domain"
	"flintsoftware.vn/flint-nhan-su/internal/hr/sqlite"
	"flintsoftware.vn/flint-nhan-su/internal/platform/config"
	"flintsoftware.vn/flint-nhan-su/internal/platform/database"
	"flintsoftware.vn/flint-nhan-su/internal/platform/numbering"
	"flintsoftware.vn/flint-nhan-su/internal/platform/router"
)

const Name = "hr"

var (
	Migrations = sqlite.Migrations
	Tables     = sqlite.Tables
)

func New(db *database.DB, cfg *config.Live, numbers numbering.Numbering, people app.People, asker func(context.Context) app.Viewer) *app.Service {
	return &app.Service{Store: sqlite.Store{DB: db, Numbers: numbers}, People: people, Config: cfg, Asker: asker}
}

func Routes(r *router.Router, s *app.Service) {
	get := func(path string, do func(ctx context.Context, q *router.Request) (any, error)) {
		r.Handle("GET "+path, func(ctx context.Context, q *router.Request) (router.Response, error) { return router.OK(do(ctx, q)) })
	}
	file := func(path, name string, do func(ctx context.Context, month string) (string, error)) {
		r.Handle("GET "+path, func(ctx context.Context, q *router.Request) (router.Response, error) {
			csv, err := do(ctx, q.Query.Get("month"))
			return router.Response{Status: 200, Body: csv, Type: "text/csv; charset=utf-8", Filename: name}, err
		})
	}
	remove := func(path string, do func(ctx context.Context, q *router.Request) error) {
		r.Handle("DELETE "+path, func(ctx context.Context, q *router.Request) (router.Response, error) {
			return router.OK(router.Done, do(ctx, q))
		})
	}

	// for everybody, about themselves
	get("/api/hr/me", func(ctx context.Context, q *router.Request) (any, error) { return s.Mine(ctx, q.Address) })
	get("/api/hr/me/payslips/{month}", func(ctx context.Context, q *router.Request) (any, error) { return s.MySlip(ctx, q.Param("month")) })
	r.Handle("POST /api/hr/me/punch", func(ctx context.Context, q *router.Request) (router.Response, error) {
		return router.OK(s.Punch(ctx, q.Address))
	})
	r.Handle("POST /api/hr/me/leaves", leave(s, true))
	remove("/api/hr/me/leaves/{id}", func(ctx context.Context, q *router.Request) error { return s.RemoveLeave(ctx, q.Param("id"), true) })

	get("/api/hr/overview", func(ctx context.Context, _ *router.Request) (any, error) { return s.Home(ctx) })
	get("/api/hr/employees", func(ctx context.Context, _ *router.Request) (any, error) { return s.EmployeeList(ctx) })
	get("/api/hr/employees/{id}", func(ctx context.Context, q *router.Request) (any, error) { return s.EmployeeDetail(ctx, q.Param("id")) })
	router.Save(r, "/api/hr/employees", s.SaveEmployee)
	remove("/api/hr/employees/{id}", func(ctx context.Context, q *router.Request) error { return s.RemoveEmployee(ctx, q.Param("id")) })
	r.Handle("POST /api/hr/employees/{id}/pay", done(func(ctx context.Context, q *router.Request, in app.TermsInput) error {
		return s.SetTerms(ctx, q.Param("id"), in)
	}))
	remove("/api/hr/employees/{id}/pay/{month}", func(ctx context.Context, q *router.Request) error {
		return s.RemoveTerms(ctx, q.Param("id"), q.Param("month"))
	})

	router.Save(r, "/api/hr/shifts", s.SaveShift)
	get("/api/hr/roster", func(ctx context.Context, q *router.Request) (any, error) { return s.Week(ctx, q.Query.Get("day")) })
	r.Handle("PUT /api/hr/roster", counted(s.Arrange))
	r.Handle("POST /api/hr/roster/copy", counted(s.CopyWeek))

	get("/api/hr/attendance", func(ctx context.Context, q *router.Request) (any, error) { return s.Board(ctx, q.Query.Get("day")) })
	router.Save(r, "/api/hr/attendance", s.SaveRecord)
	remove("/api/hr/attendance/{id}", func(ctx context.Context, q *router.Request) error { return s.RemoveRecord(ctx, q.Param("id")) })
	r.Handle("POST /api/hr/fill", counted(func(ctx context.Context, in app.FillInput) (int, error) { return s.Fill(ctx, in.Day) }))
	get("/api/hr/timesheet", func(ctx context.Context, q *router.Request) (any, error) {
		return s.Timesheet(ctx, q.Query.Get("month"))
	})
	file("/api/hr/timesheet.csv", "bang-cong.csv", s.TimesheetCSV)

	get("/api/hr/leaves", func(ctx context.Context, q *router.Request) (any, error) {
		return s.LeaveList(ctx, q.Query.Get("year"))
	})
	r.Handle("POST /api/hr/leaves", leave(s, false))
	r.Handle("POST /api/hr/leaves/{id}/answer", done(func(ctx context.Context, q *router.Request, in app.LeaveAnswer) error {
		return s.AnswerLeave(ctx, q.Param("id"), in)
	}))
	remove("/api/hr/leaves/{id}", func(ctx context.Context, q *router.Request) error { return s.RemoveLeave(ctx, q.Param("id"), false) })

	get("/api/hr/commission", func(ctx context.Context, q *router.Request) (any, error) {
		return s.Commission(ctx, q.Query.Get("month"))
	})
	r.Handle("PUT /api/hr/commission", done(func(ctx context.Context, _ *router.Request, in app.FigureInput) error { return s.TypeFigure(ctx, in) }))
	router.Save(r, "/api/hr/plans", s.SavePlan)

	get("/api/hr/payroll", func(ctx context.Context, q *router.Request) (any, error) { return s.Payroll(ctx, q.Query.Get("month")) })
	file("/api/hr/payroll.csv", "bang-luong.csv", s.PayrollCSV)
	r.Handle("POST /api/hr/payroll/{month}/close", done(func(ctx context.Context, q *router.Request, _ struct{}) error {
		return s.CloseMonth(ctx, q.Param("month"))
	}))
	r.Handle("POST /api/hr/payroll/{month}/reopen", done(func(ctx context.Context, q *router.Request, _ struct{}) error {
		return s.OpenMonth(ctx, q.Param("month"))
	}))
	r.Handle("POST /api/hr/payroll/{month}/pay", done(func(ctx context.Context, q *router.Request, in app.PaidInput) error {
		return s.MarkPaid(ctx, q.Param("month"), in)
	}))
	r.Handle("POST /api/hr/extras", done(func(ctx context.Context, _ *router.Request, in app.ExtraInput) error { return s.AddExtras(ctx, in) }))
	remove("/api/hr/extras/{id}", func(ctx context.Context, q *router.Request) error { return s.RemoveExtra(ctx, q.Param("id")) })
}

func leave(s *app.Service, own bool) router.Handler {
	return func(ctx context.Context, q *router.Request) (router.Response, error) {
		var in app.LeaveInput
		if err := q.Decode(&in); err != nil {
			return router.Response{}, err
		}
		id, err := s.SaveLeave(ctx, in, own)
		return router.Created(router.IDReply{ID: id}, err)
	}
}
func done[In any](do func(ctx context.Context, q *router.Request, in In) error) router.Handler {
	return func(ctx context.Context, q *router.Request) (router.Response, error) {
		var in In
		if err := q.Decode(&in); err != nil {
			return router.Response{}, err
		}
		return router.OK(router.Done, do(ctx, q, in))
	}
}
func counted[In any](do func(ctx context.Context, in In) (int, error)) router.Handler {
	return func(ctx context.Context, q *router.Request) (router.Response, error) {
		var in In
		if err := q.Decode(&in); err != nil {
			return router.Response{}, err
		}
		n, err := do(ctx, in)
		return router.OK(app.FillReply{Count: n}, err)
	}
}

var Types = []any{app.EmployeeInput{}, app.StaffShiftInput{}, app.RosterInput{}, app.CopyRosterInput{}, app.RecordInput{}, app.FillInput{}, app.LeaveInput{}, app.LeaveAnswer{}, app.CommissionPlanInput{}, app.FigureInput{},
	app.ExtraInput{}, app.PaidInput{}, app.EmployeeList{}, app.EmployeeDetail{}, app.RosterView{}, app.DayBoard{}, app.Timesheet{}, app.LeaveList{}, app.PayrollView{}, app.CommissionView{}, app.StaffHome{}, app.Mine{}, app.PunchReply{}, app.FillReply{}}
var Unions = []any{domain.Bases, domain.ExtraKinds, domain.TaxModes, domain.PayKinds, domain.Sources, domain.LeaveKinds, domain.LeaveParts, domain.LeaveStates, app.Presences}
