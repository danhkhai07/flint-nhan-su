import { api, save, withParams, type Query } from '../../shared/api';
import type { App, CommissionPlanInput, CommissionView, CopyRosterInput, DayBoard, DoneReply, EmployeeDetail, EmployeeInput, EmployeeList, ExtraInput, FigureInput, FillReply, HR, IDReply, LeaveAnswer, LeaveInput, LeaveList, Mine, PaidInput, PayRow, PayrollView, PunchReply, RecordInput, RosterInput, RosterView, StaffHome, StaffShiftInput, TermsInput, Timesheet } from '../../shared/types.gen';
import { saveSettings } from '../access/api';

const gone = (path: string) => api<DoneReply>(path, 'DELETE');

// everybody, about themselves
export const mine: Query<Mine> = '/api/hr/me';
export const mySlip = (month: string): Query<PayRow> => '/api/hr/me/payslips/' + month;
export const punch = () => api<PunchReply>('/api/hr/me/punch', 'POST', {});
export const askLeave = (data: LeaveInput) => api<IDReply>('/api/hr/me/leaves', 'POST', data);
export const takeBack = (id: string) => gone('/api/hr/me/leaves/' + id);

export const home: Query<StaffHome> = '/api/hr/overview';
export const employees: Query<EmployeeList> = '/api/hr/employees';
export const employee = (id: string): Query<EmployeeDetail> => '/api/hr/employees/' + id;
export const saveEmployee = (id: string | undefined, data: EmployeeInput) => save<IDReply>('/api/hr/employees', id, data);
export const removeEmployee = (id: string) => gone('/api/hr/employees/' + id);
export const setTerms = (id: string, data: TermsInput) => api<DoneReply>(`/api/hr/employees/${id}/pay`, 'POST', data);
export const removeTerms = (id: string, month: string) => gone(`/api/hr/employees/${id}/pay/${month}`);

export const roster = (day: string) => withParams<RosterView>('/api/hr/roster', { day });
export const arrange = (data: RosterInput) => api<FillReply>('/api/hr/roster', 'PUT', data);
export const copyWeek = (data: CopyRosterInput) => api<FillReply>('/api/hr/roster/copy', 'POST', data);
export const saveShift = (id: string | undefined, data: StaffShiftInput) => save<IDReply>('/api/hr/shifts', id, data);

export const board = (day: string) => withParams<DayBoard>('/api/hr/attendance', { day });
export const saveRecord = (id: string | undefined, data: RecordInput) => save<IDReply>('/api/hr/attendance', id, data);
export const removeRecord = (id: string) => gone('/api/hr/attendance/' + id);
export const fill = (day: string) => api<FillReply>('/api/hr/fill', 'POST', { day });
export const timesheet = (month: string) => withParams<Timesheet>('/api/hr/timesheet', { month });
export const timesheetCsv = (month: string) => withParams<string>('/api/hr/timesheet.csv', { month });

export const leaves = (year: string) => withParams<LeaveList>('/api/hr/leaves', { year });
export const saveLeave = (data: LeaveInput) => api<IDReply>('/api/hr/leaves', 'POST', data);
export const answerLeave = (id: string, data: LeaveAnswer) => api<DoneReply>(`/api/hr/leaves/${id}/answer`, 'POST', data);
export const removeLeave = (id: string) => gone('/api/hr/leaves/' + id);

export const commission = (month: string) => withParams<CommissionView>('/api/hr/commission', { month });
export const typeFigure = (data: FigureInput) => api<DoneReply>('/api/hr/commission', 'PUT', data);
export const savePlan = (id: string | undefined, data: CommissionPlanInput) => save<IDReply>('/api/hr/plans', id, data);

export const payroll = (month: string) => withParams<PayrollView>('/api/hr/payroll', { month });
export const payrollCsv = (month: string) => withParams<string>('/api/hr/payroll.csv', { month });
const settle = (does: string) => (month: string) => api<DoneReply>(`/api/hr/payroll/${month}/${does}`, 'POST', {});
export const closeMonth = settle('close');
export const reopenMonth = settle('reopen');
export const markPaid = (month: string, data: PaidInput) => api<DoneReply>(`/api/hr/payroll/${month}/pay`, 'POST', data);
export const addExtras = (data: ExtraInput) => api<DoneReply>('/api/hr/extras', 'POST', data);
export const removeExtra = (id: string) => gone('/api/hr/extras/' + id);

/** The server takes any part of the staff settings and leaves the rest as it is. */
export const saveRules = (changes: Partial<HR>) => saveSettings({ hr: changes } as Partial<App>);
