// The file of an employee. What has to do with money shows only to people who run the pay.
import { useState, type FormEvent } from 'react';
import { Icon } from '../../kit/icons';
import { Field, Modal, MoneyInput, useForm, type PageProps, type Toast } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { can } from '../../shared/session';
import type { App, EmployeeInput, EmployeeList, EmployeeRow, PayKind, TaxMode, Terms } from '../../shared/types.gen';
import { BANKS } from '../sales/transfer';
import { employees, saveEmployee, setTerms } from './api';
import { Foot, Pills } from './forms';
import { choices, dayOf, monthName, PAY, plusMonths, TAX } from './labels';
import { useAct } from './parts';

export interface DraftTerms { kind: PayKind; base: number; allowances: { label: string; amount: number; per_day: boolean; exempt: boolean }[] }
export const draftOf = (t: Terms | null): DraftTerms => t ? { kind: t.kind, base: t.base, allowances: t.allowances.map((a) => ({ ...a })) } : { kind: 'month', base: 0, allowances: [] };
export function TermsFields({ value: t, onChange }: { value: DraftTerms; onChange: (value: DraftTerms) => void }) {
  const change = (i: number, v: Partial<DraftTerms['allowances'][number]>) => onChange({ ...t, allowances: t.allowances.map((a, j) => j === i ? { ...a, ...v } : a) });
  return <><div className="field"><span>Cách trả lương</span><Pills<PayKind> label="Cách trả lương" value={t.kind} options={choices(PAY, ([name]) => name)} onChange={(kind) => onChange({ ...t, kind })} /></div>
    <Field label={`Mức lương mỗi ${PAY[t.kind][1]}`}><MoneyInput value={t.base} onChange={(base) => onChange({ ...t, base })} /></Field>
    <div className="field"><span>Phụ cấp</span><ul className="hr-allow">{t.allowances.map((a, i) => <li key={i}><input required aria-label="Tên phụ cấp" placeholder="Ăn trưa" maxLength={60} value={a.label} onChange={(e) => change(i, { label: e.target.value })} /><MoneyInput aria-label="Số tiền" value={a.amount} onChange={(amount) => change(i, { amount })} /><select aria-label="Tính theo" value={a.per_day ? 'day' : 'month'} onChange={(e) => change(i, { per_day: e.target.value === 'day' })}><option value="month">mỗi tháng</option><option value="day">mỗi ngày làm</option></select><button type="button" className="icon-btn" aria-label={'Bỏ ' + (a.label || 'phụ cấp')} onClick={() => onChange({ ...t, allowances: t.allowances.filter((_, j) => j !== i) })}><Icon name="close" size={15} /></button><label className="check"><input type="checkbox" checked={a.exempt} onChange={(e) => change(i, { exempt: e.target.checked })} />Không tính thuế</label></li>)}</ul><button type="button" className="linkish" onClick={() => onChange({ ...t, allowances: [...t.allowances, { label: '', amount: 0, per_day: false, exempt: false }] })}>Thêm phụ cấp</button></div></>;
}

/** New pay from a month on. What was agreed before stays for the months before it. */
export function TermsForm({ person, now, toast, onClose }: { person: EmployeeRow; now: string; toast: Toast; onClose: () => void }) {
  const [terms, setDraft] = useState(draftOf(person.terms)); const [from, setFrom] = useState(person.terms ? now : person.start_day.slice(0, 7)); const { busy, act } = useAct(toast);
  return <Modal title={`Mức lương của ${person.name}`} onClose={onClose} footer={<Foot form="terms-form" busy={busy} onClose={onClose} />}><form id="terms-form" className="hr-form" onSubmit={(e) => { e.preventDefault(); void act(() => setTerms(person.id, { ...terms, from_month: from }), `Đã lưu mức lương từ ${monthName(from).toLowerCase()}.`, onClose); }}>
    <Field label="Áp dụng từ tháng" hint="Các tháng trước giữ mức cũ."><input type="month" required min={person.start_day.slice(0, 7)} max={plusMonths(now, 12)} value={from} onChange={(e) => setFrom(e.target.value)} /></Field><TermsFields value={terms} onChange={setDraft} /></form></Modal>;
}

interface Props extends PageProps { person?: EmployeeRow; onClose: () => void; onSaved?: (id: string) => void }
export default function EmployeeForm(props: Props) { const { data, error } = useApi(employees); return data ? <Form {...props} list={data} /> : error ? <Modal title="Nhân viên" onClose={props.onClose}><p className="form-error">{error}</p></Modal> : null; }
function Form({ config, toast, person: p, list, onClose, onSaved }: Props & { list: EmployeeList }) {
  const money = can('payroll'); const { form, set } = useForm<EmployeeInput>(() => ({ code: p?.code ?? '', name: p?.name ?? '', phone: p?.phone ?? '', position: p?.position ?? '', team: p?.team ?? '', user_id: p?.user_id ?? '', sales_name: p?.sales_name ?? '', start_day: p?.start_day ?? dayOf(new Date()), end_day: p?.end_day ?? '', contract_end: p?.contract_end ?? '', leave_days: p?.leave_days ?? 12, note: p?.note ?? '', bank_name: p?.bank_name ?? '', bank_account: p?.bank_account ?? '', dependents: p?.dependents ?? 0, insured: p?.insured ?? false, insurance_salary: p?.insurance_salary ?? 0, tax: p?.tax ?? 'none', plan_id: p?.plan_id ?? '' }));
  const [terms, setDraft] = useState<DraftTerms>(draftOf(null)); const { busy, act } = useAct(toast); const taken = new Set(list.rows.filter((r) => r.id !== p?.id).map((r) => r.user_id)); const accounts = list.accounts.filter((a) => a.id === form.user_id || (a.active && !taken.has(a.id))); const text = (key: 'code' | 'name' | 'phone' | 'note' | 'bank_name' | 'bank_account' | 'start_day' | 'end_day' | 'contract_end') => ({ value: form[key], onChange: (e: { target: { value: string } }) => set(key, e.target.value) });
  const submit = (e: FormEvent) => { e.preventDefault(); let id = ''; void act(async () => { id = (await saveEmployee(p?.id, { ...form, ...(!p && money && terms.base > 0 && { terms: { ...terms, from_month: form.start_day.slice(0, 7) } }) })).id; }, p ? 'Đã lưu hồ sơ.' : `Đã thêm ${form.name}.`, () => { onClose(); onSaved?.(id); }); };
  return <Modal sheet title={p ? `Sửa hồ sơ ${p.name}` : 'Thêm nhân viên'} onClose={onClose} footer={<Foot form="employee-form" busy={busy} onClose={onClose} />}><form id="employee-form" className="hr-form" onSubmit={submit}>
    <Field label="Họ tên"><input required autoFocus={!p} maxLength={80} {...text('name')} /></Field>
    <div className="hr-duo"><Pick label="Vị trí" value={form.position} options={config.hr.positions} onChange={(v) => set('position', v)} /><Pick label="Bộ phận" value={form.team} options={config.hr.teams} onChange={(v) => set('team', v)} /></div>
    <div className="hr-duo"><Field label="Điện thoại"><input type="tel" maxLength={30} {...text('phone')} /></Field><Field label="Mã nhân viên"><input maxLength={30} placeholder="Tự đặt" {...text('code')} /></Field></div>
    <div className="hr-duo"><Field label="Ngày vào làm"><input type="date" required {...text('start_day')} /></Field><Field label="Hợp đồng đến" hint="Bỏ trống nếu không thời hạn"><input type="date" {...text('contract_end')} /></Field></div>
    <div className="hr-duo"><Field label="Ngày phép mỗi năm"><input type="number" min="0" max="60" step="0.5" value={form.leave_days ?? 0} onChange={(e) => set('leave_days', e.target.value)} /></Field>{p && <Field label="Ngày làm cuối" hint="Khi nghỉ việc"><input type="date" min={form.start_day} {...text('end_day')} /></Field>}</div>
    {money && <>{!p && <section className="hr-part"><h3>Lương</h3><TermsFields value={terms} onChange={setDraft} /></section>}
      <section className="hr-part"><h3>Hoa hồng</h3><div className="hr-duo"><Field label="Cách tính"><select value={form.plan_id} onChange={(e) => set('plan_id', e.target.value)}><option value="">Không có hoa hồng</option>{list.plans.filter((x) => x.active || x.id === form.plan_id).map((x) => <option key={x.id} value={x.id}>{x.name}</option>)}</select></Field>{(list.sales_names.length > 0 || form.sales_name) && <Field label="Tên trên đơn"><select value={form.sales_name} onChange={(e) => set('sales_name', e.target.value)}><option value="">Chưa chọn</option>{[...new Set([...list.sales_names, form.sales_name].filter(Boolean))].map((n) => <option key={n}>{n}</option>)}</select></Field>}</div></section>
      <section className="hr-part"><h3>Tài khoản đăng nhập</h3><Field label="Tài khoản" hint={accounts.length ? 'Người này tự chấm công và xem phiếu lương của mình.' : 'Tạo tài khoản ở Cấu hình, rồi quay lại chọn.'}><select value={form.user_id} onChange={(e) => set('user_id', e.target.value)}><option value="">Chưa gắn</option>{accounts.map((a) => <option key={a.id} value={a.id}>{a.name}</option>)}</select></Field></section>
      <section className="hr-part"><h3>Nhận lương</h3><div className="hr-duo"><Field label="Ngân hàng"><input list="hr-banks" maxLength={80} {...text('bank_name')} /></Field><Field label="Số tài khoản"><input inputMode="numeric" maxLength={40} {...text('bank_account')} /></Field></div><datalist id="hr-banks">{BANKS.map(([bin, name]) => <option key={bin} value={name} />)}</datalist></section>
      <section className="hr-part"><h3>Bảo hiểm và thuế</h3><label className="check"><input type="checkbox" checked={form.insured} onChange={(e) => set('insured', e.target.checked)} />Đóng bảo hiểm bắt buộc</label>{form.insured && <Field label="Lương đóng bảo hiểm"><MoneyInput required value={Number(form.insurance_salary)} onChange={(v) => set('insurance_salary', v)} /></Field>}
        <div className="hr-duo"><Field label="Thuế thu nhập cá nhân"><select value={form.tax} onChange={(e) => set('tax', e.target.value as TaxMode)}>{choices(TAX, (name) => name).map(([k, name]) => <option key={k} value={k}>{name}</option>)}</select></Field>{form.tax === 'steps' && <Field label="Số người phụ thuộc"><input type="number" min="0" max="20" value={form.dependents ?? 0} onChange={(e) => set('dependents', e.target.value)} /></Field>}</div></section></>}
    <Field label="Ghi chú"><textarea rows={2} maxLength={500} {...text('note')} /></Field></form></Modal>;
}
/** One of the usual answers, or something else. */
function Pick({ label, value, options, onChange }: { label: string; value: string; options: App['hr']['positions']; onChange: (value: string) => void }) {
  const id = 'hr-' + (label === 'Vị trí' ? 'positions' : 'teams'); return <Field label={label}><input list={id} maxLength={60} value={value} onChange={(e) => onChange(e.target.value)} /><datalist id={id}>{options.map((o) => <option key={o} value={o} />)}</datalist></Field>;
}
