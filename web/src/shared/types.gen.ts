// Made by "make types" from the Go code. Do not edit.

/** A number as a form sends it: typed text, a number or nothing. */
export type NumberInput = number | string | null;

export type AuthMode = 'open' | 'password' | 'own' | 'host' | 'demo';

export type Basis = 'revenue' | 'margin' | 'labour' | 'advised' | 'typed';

export type ExtraKind = 'bonus' | 'cut' | 'advance';

export type TaxMode = 'steps' | 'flat' | 'none';

export type PayKind = 'month' | 'day' | 'hour';

export type Source = 'self' | 'manager';

export type LeaveKind = 'annual' | 'personal' | 'sick' | 'unpaid';

export type LeavePart = 'day' | 'morning' | 'afternoon';

export type LeaveState = 'asked' | 'granted' | 'refused';

export type Presence = 'here' | 'done' | 'expected' | 'overdue' | 'away' | 'missing' | 'off';

export interface App {
  modules: string[];
  accounts: boolean;
  brand: Brand;
  labels: Labels;
  currency: Currency;
  quantityDecimals: number;
  utcOffsetMinutes: number;
  units: string[];
  numbering: Record<string, string>;
  issueReasons: Option[];
  paymentMethods: string[];
  itemFields: Option[];
  allowNegativeStock: boolean;
  company: Company;
  hr: HR;
  layout: string;
  customerGroups: Group[];
  walkInCustomer: string;
  categoryIcons: Record<string, string>;
  salespeople: string[];
  channels: string[];
  returnReasons: string[];
  failedDeliveryReason: string;
  carriers: string[];
  priceRounding: number;
  taxRates: number[];
  defaultTaxRate: number;
  defaultTermDays: number;
  quoteValidDays: number;
  quoteTerms: string;
  creditLimit: string;
  showProfit: boolean;
  warehousePages: boolean;
  saleIssueReason: string;
  transferMethod: string;
  transfer: Transfer;
  shifts: string;
  salesPages: boolean;
  pos: boolean;
  pipeline: Stage[];
  sources: string[];
  lostReasons: string[];
  outcomes: string[];
  tags: string[];
  sleepDays: number;
  carePlans: CarePlan[];
  templates: Template[];
  intake: Intake;
  vehicleTypes: VehicleType[];
  makes: Make[];
  bays: string[];
  technicians: string[];
  advisers: string[];
  commission: number;
  origins: string[];
  repairIssueReason: string;
  remindDays: number;
  openFrom: number;
  openTo: number;
  deliverTerms: string;
  booking: Booking;
  demo: DemoFlags;
  roles: Option[];
  auth: Auth;
  user: Person | null;
  backups: boolean;
  staff: string[];
  people: Carer[];
  seesAll: boolean;
  version: string;
}

export interface IDReply {
  id: string;
}

export interface DoneReply {
  ok: boolean;
}

export interface ErrorReply {
  error: string;
  need?: string;
  twin?: string;
}

export interface UserInput {
  username?: string;
  name?: string;
  role?: string;
  active?: boolean;
  password?: string;
}

export interface UsersView {
  roles: Role[];
  permissions: Option[];
  users: AccessUser[];
}

export interface RolesInput {
  roles: RoleInput[];
}

export interface AuditView {
  rows: AccessEntry[];
  count: number;
  users: string[];
}

export interface SetupInput {
  code: string;
  shop: string;
  name: string;
  username: string;
  password: string;
}

export interface EmployeeInput {
  code: string;
  name: string;
  phone: string;
  position: string;
  team: string;
  user_id: string;
  sales_name: string;
  start_day: string;
  end_day: string;
  contract_end: string;
  leave_days: NumberInput;
  note: string;
  bank_name: string;
  bank_account: string;
  dependents: NumberInput;
  insured: boolean;
  insurance_salary: NumberInput;
  tax: TaxMode;
  plan_id: string;
  terms?: TermsInput;
}

export interface StaffShiftInput {
  name: string;
  start: string;
  end: string;
  rest: NumberInput;
  credit: NumberInput;
  active?: boolean;
}

export interface RosterInput {
  changes: RosterChange[];
}

export interface CopyRosterInput {
  from: string;
  to: string;
}

export interface RecordInput {
  employee_id: string;
  day: string;
  shift_id: string;
  in: string;
  out: string;
  overtime: NumberInput;
  credit: NumberInput;
  note: string;
}

export interface FillInput {
  day: string;
}

export interface LeaveInput {
  employee_id: string;
  kind: LeaveKind;
  part: LeavePart;
  from_day: string;
  to_day: string;
  reason: string;
}

export interface LeaveAnswer {
  granted: boolean;
  note: string;
}

export interface CommissionPlanInput {
  name: string;
  active?: boolean;
  rules: RuleInput[];
}

export interface FigureInput {
  month: string;
  employee_id: string;
  amount: NumberInput;
}

export interface ExtraInput {
  month: string;
  employee_ids: string[];
  kind: ExtraKind;
  label: string;
  amount: NumberInput;
  day: string;
}

export interface PaidInput {
  employee_ids: string[];
  method: string;
  undo: boolean;
}

export interface EmployeeList {
  rows: EmployeeRow[];
  accounts: Account[];
  sales_names: string[];
  plans: Plan[];
  bases: Basis[];
  month: string;
}

export interface EmployeeDetail {
  id: string;
  code: string;
  name: string;
  phone: string;
  position: string;
  team: string;
  user_id: string;
  sales_name: string;
  start_day: string;
  end_day: string;
  contract_end: string;
  bank_name: string;
  bank_account: string;
  dependents: number;
  insured: boolean;
  insurance_salary: number;
  tax: TaxMode;
  plan_id: string;
  leave_days: number;
  note: string;
  created_at: string;
  gone: boolean;
  account: string;
  plan_name: string;
  terms: Terms | null;
  leave: LeaveBalance;
  all_terms: Terms[];
  leaves: LeaveRow[];
  slips: SlipBrief[];
  sheet: Sheet;
}

export interface RosterView {
  from: string;
  today: string;
  days: CalendarDay[];
  shifts: Shift[];
  rows: RosterRow[];
  before: boolean;
}

export interface DayBoard {
  day: string;
  rest: boolean;
  holiday: string;
  today: string;
  closed: boolean;
  shifts: Shift[];
  rows: BoardRow[];
  blank: number;
}

export interface Timesheet {
  month: string;
  today: string;
  closed: boolean;
  days: CalendarDay[];
  shifts: Shift[];
  rows: SheetRow[];
}

export interface LeaveList {
  year: string;
  asked: number;
  rows: LeaveRow[];
  people: Balance[];
}

export interface PayrollView {
  month: string;
  months: string[];
  closing: Closing | null;
  over: boolean;
  rows: PayRow[];
  sum: PaySum;
  issues: PayIssues;
  trend: PaySum[];
}

export interface CommissionView {
  month: string;
  closed: boolean;
  bases: Basis[];
  rows: CommissionRow[];
  total: number;
  unknown: Unknown[];
  plans: Plan[];
}

export interface StaffHome {
  board: DayBoard;
  asked: LeaveRow[];
  issues: PayIssues;
  month: string;
  pay: PaySum | null;
  trend: PaySum[];
  to_close: string;
  to_pay: number;
  contract: Ending[];
  paid_days: number;
  late_times: number;
  overtime: number;
  people: number;
  unused: boolean;
  rostered: boolean;
}

export interface Mine {
  employee: Brief | null;
  today: string;
  state: Presence;
  day: DayView | null;
  punch: boolean;
  refusal: string;
  address: string;
  shifts: Shift[];
  ahead: RosterDay[];
  month: string;
  sheet: Sheet | null;
  days: DayView[];
  leave: LeaveBalance;
  leaves: LeaveRow[];
  slips: SlipBrief[];
  earned: Earned[];
  total: number;
}

export interface PunchReply {
  id: string;
  in: boolean;
  at: string;
  shift: string;
  late: number;
}

export interface FillReply {
  count: number;
}

export interface BackupCopy {
  name: string;
  size: number;
  at: string;
}

export interface Brand {
  name: string;
  tagline: string;
  accent: string;
  logo: string;
}

export interface Labels {
  item: string;
  itemShort: string;
  warehouse: string;
  supplier: string;
  customer: string;
  quote: string;
  order: string;
  invoice: string;
  return: string;
  shipment: string;
  priceBook: string;
  fee: string;
  deal: string;
  task: string;
  job: string;
}

export interface Currency {
  code: string;
  symbol: string;
  decimals: number;
}

export interface Option {
  id: string;
  label: string;
}

export interface Company {
  name: string;
  address: string;
  phone: string;
  taxCode: string;
  bank: string;
}

export interface HR {
  positions: string[];
  teams: string[];
  standardDays: number;
  restDays: number[];
  holidays: Holiday[];
  dayHours: number;
  grace: number;
  overtimeFrom: number;
  selfPunch: boolean;
  networks: string[];
  showEarned: boolean;
  payDay: number;
  overtimePct: number;
  restPct: number;
  holidayPct: number;
  socialPct: number;
  healthPct: number;
  jobPct: number;
  employerPct: number;
  insuranceCap: number;
  jobCap: number;
  selfRelief: number;
  dependentRelief: number;
  flatPct: number;
  flatFrom: number;
}

export interface Group {
  id: string;
  label: string;
  discount: number;
}

export interface Transfer {
  bin: string;
  account: string;
  name: string;
}

export interface Stage {
  id: string;
  label: string;
  chance: number;
  days: number;
  auto: string;
}

export interface CarePlan {
  id: string;
  label: string;
  when: string;
  steps: CareStep[];
}

export interface Template {
  id: string;
  label: string;
  body: string;
}

export interface Intake {
  assign: string;
  callMinutes: number;
  source: string;
}

export interface VehicleType {
  id: string;
  label: string;
  next_km: number;
  next_months: number;
}

export interface Make {
  type: string;
  name: string;
  models: string[];
}

export interface Booking {
  on: boolean;
  days: number;
  notice: number;
  atOnce: number;
  closed: number[];
  note: string;
}

export interface DemoFlags {
  enabled: boolean;
  local: boolean;
}

export interface Auth {
  mode: AuthMode;
  signedIn: boolean;
  setup: boolean;
}

export interface Person {
  id: string;
  name: string;
  username: string;
  role: string;
  can: string[];
  maxDiscount: number;
}

export interface Carer {
  id: string;
  name: string;
  role: string;
}

export interface Role {
  id: string;
  label: string;
  can: string[];
  maxDiscount: number;
}

export interface AccessUser {
  id: string;
  username: string;
  name: string;
  role: string;
  active: boolean;
  created_at: string;
  last_login: string | null;
}

export interface RoleInput {
  id: string;
  label: string;
  can: string[];
  maxDiscount: NumberInput;
}

export interface AccessEntry {
  id: number;
  at: string;
  user_id: string;
  user_name: string;
  action: string;
  event: string;
  target: string;
  detail: string;
  approved_by: string;
}

export interface TermsInput {
  from_month: string;
  kind: PayKind;
  base: NumberInput;
  allowances: AllowanceInput[];
}

export interface RosterChange {
  employee_id: string;
  day: string;
  shifts: string[];
}

export interface RuleInput {
  label: string;
  basis: Basis;
  stepwise: boolean;
  tiers: TierInput[];
}

export interface EmployeeRow {
  id: string;
  code: string;
  name: string;
  phone: string;
  position: string;
  team: string;
  user_id: string;
  sales_name: string;
  start_day: string;
  end_day: string;
  contract_end: string;
  bank_name: string;
  bank_account: string;
  dependents: number;
  insured: boolean;
  insurance_salary: number;
  tax: TaxMode;
  plan_id: string;
  leave_days: number;
  note: string;
  created_at: string;
  gone: boolean;
  account: string;
  plan_name: string;
  terms: Terms | null;
  leave: LeaveBalance;
}

export interface Account {
  id: string;
  name: string;
  active: boolean;
}

export interface Plan {
  id: string;
  name: string;
  rules: Rule[];
  active: boolean;
}

export interface Terms {
  employee_id: string;
  from_month: string;
  kind: PayKind;
  base: number;
  allowances: Allowance[];
}

export interface LeaveBalance {
  entitled: number;
  used: number;
  asked: number;
  left: number;
}

export interface LeaveRow {
  id: string;
  employee_id: string;
  kind: LeaveKind;
  part: LeavePart;
  from_day: string;
  to_day: string;
  reason: string;
  state: LeaveState;
  answer: string;
  answered_by: string;
  created_at: string;
  name: string;
  days: number;
  left: number;
}

export interface SlipBrief {
  month: string;
  net: number;
  gross: number;
  paid_at: string;
}

export interface Sheet {
  standard: number;
  worked: number;
  minutes: number;
  rest_worked: number;
  rest_minutes: number;
  holiday_worked: number;
  holiday_minutes: number;
  overtime: number;
  rest_overtime: number;
  holiday_overtime: number;
  leave_paid: number;
  leave_unpaid: number;
  holidays: number;
  present: number;
  late_times: number;
  late_minutes: number;
  absent: number;
  open: number;
  offered_overtime: number;
}

export interface CalendarDay {
  day: string;
  rest: boolean;
  holiday: string;
}

export interface Shift {
  id: string;
  name: string;
  start: string;
  end: string;
  rest: number;
  credit: number;
  active: boolean;
}

export interface RosterRow {
  id: string;
  code: string;
  name: string;
  position: string;
  team: string;
  cells: RosterCell[];
  minutes: number;
}

export interface BoardRow {
  id: string;
  code: string;
  name: string;
  position: string;
  team: string;
  state: Presence;
  day: DayView;
}

export interface SheetRow {
  id: string;
  code: string;
  name: string;
  position: string;
  team: string;
  sheet: Sheet;
  days: DayView[];
}

export interface Balance {
  id: string;
  code: string;
  name: string;
  position: string;
  team: string;
  entitled: number;
  used: number;
  asked: number;
  left: number;
}

export interface Closing {
  month: string;
  closed_at: string;
  closed_by: string;
}

export interface PayRow {
  employee_id: string;
  code: string;
  name: string;
  position: string;
  team: string;
  bank: string;
  account: string;
  month: string;
  kind: PayKind;
  base: number;
  sheet: Sheet;
  earnings: SlipLine[];
  cuts: SlipLine[];
  commission: Earned[];
  wage: number;
  commissions: number;
  extras: number;
  gross: number;
  taxable: number;
  insurance: number;
  tax: number;
  advances: number;
  net: number;
  employer: number;
  id: string;
  no_terms: boolean;
  paid_at: string;
  method: string;
  extra: Extra[];
}

export interface PaySum {
  month: string;
  wage: number;
  commissions: number;
  extras: number;
  gross: number;
  insurance: number;
  tax: number;
  advances: number;
  net: number;
  employer: number;
  unpaid: number;
  people: number;
}

export interface PayIssues {
  open: number;
  offered: number;
  absent: number;
  leaves: number;
  no_terms: number;
}

export interface CommissionRow {
  id: string;
  code: string;
  name: string;
  position: string;
  team: string;
  plan_id: string;
  plan_name: string;
  sales_name: string;
  earned: Earned[];
  total: number;
  typed: number;
  needs_type: boolean;
}

export interface Unknown {
  name: string;
  basis: Basis;
  figure: number;
}

export interface Ending {
  id: string;
  code: string;
  name: string;
  position: string;
  team: string;
  day: string;
}

export interface Brief {
  id: string;
  code: string;
  name: string;
  position: string;
  team: string;
}

export interface DayView {
  day: string;
  shifts: string[];
  credit: number;
  overtime: number;
  offered_overtime: number;
  late: number;
  early: number;
  leave: LeaveKind;
  leave_of: number;
  rest: boolean;
  holiday: string;
  open: boolean;
  here: boolean;
  absent: boolean;
  records: TimeRecord[];
}

export interface RosterDay {
  day: string;
  rest: boolean;
  holiday: string;
  shifts: string[];
  leave: LeaveKind;
  part: LeavePart;
  asked: boolean;
  off: boolean;
}

export interface Earned {
  label: string;
  basis: Basis;
  figure: number;
  pct: number;
  amount: number;
  next: Tier | null;
}

export interface Holiday {
  day: string;
  label: string;
}

export interface CareStep {
  days: number;
  kind: string;
  title: string;
}

export interface AllowanceInput {
  label: string;
  amount: NumberInput;
  per_day: boolean;
  exempt: boolean;
}

export interface TierInput {
  from: NumberInput;
  pct: NumberInput;
}

export interface Rule {
  label: string;
  basis: Basis;
  stepwise: boolean;
  tiers: Tier[];
}

export interface Allowance {
  label: string;
  amount: number;
  per_day: boolean;
  exempt: boolean;
}

export interface RosterCell {
  shifts: string[];
  leave: LeaveKind;
  part: LeavePart;
  asked: boolean;
  off: boolean;
}

export interface SlipLine {
  key: string;
  label: string;
  detail: string;
  amount: number;
}

export interface Extra {
  id: string;
  employee_id: string;
  month: string;
  kind: ExtraKind;
  label: string;
  amount: number;
  day: string;
  by: string;
  created_at: string;
}

export interface TimeRecord {
  id: string;
  employee_id: string;
  day: string;
  shift_id: string;
  in_at: string;
  out_at: string;
  overtime: number;
  credit: number | null;
  source: Source;
  note: string;
}

export interface Tier {
  from: number;
  pct: number;
}
