import { useState } from 'react';
import type { FilterField } from '../../kit/filters';
import { Icon } from '../../kit/icons';
import { Info, List, State } from '../../kit/list';
import { Menu, Modal, PageHead, type PageProps, type Tab } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtDay, fmtMoney, normalize } from '../../shared/format';
import { navigateSoft, replaceUrl, useParam } from '../../shared/router';
import { can } from '../../shared/session';
import type { EmployeeRow, Terms } from '../../shared/types.gen';
import { employee, employees, removeEmployee, removeTerms } from './api';
import EmployeeForm, { TermsForm } from './EmployeeForm';
import { LeaveForm } from './forms';
import { dayMonth, dayOf, LEAVES, monthName, num, PAY, plusDays, range, short, TAX } from './labels';
import { Bar, useAct, Who } from './parts';

const wage = (t: Terms) => `${fmtMoney(t.base)} mỗi ${PAY[t.kind][1]}`;
const contract = (r: EmployeeRow) => { const today = dayOf(new Date()); return r.end_day ? <State tone={r.gone ? 'gray' : 'amber'}>{r.gone ? `Nghỉ từ ${fmtDay(r.end_day)}` : `Làm đến ${dayMonth(r.end_day)}`}</State> : r.contract_end && r.contract_end <= plusDays(today, 30) ? <State tone={r.contract_end < today ? 'red' : 'amber'}>{r.contract_end < today ? 'Hợp đồng đã hết' : `Hợp đồng đến ${dayMonth(r.contract_end)}`}</State> : null; };

function Sheet({ id, now, config, toast, onClose }: PageProps & { id: string; now: string; onClose: () => void }) {
  const { data: d, error } = useApi(employee(id)); const [open, setOpen] = useState<'edit' | 'terms' | 'leave' | null>(null); const { act } = useAct(toast); const money = can('payroll'); const staff = can('staff');
  if (!d) return <Modal sheet title="Nhân viên" onClose={onClose}>{error ? <p className="form-error">{error}</p> : <p className="muted" data-wait>Đang tải…</p>}</Modal>;
  const s = d.sheet; const paid = s.worked + s.leave_paid + s.holidays;
  return <Modal sheet title={d.name} sub={<span className="muted">{[d.code, d.position].filter(Boolean).join(', ')}</span>} onClose={onClose} footer={staff && <><Menu items={[{ label: 'Xóa hồ sơ', danger: true, onClick: () => { if (window.confirm(`Xóa hồ sơ ${d.name}? Chỉ xóa được khi chưa có chấm công hay lương.`)) void act(() => removeEmployee(id), 'Đã xóa hồ sơ.', onClose); } }]} />{!d.gone && <button type="button" className="button" onClick={() => setOpen('leave')}>Ghi ngày nghỉ</button>}<button type="button" className="button primary" onClick={() => setOpen('edit')}>Sửa hồ sơ</button></>}>
    {contract(d)}{money && <div className="hr-net plain"><span>Mức lương</span>{d.terms ? <strong>{fmtMoney(d.terms.base)}<small>mỗi {PAY[d.terms.kind][1]}</small></strong> : <strong className="none">Chưa có</strong>}{d.terms && d.terms.allowances.length > 0 && <em>{d.terms.allowances.map((a) => `${a.label} ${short(a.amount)}${a.per_day ? ' mỗi ngày' : ''}`).join(', ')}</em>}<button type="button" className="button compact" onClick={() => setOpen('terms')}>{d.terms ? 'Đổi mức lương' : 'Đặt mức lương'}</button></div>}
    <section className="hr-part"><header><h3>{monthName(now)}</h3></header><dl className="hr-figures"><div><dt>Công</dt><dd>{num(paid)}<small> / {num(s.standard)}</small></dd></div><div><dt>Tăng ca</dt><dd>{num((s.overtime + s.rest_overtime + s.holiday_overtime) / 60)} giờ</dd></div><div><dt>Trễ, về sớm</dt><dd>{s.late_times} lần</dd></div></dl></section>
    <section className="hr-part"><header><h3>Ngày phép</h3><b>còn {num(d.leave.left)} ngày</b></header>{d.leave.entitled > 0 && <Bar value={d.leave.used} of={d.leave.entitled} />}{d.leaves.length > 0 && <ul className="hr-lines">{d.leaves.slice(0, 5).map((l) => <li key={l.id}><div>{range(l.from_day, l.to_day)}<small>{LEAVES[l.kind][0]}{l.reason && `, ${l.reason}`}</small></div><b>{num(l.days)} ngày</b></li>)}</ul>}</section>
    {money && d.slips.length > 0 && <section className="hr-part"><header><h3>Lương đã chốt</h3></header><ul className="hr-lines">{d.slips.slice(0, 6).map((x) => <li key={x.month}><div>{monthName(x.month)}<small>{x.paid_at ? 'Đã trả' : 'Chưa trả'}</small></div><b>{fmtMoney(x.net)}</b></li>)}</ul></section>}
    {money && d.all_terms.length > 1 && <section className="hr-part"><header><h3>Các mức lương</h3></header><ul className="hr-lines">{d.all_terms.map((t) => <li key={t.from_month}><div>{wage(t)}<small>Từ {monthName(t.from_month).toLowerCase()}</small></div><button type="button" className="icon-btn" aria-label={'Xóa mức từ ' + monthName(t.from_month)} onClick={() => { if (window.confirm('Xóa mức lương này?')) void act(() => removeTerms(id, t.from_month), 'Đã xóa mức lương.'); }}><Icon name="close" size={15} /></button></li>)}</ul></section>}
    <Info rows={[['Điện thoại', d.phone && <a href={'tel:' + d.phone.replace(/[^\d+]/g, '')}>{d.phone}</a>], ['Bộ phận', d.team], ['Vào làm', fmtDay(d.start_day)], ['Hợp đồng đến', d.contract_end ? fmtDay(d.contract_end) : 'Không thời hạn'], ...(money ? [['Hoa hồng', d.plan_name], ['Tên trên đơn', d.sales_name], ['Tài khoản nhận lương', d.bank_account && `${d.bank_name}, ${d.bank_account}`], ['Lương đóng bảo hiểm', d.insured && fmtMoney(d.insurance_salary)], ['Thuế', TAX[d.tax]], ['Người phụ thuộc', d.dependents || '']] satisfies [string, React.ReactNode][] : []), ['Tài khoản đăng nhập', d.account || 'Chưa gắn'], ['Ghi chú', d.note]]} />
    {open === 'edit' && <EmployeeForm config={config} toast={toast} person={d} onClose={() => setOpen(null)} />}{open === 'terms' && <TermsForm person={d} now={now} toast={toast} onClose={() => setOpen(null)} />}{open === 'leave' && <LeaveForm people={[{ id, name: d.name }]} person={id} today={dayOf(new Date())} toast={toast} onClose={() => setOpen(null)} />}</Modal>;
}

type Look = 'here' | 'gone'; type Filters = { team: string; position: string };
export default function Employees({ config, toast }: PageProps) {
  const { data, error } = useApi(employees); const [look, setLook] = useState<Look>('here'); const [q, setQ] = useState(''); const [f, setF] = useState<Filters>({ team: '', position: '' }); const named = useParam('mo'); const [open, setOpen] = useState<string | null>(named); const [adding, setAdding] = useState(false); const money = can('payroll');
  const close = () => { setOpen(null); if (named) { replaceUrl('/nhan-vien'); navigateSoft(); } }; const of = (gone: boolean) => data?.rows.filter((r) => r.gone === gone) ?? []; const rows = of(look === 'gone').filter((r) => (!f.team || r.team === f.team) && (!f.position || r.position === f.position) && normalize(`${r.name} ${r.code} ${r.phone}`).includes(normalize(q.trim())));
  const values = (key: 'team' | 'position'): [string, string][] => [...new Set(data?.rows.map((r) => r[key]).filter(Boolean))].sort().map((v) => [v, v]); const fields: FilterField<Filters>[] = [{ key: 'team', label: 'Bộ phận', type: 'segmented', options: values('team') }, { key: 'position', label: 'Vị trí', type: 'select', options: values('position') }]; const tabs: Tab<Look>[] = [['here', 'Đang làm', data && of(false).length], ['gone', 'Đã nghỉ', data && of(true).length]].map(([k, l, n]) => [k as Look, l as string, (n ?? undefined) as number | undefined]);
  return <><PageHead title="Nhân viên">{can('staff') && <button type="button" className="button primary" onClick={() => setAdding(true)}><Icon name="plus" size={18} />Thêm nhân viên</button>}</PageHead>
    <List<EmployeeRow, Filters, Look> name="hr-l-people" rows={data ? rows : null} error={error} onOpen={(r) => setOpen(r.id)} tabs={{ tabs, value: look, onChange: setLook, label: 'Nhân viên', home: 'here' }} search={{ q, onQ: setQ, placeholder: 'Tìm tên, mã, điện thoại', values: f, onChange: setF, fields }}
      none={{ icon: 'users', title: look === 'gone' ? 'Chưa ai nghỉ việc' : 'Chưa có nhân viên', note: look === 'gone' ? 'Ghi ngày làm cuối trong hồ sơ khi có người nghỉ.' : 'Mỗi người một hồ sơ: ca làm, ngày phép, lương và hoa hồng đi theo hồ sơ đó.', action: look === 'here' && can('staff') && <button type="button" className="button primary" onClick={() => setAdding(true)}>Thêm nhân viên</button> }} columns={[
        { key: 'who', title: 'Nhân viên', at: 'main', cell: (r) => <Who name={r.name} sub={[r.code, r.position].filter(Boolean).join(', ')} tag={contract(r)} /> }, { key: 'team', title: 'Bộ phận', cell: (r) => <span className="quiet">{r.team}</span> }, { key: 'phone', title: 'Điện thoại', className: 'spare', cell: (r) => <span className="quiet">{r.phone}</span> },
        { key: 'leave', title: 'Phép còn', num: true, cell: (r) => r.leave.entitled ? `${num(r.leave.left)} ngày` : '' }, money && { key: 'plan', title: 'Hoa hồng', cell: (r) => <span className="quiet">{r.plan_name}</span> },
        money && { key: 'pay', title: 'Mức lương', at: 'end', num: true, cell: (r) => r.terms ? <><span className="strong">{fmtMoney(r.terms.base)}</span><small>mỗi {PAY[r.terms.kind][1]}</small></> : <State tone="amber">Chưa có</State> }]} />
    {open && data && <Sheet key={open} id={open} now={data.month} config={config} toast={toast} onClose={close} />}{adding && <EmployeeForm config={config} toast={toast} onClose={() => setAdding(false)} onSaved={setOpen} />}</>;
}
