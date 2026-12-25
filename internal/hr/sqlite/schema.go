// Package sqlite stores staff, their time and their pay.
package sqlite

import "flintsoftware.vn/flint-nhan-su/internal/platform/database"

var Migrations = []database.Migration{database.SQL(`
	CREATE TABLE hr_plans (id TEXT PRIMARY KEY, name TEXT NOT NULL, rules TEXT NOT NULL DEFAULT '[]', active INTEGER NOT NULL DEFAULT 1);
	CREATE TABLE hr_employees (
		id TEXT PRIMARY KEY, code TEXT NOT NULL UNIQUE COLLATE NOCASE, name TEXT NOT NULL, phone TEXT NOT NULL DEFAULT '', position TEXT NOT NULL DEFAULT '', team TEXT NOT NULL DEFAULT '',
		user_id TEXT NOT NULL DEFAULT '', sales_name TEXT NOT NULL DEFAULT '', start_day TEXT NOT NULL, end_day TEXT NOT NULL DEFAULT '', contract_end TEXT NOT NULL DEFAULT '',
		bank_name TEXT NOT NULL DEFAULT '', bank_account TEXT NOT NULL DEFAULT '', dependents INTEGER NOT NULL DEFAULT 0, insured INTEGER NOT NULL DEFAULT 0, insurance_salary INTEGER NOT NULL DEFAULT 0,
		tax TEXT NOT NULL DEFAULT 'none', plan_id TEXT NOT NULL DEFAULT '', leave_days REAL NOT NULL DEFAULT 12, note TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL);
	CREATE UNIQUE INDEX hr_employees_user ON hr_employees(user_id) WHERE user_id<>'';
	CREATE TABLE hr_terms (
		employee_id TEXT NOT NULL REFERENCES hr_employees(id) ON DELETE CASCADE, from_month TEXT NOT NULL, kind TEXT NOT NULL CHECK (kind IN ('month','day','hour')),
		base INTEGER NOT NULL, allowances TEXT NOT NULL DEFAULT '[]', PRIMARY KEY (employee_id, from_month)) WITHOUT ROWID;
	CREATE TABLE hr_shifts (id TEXT PRIMARY KEY, name TEXT NOT NULL, start TEXT NOT NULL, "end" TEXT NOT NULL, rest INTEGER NOT NULL DEFAULT 0, credit REAL NOT NULL DEFAULT 1, active INTEGER NOT NULL DEFAULT 1);
	CREATE TABLE hr_roster (
		day TEXT NOT NULL, employee_id TEXT NOT NULL REFERENCES hr_employees(id) ON DELETE CASCADE, shift_id TEXT NOT NULL REFERENCES hr_shifts(id), PRIMARY KEY (day, employee_id, shift_id)) WITHOUT ROWID;
	CREATE TABLE hr_records (
		id TEXT PRIMARY KEY, employee_id TEXT NOT NULL REFERENCES hr_employees(id), day TEXT NOT NULL, shift_id TEXT NOT NULL DEFAULT '', in_at TEXT NOT NULL, out_at TEXT NOT NULL DEFAULT '',
		overtime INTEGER NOT NULL DEFAULT 0, credit REAL, source TEXT NOT NULL, note TEXT NOT NULL DEFAULT '');
	CREATE INDEX hr_records_day ON hr_records(day, employee_id);
	CREATE TABLE hr_leaves (
		id TEXT PRIMARY KEY, employee_id TEXT NOT NULL REFERENCES hr_employees(id), kind TEXT NOT NULL, part TEXT NOT NULL DEFAULT 'day', from_day TEXT NOT NULL, to_day TEXT NOT NULL,
		reason TEXT NOT NULL DEFAULT '', state TEXT NOT NULL CHECK (state IN ('asked','granted','refused')), answer TEXT NOT NULL DEFAULT '', answered_by TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL);
	CREATE INDEX hr_leaves_day ON hr_leaves(from_day, to_day);
	CREATE TABLE hr_figures (month TEXT NOT NULL, employee_id TEXT NOT NULL REFERENCES hr_employees(id), amount INTEGER NOT NULL, PRIMARY KEY (month, employee_id)) WITHOUT ROWID;
	CREATE TABLE hr_extras (
		id TEXT PRIMARY KEY, employee_id TEXT NOT NULL REFERENCES hr_employees(id), month TEXT NOT NULL, kind TEXT NOT NULL CHECK (kind IN ('bonus','cut','advance')), label TEXT NOT NULL,
		amount INTEGER NOT NULL, day TEXT NOT NULL, by TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL);
	CREATE INDEX hr_extras_month ON hr_extras(month, employee_id);
	CREATE TABLE hr_closings (month TEXT PRIMARY KEY, closed_at TEXT NOT NULL, closed_by TEXT NOT NULL DEFAULT '');
	CREATE TABLE hr_slips (
		month TEXT NOT NULL REFERENCES hr_closings(month) ON DELETE CASCADE, employee_id TEXT NOT NULL REFERENCES hr_employees(id), slip TEXT NOT NULL,
		paid_at TEXT NOT NULL DEFAULT '', method TEXT NOT NULL DEFAULT '', PRIMARY KEY (month, employee_id));`)}

// Tables in the order they can be emptied for the demo.
var Tables = []string{"hr_slips", "hr_closings", "hr_extras", "hr_figures", "hr_leaves", "hr_records", "hr_roster", "hr_shifts", "hr_terms", "hr_employees", "hr_plans"}
