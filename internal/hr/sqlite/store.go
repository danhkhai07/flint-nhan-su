package sqlite

import (
	"context"
	"encoding/json"

	"flintsoftware.vn/flint-nhan-su/internal/hr/app"
	"flintsoftware.vn/flint-nhan-su/internal/hr/domain"
	"flintsoftware.vn/flint-nhan-su/internal/kernel"
	"flintsoftware.vn/flint-nhan-su/internal/platform/database"
	"flintsoftware.vn/flint-nhan-su/internal/platform/numbering"
)

type Store struct {
	*database.DB
	Numbers numbering.Numbering
}

func (s Store) exec(ctx context.Context, query string, args ...any) error {
	_, err := s.Exec(ctx, query, args...)
	return err
}
func text(v any) string { raw, _ := json.Marshal(v); return string(raw) }

func (s Store) NextCode(ctx context.Context) (string, error) {
	return s.Numbers.Next(ctx, numbering.Series{Key: "employee", Table: "hr_employees", Column: "code", Width: 3})
}

// ---------- employees and what was agreed ----------

const employeeColumns = "id,code,name,phone,position,team,user_id,sales_name,start_day,end_day,contract_end,bank_name,bank_account,dependents,insured,insurance_salary,tax,plan_id,leave_days,note,created_at"

func (s Store) Employees(ctx context.Context) ([]domain.Employee, error) {
	return database.All[domain.Employee](ctx, s.DB, "SELECT "+employeeColumns+" FROM hr_employees ORDER BY end_day<>'', created_at, code")
}
func (s Store) SaveEmployee(ctx context.Context, e domain.Employee, isNew bool) error {
	args := []any{e.Code, e.Name, e.Phone, e.Position, e.Team, e.UserID, e.SalesName, e.StartDay, e.EndDay, e.ContractEnd, e.BankName, e.BankAccount, e.Dependents, e.Insured, e.InsuranceSalary, string(e.Tax), e.PlanID, e.LeaveDays, e.Note, e.CreatedAt, e.ID}
	if isNew {
		return s.exec(ctx, `INSERT INTO hr_employees(code,name,phone,position,team,user_id,sales_name,start_day,end_day,contract_end,bank_name,bank_account,dependents,insured,insurance_salary,tax,plan_id,leave_days,note,created_at,id)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, args...)
	}
	return s.exec(ctx, `UPDATE hr_employees SET code=?,name=?,phone=?,position=?,team=?,user_id=?,sales_name=?,start_day=?,end_day=?,contract_end=?,bank_name=?,bank_account=?,dependents=?,insured=?,
		insurance_salary=?,tax=?,plan_id=?,leave_days=?,note=?,created_at=? WHERE id=?`, args...)
}
func (s Store) DropEmployee(ctx context.Context, id string) error {
	return s.exec(ctx, "DELETE FROM hr_employees WHERE id=?", id)
}
func (s Store) Used(ctx context.Context, id string) (bool, error) {
	return database.Exists(ctx, s.DB, `SELECT 1 FROM hr_records WHERE employee_id=?1 UNION ALL SELECT 1 FROM hr_leaves WHERE employee_id=?1 UNION ALL SELECT 1 FROM hr_figures WHERE employee_id=?1
		UNION ALL SELECT 1 FROM hr_extras WHERE employee_id=?1 UNION ALL SELECT 1 FROM hr_slips WHERE employee_id=?1`, id)
}

func (s Store) Terms(ctx context.Context) ([]domain.Terms, error) {
	rows, err := database.All[struct {
		domain.Terms
		Allowances string `json:"allowances"`
	}](ctx, s.DB, "SELECT employee_id,from_month,kind,base,allowances FROM hr_terms ORDER BY employee_id,from_month")
	out := []domain.Terms{}
	for _, r := range rows {
		if err := json.Unmarshal([]byte(r.Allowances), &r.Terms.Allowances); err != nil {
			return nil, err
		}
		out = append(out, r.Terms)
	}
	return out, err
}
func (s Store) SaveTerms(ctx context.Context, t domain.Terms) error {
	return s.exec(ctx, "INSERT INTO hr_terms(employee_id,from_month,kind,base,allowances) VALUES (?,?,?,?,?) ON CONFLICT(employee_id,from_month) DO UPDATE SET kind=excluded.kind,base=excluded.base,allowances=excluded.allowances",
		t.EmployeeID, t.FromMonth, string(t.Kind), t.Base, text(t.Allowances))
}
func (s Store) DropTerms(ctx context.Context, id, month string) error {
	return s.exec(ctx, "DELETE FROM hr_terms WHERE employee_id=? AND from_month=?", id, month)
}

// ---------- shifts, the roster and time ----------

func (s Store) Shifts(ctx context.Context) ([]domain.Shift, error) {
	return database.All[domain.Shift](ctx, s.DB, `SELECT id,name,start,"end",rest,credit,active FROM hr_shifts ORDER BY active DESC, start, "end", name`)
}
func (s Store) SaveShift(ctx context.Context, x domain.Shift, isNew bool) error {
	args := []any{x.Name, x.Start, x.End, x.Rest, x.Credit, x.Active, x.ID}
	if isNew {
		return s.exec(ctx, `INSERT INTO hr_shifts(name,start,"end",rest,credit,active,id) VALUES (?,?,?,?,?,?,?)`, args...)
	}
	return s.exec(ctx, `UPDATE hr_shifts SET name=?,start=?,"end"=?,rest=?,credit=?,active=? WHERE id=?`, args...)
}
func (s Store) Roster(ctx context.Context, from, to string) ([]app.Slot, error) {
	return database.All[app.Slot](ctx, s.DB, "SELECT r.employee_id,r.day,r.shift_id FROM hr_roster r JOIN hr_shifts x ON x.id=r.shift_id WHERE r.day BETWEEN ? AND ? ORDER BY r.day,r.employee_id,x.start", from, to)
}
func (s Store) SetRoster(ctx context.Context, employee, day string, shifts []string) error {
	if err := s.exec(ctx, "DELETE FROM hr_roster WHERE employee_id=? AND day=?", employee, day); err != nil {
		return err
	}
	for _, id := range shifts {
		if err := s.exec(ctx, "INSERT INTO hr_roster(day,employee_id,shift_id) VALUES (?,?,?)", day, employee, id); err != nil {
			return err
		}
	}
	return nil
}

const recordColumns = "id,employee_id,day,shift_id,in_at,out_at,overtime,credit,source,note"

func (s Store) Records(ctx context.Context, from, to string) ([]domain.TimeRecord, error) {
	return database.All[domain.TimeRecord](ctx, s.DB, "SELECT "+recordColumns+" FROM hr_records WHERE day BETWEEN ? AND ? ORDER BY day,in_at,id", from, to)
}
func (s Store) Record(ctx context.Context, id string) (*domain.TimeRecord, error) {
	return database.One[domain.TimeRecord](ctx, s.DB, "SELECT "+recordColumns+" FROM hr_records WHERE id=?", id)
}
func (s Store) SaveRecord(ctx context.Context, r domain.TimeRecord, isNew bool) error {
	var credit any
	if r.Credit != nil {
		credit = *r.Credit
	}
	args := []any{r.EmployeeID, r.Day, r.ShiftID, r.InAt, r.OutAt, r.Overtime, credit, string(r.Source), r.Note, r.ID}
	if isNew {
		return s.exec(ctx, "INSERT INTO hr_records(employee_id,day,shift_id,in_at,out_at,overtime,credit,source,note,id) VALUES (?,?,?,?,?,?,?,?,?,?)", args...)
	}
	return s.exec(ctx, "UPDATE hr_records SET employee_id=?,day=?,shift_id=?,in_at=?,out_at=?,overtime=?,credit=?,source=?,note=? WHERE id=?", args...)
}
func (s Store) DropRecord(ctx context.Context, id string) error {
	return s.exec(ctx, "DELETE FROM hr_records WHERE id=?", id)
}

const leaveColumns = "id,employee_id,kind,part,from_day,to_day,reason,state,answer,answered_by,created_at"

func (s Store) Leaves(ctx context.Context, from, to string) ([]domain.Leave, error) {
	return database.All[domain.Leave](ctx, s.DB, "SELECT "+leaveColumns+" FROM hr_leaves WHERE from_day<=? AND to_day>=? ORDER BY from_day DESC,created_at DESC,id", to, from)
}
func (s Store) Leave(ctx context.Context, id string) (*domain.Leave, error) {
	return database.One[domain.Leave](ctx, s.DB, "SELECT "+leaveColumns+" FROM hr_leaves WHERE id=?", id)
}
func (s Store) SaveLeave(ctx context.Context, l domain.Leave, isNew bool) error {
	args := []any{l.EmployeeID, string(l.Kind), string(l.Part), l.FromDay, l.ToDay, l.Reason, string(l.State), l.Answer, l.AnsweredBy, l.CreatedAt, l.ID}
	if isNew {
		return s.exec(ctx, "INSERT INTO hr_leaves(employee_id,kind,part,from_day,to_day,reason,state,answer,answered_by,created_at,id) VALUES (?,?,?,?,?,?,?,?,?,?,?)", args...)
	}
	return s.exec(ctx, "UPDATE hr_leaves SET employee_id=?,kind=?,part=?,from_day=?,to_day=?,reason=?,state=?,answer=?,answered_by=?,created_at=? WHERE id=?", args...)
}
func (s Store) DropLeave(ctx context.Context, id string) error {
	return s.exec(ctx, "DELETE FROM hr_leaves WHERE id=?", id)
}

// ---------- commission and pay ----------

func (s Store) Plans(ctx context.Context) ([]domain.Plan, error) {
	rows, err := database.All[struct {
		domain.Plan
		Rules string `json:"rules"`
	}](ctx, s.DB, "SELECT id,name,rules,active FROM hr_plans ORDER BY active DESC,name")
	out := []domain.Plan{}
	for _, r := range rows {
		if err := json.Unmarshal([]byte(r.Rules), &r.Plan.Rules); err != nil {
			return nil, err
		}
		out = append(out, r.Plan)
	}
	return out, err
}
func (s Store) SavePlan(ctx context.Context, p domain.Plan, _ bool) error {
	return s.exec(ctx, "INSERT INTO hr_plans(id,name,rules,active) VALUES (?,?,?,?) ON CONFLICT(id) DO UPDATE SET name=excluded.name,rules=excluded.rules,active=excluded.active", p.ID, p.Name, text(p.Rules), p.Active)
}
func (s Store) Figures(ctx context.Context, month string) (map[string]int64, error) {
	rows, err := database.All[struct {
		Employee string `json:"employee_id"`
		Amount   int64  `json:"amount"`
	}](ctx, s.DB, "SELECT employee_id,amount FROM hr_figures WHERE month=?", month)
	out := map[string]int64{}
	for _, r := range rows {
		out[r.Employee] = r.Amount
	}
	return out, err
}
func (s Store) SetFigure(ctx context.Context, month, employee string, amount int64) error {
	return s.exec(ctx, "INSERT INTO hr_figures(month,employee_id,amount) VALUES (?,?,?) ON CONFLICT(month,employee_id) DO UPDATE SET amount=excluded.amount", month, employee, amount)
}

const extraColumns = "id,employee_id,month,kind,label,amount,day,by,created_at"

func (s Store) Extras(ctx context.Context, month string) ([]domain.Extra, error) {
	return database.All[domain.Extra](ctx, s.DB, "SELECT "+extraColumns+" FROM hr_extras WHERE month=? ORDER BY day,created_at,id", month)
}
func (s Store) Extra(ctx context.Context, id string) (*domain.Extra, error) {
	return database.One[domain.Extra](ctx, s.DB, "SELECT "+extraColumns+" FROM hr_extras WHERE id=?", id)
}
func (s Store) SaveExtra(ctx context.Context, x domain.Extra) error {
	return s.exec(ctx, "INSERT INTO hr_extras("+extraColumns+") VALUES (?,?,?,?,?,?,?,?,?)", x.ID, x.EmployeeID, x.Month, string(x.Kind), x.Label, x.Amount, x.Day, x.By, x.CreatedAt)
}
func (s Store) DropExtra(ctx context.Context, id string) error {
	return s.exec(ctx, "DELETE FROM hr_extras WHERE id=?", id)
}

func (s Store) Closings(ctx context.Context) ([]app.Closing, error) {
	return database.All[app.Closing](ctx, s.DB, "SELECT month,closed_at,closed_by FROM hr_closings ORDER BY month DESC")
}
func (s Store) Close(ctx context.Context, c app.Closing, slips []domain.Slip) error {
	if err := s.exec(ctx, "INSERT INTO hr_closings(month,closed_at,closed_by) VALUES (?,?,?)", c.Month, c.ClosedAt, c.ClosedBy); err != nil {
		return err
	}
	for _, x := range slips {
		if err := s.exec(ctx, "INSERT INTO hr_slips(month,employee_id,slip) VALUES (?,?,?)", c.Month, x.EmployeeID, text(x)); err != nil {
			return err
		}
	}
	return nil
}
func (s Store) Reopen(ctx context.Context, month string) error {
	if err := s.exec(ctx, "DELETE FROM hr_slips WHERE month=?", month); err != nil {
		return err
	}
	return s.exec(ctx, "DELETE FROM hr_closings WHERE month=?", month)
}

// Kept reads payslips, the newest month first. An empty month or employee is all of them.
func (s Store) Kept(ctx context.Context, month, employee string) ([]app.Kept, error) {
	rows, err := database.All[struct {
		Slip   string `json:"slip"`
		PaidAt string `json:"paid_at"`
		Method string `json:"method"`
	}](ctx, s.DB, "SELECT slip,paid_at,method FROM hr_slips WHERE (?1='' OR month=?1) AND (?2='' OR employee_id=?2) ORDER BY month DESC,rowid", month, employee)
	out := []app.Kept{}
	for _, r := range rows {
		k := app.Kept{PaidAt: r.PaidAt, Method: r.Method}
		if err := json.Unmarshal([]byte(r.Slip), &k.Slip); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, err
}
func (s Store) SetPaid(ctx context.Context, month, employee, at, method string) error {
	n, err := s.Exec(ctx, "UPDATE hr_slips SET paid_at=?,method=? WHERE month=? AND employee_id=?", at, method, month, employee)
	if err == nil && n == 0 {
		err = kernel.NotFound("phiếu lương")
	}
	return err
}
