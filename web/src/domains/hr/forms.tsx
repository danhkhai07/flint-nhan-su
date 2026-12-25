// Dialogs of the staff pages: a day of somebody, a shift, leave, money beside the wage.
import { useState, type FormEvent, type ReactNode } from 'react';
import { Icon } from '../../kit/icons';
import { Field, Modal, MoneyInput, useForm, type Toast } from '../../kit/ui';
import { useApi } from '../../shared/api';
import type { ExtraKind, LeaveInput, LeaveKind, LeavePart, RecordInput, TimeRecord, Shift, StaffShiftInput, Timesheet } from '../../shared/types.gen';
import { addExtras, askLeave, removeRecord, saveLeave, saveRecord, saveShift, timesheet } from './api';
import { clock } from '../../kit/list';
import { choices, dayMonth, EXTRAS, LEAVES, monthName, num, PARTS, shortShift, span, tint, weekday } from './labels';
import { Remarks, useAct } from './parts';

/** The buttons under a form that is saved by the one with its id. */
export const Foot = ({ form, busy, onClose, label = 'Lưu', children }: { form: string; busy: boolean; onClose: () => void; label?: string; children?: ReactNode }) => <>{children}<button type="button" className="button" onClick={onClose}>Bỏ qua</button><button className="button primary" form={form} disabled={busy}>{label}</button></>;
export function Pills<K extends string>({ value, options, onChange, label }: { value: K; options: [K, string][]; onChange: (value: K) => void; label: string }) {
  return <div className="pills" role="group" aria-label={label}>{options.map(([k, text]) => <button key={k} type="button" aria-pressed={value === k} onClick={() => onChange(k)}>{text}</button>)}</div>;
}

// ---------- the time of one person on one day ----------
interface RecordFormProps { person: string; day: string; shifts: Shift[]; planned: string[]; record?: TimeRecord; offered: number; toast: Toast; onDone: () => void; onCancel?: () => void }
function RecordForm({ person, day, shifts, planned, record: r, offered, toast, onDone, onCancel }: RecordFormProps) {
  const first = shifts.find((s) => s.id === (r ? r.shift_id : planned[0])); const { busy, act } = useAct(toast);
  const { form, set, change } = useForm({ shift_id: first?.id ?? '', in: r ? clock(r.in_at) : first?.start ?? '08:00', out: r ? r.out_at && clock(r.out_at) : first?.end ?? '17:00', overtime: r?.overtime ?? 0, credit: r?.credit === null || r === undefined ? '' : String(r.credit), note: r?.note ?? '' });
  const pick = (id: string) => { const s = shifts.find((x) => x.id === id); change(s && !r ? { shift_id: id, in: s.start, out: s.end } : { shift_id: id }); };
  const submit = (e: FormEvent) => { e.preventDefault(); const data: RecordInput = { ...form, employee_id: person, day, credit: form.credit.trim() === '' ? null : form.credit.replace(',', '.') }; void act(() => saveRecord(r?.id, data), 'Đã ghi giờ công.', onDone); };
  return <form className="hr-time" onSubmit={submit}>
    <div className="pills" role="group" aria-label="Ca">{shifts.filter((s) => s.active || s.id === form.shift_id).map((s) => <button key={s.id} type="button" aria-pressed={form.shift_id === s.id} onClick={() => pick(s.id)}>{shortShift(s.name)}</button>)}<button type="button" aria-pressed={!form.shift_id} onClick={() => pick('')}>Ngoài ca</button></div>
    <div className="hr-trio"><Field label="Giờ vào"><input type="time" required value={form.in} onChange={(e) => set('in', e.target.value)} /></Field><Field label="Giờ ra"><input type="time" value={form.out} onChange={(e) => set('out', e.target.value)} /></Field>
      <Field label="Tăng ca (phút)"><input type="number" min="0" max="960" step="5" value={form.overtime} onChange={(e) => set('overtime', Number(e.target.value))} /></Field></div>
    {offered > 0 && !form.overtime && <button type="button" className="hr-offer" onClick={() => set('overtime', offered)}><Icon name="clock" size={16} />Ở lại {span(offered)}. Tính tăng ca</button>}
    <div className="hr-duo"><Field label="Số công" hint="Bỏ trống để tính theo giờ"><input inputMode="decimal" placeholder="Tự tính" value={form.credit} onChange={(e) => set('credit', e.target.value)} /></Field><Field label="Ghi chú"><input maxLength={200} value={form.note} onChange={(e) => set('note', e.target.value)} /></Field></div>
    <div className="page-actions">{r && <button type="button" className="button danger" disabled={busy} onClick={() => void act(() => removeRecord(r.id), 'Đã xóa lần chấm công.', onDone)}>Xóa</button>}{onCancel && <button type="button" className="button" onClick={onCancel}>Bỏ qua</button>}<button className="button primary" disabled={busy}>Lưu giờ công</button></div></form>;
}

/** Everything about one day of one person. It reads the month, so it stays right after every change. */
export function DaySheet({ person, day, toast, onClose }: { person: string; day: string; toast: Toast; onClose: () => void }) {
  const { data, error } = useApi(timesheet(day.slice(0, 7))); const [open, setOpen] = useState<string | null>(null); const row = data?.rows.find((r) => r.id === person); const d = row?.days.find((x) => x.day === day);
  if (!data || !row || !d) return <Modal title="Giờ công" onClose={onClose}>{error ? <p className="form-error">{error}</p> : <p className="muted" data-wait>{data ? 'Không có giờ công ngày này.' : 'Đang tải…'}</p>}</Modal>;
  const locked = data.closed || day > data.today; const left = d.shifts.filter((id) => !d.records.some((r) => r.shift_id === id)); const name = (t: Timesheet, id: string) => t.shifts.find((s) => s.id === id)?.name ?? 'Ngoài ca'; const adding = open === 'new' || (!d.records.length && !locked && open === null && !d.leave);
  const form = (record?: TimeRecord) => <RecordForm key={(record?.id ?? 'new') + left.join()} person={person} day={day} shifts={data.shifts} planned={left} record={record} offered={record ? d.offered_overtime : 0} toast={toast} onDone={() => setOpen(d.records.length ? '' : null)} onCancel={d.records.length ? () => setOpen('') : undefined} />;
  return <Modal title={row.name} sub={<span className="muted">{weekday(day)}, {dayMonth(day)}</span>} onClose={onClose}>
    <div className="hr-day-top"><strong>{num(d.credit)}<small>công</small></strong><Remarks day={d} /></div>
    {data.closed && <p className="notice">Lương {monthName(data.month).toLowerCase()} đã chốt nên giờ công không sửa được nữa.</p>}{day > data.today && <p className="notice">Chưa đến ngày này.</p>}
    <ul className="hr-records">{d.records.map((r) => <li key={r.id}>{open === r.id ? form(r) : <button type="button" disabled={locked} onClick={() => setOpen(r.id)}><i className={tint(data.shifts, r.shift_id)} /><div><b>{name(data, r.shift_id)}</b><small>{r.source === 'self' ? 'Tự chấm' : 'Quản lý ghi'}{r.note && `, ${r.note}`}</small></div><span>{clock(r.in_at)} → {r.out_at ? clock(r.out_at) : <em className="red">thiếu giờ ra</em>}</span>{!locked && <Icon name="note" size={17} />}</button>}</li>)}</ul>
    {!locked && (adding ? form() : open !== 'new' && <button type="button" className="linkish" onClick={() => setOpen('new')}>Thêm lần chấm công</button>)}</Modal>;
}

// ---------- shifts ----------
function ShiftForm({ shift: s, toast, onDone }: { shift?: Shift; toast: Toast; onDone: () => void }) {
  const { form, set } = useForm<StaffShiftInput>({ name: s?.name ?? '', start: s?.start ?? '08:00', end: s?.end ?? '17:00', rest: s?.rest ?? 60, credit: s?.credit ?? 1, active: s?.active ?? true }); const { busy, act } = useAct(toast);
  return <form className="hr-time" onSubmit={(e) => { e.preventDefault(); void act(() => saveShift(s?.id, form), 'Đã lưu ca.', onDone); }}>
    <Field label="Tên ca"><input required autoFocus maxLength={40} placeholder="Ca sáng" value={form.name} onChange={(e) => set('name', e.target.value)} /></Field>
    <div className="hr-four"><Field label="Từ"><input type="time" required value={form.start} onChange={(e) => set('start', e.target.value)} /></Field><Field label="Đến"><input type="time" required value={form.end} onChange={(e) => set('end', e.target.value)} /></Field><Field label="Nghỉ (phút)"><input type="number" min="0" max="600" value={form.rest ?? 0} onChange={(e) => set('rest', e.target.value)} /></Field><Field label="Tính công"><input type="number" min="0.25" max="3" step="0.25" value={form.credit ?? 1} onChange={(e) => set('credit', e.target.value)} /></Field></div>
    {s && <p className="muted small">Đổi giờ chỉ áp dụng từ ngày mai. Những ngày đã làm giữ giờ cũ.</p>}
    <div className="page-actions">{s && <button type="button" className="button danger" disabled={busy} onClick={() => void act(() => saveShift(s.id, { ...form, active: false }), `Đã ngưng dùng ${s.name}.`, onDone)}>Ngưng dùng</button>}<button type="button" className="button" onClick={onDone}>Bỏ qua</button><button className="button primary" disabled={busy}>Lưu ca</button></div></form>;
}
export function Shifts({ shifts, toast, onClose }: { shifts: Shift[]; toast: Toast; onClose: () => void }) {
  const used = shifts.filter((s) => s.active); const [open, setOpen] = useState<string>(used.length ? '' : 'new');
  return <Modal title="Các ca làm" onClose={onClose}><ul className="hr-records">{used.map((s) => <li key={s.id}>{open === s.id ? <ShiftForm shift={s} toast={toast} onDone={() => setOpen('')} /> : <button type="button" onClick={() => setOpen(s.id)}><i className={tint(shifts, s.id)} /><div><b>{s.name}</b><small>{s.rest ? `Nghỉ ${span(s.rest)}, tính` : 'Tính'} {num(s.credit)} công</small></div><span>{s.start} → {s.end}</span><Icon name="note" size={17} /></button>}</li>)}</ul>
    {open === 'new' ? <ShiftForm toast={toast} onDone={() => setOpen('')} /> : <button type="button" className="linkish" onClick={() => setOpen('new')}>Thêm ca</button>}</Modal>;
}

// ---------- leave ----------
/** Without people somebody asks for themselves. */
export function LeaveForm({ people, person = '', today, day, toast, onClose }: { people?: { id: string; name: string }[]; person?: string; today: string; day?: string; toast: Toast; onClose: () => void }) {
  const { form, set, change } = useForm<LeaveInput>({ employee_id: person, kind: 'annual', part: 'day', from_day: day ?? today, to_day: day ?? today, reason: '' }); const { busy, act } = useAct(toast); const single = form.part !== 'day';
  const submit = (e: FormEvent) => { e.preventDefault(); void act(() => people ? saveLeave(form) : askLeave(form), people ? 'Đã ghi ngày nghỉ.' : 'Đã gửi đơn nghỉ cho quản lý.', onClose); };
  return <Modal title={people ? 'Ghi ngày nghỉ' : 'Xin nghỉ'} onClose={onClose} footer={<Foot form="leave-form" busy={busy} onClose={onClose} label={people ? 'Lưu' : 'Gửi đơn'} />}><form id="leave-form" className="hr-form" onSubmit={submit}>
    {people && <Field label="Nhân viên"><select required value={form.employee_id} onChange={(e) => set('employee_id', e.target.value)}><option value="">Chọn nhân viên</option>{people.map((p) => <option key={p.id} value={p.id}>{p.name}</option>)}</select></Field>}
    <div className="field"><span>Loại nghỉ</span><Pills<LeaveKind> label="Loại nghỉ" value={form.kind} options={choices(LEAVES, ([name]) => name)} onChange={(kind) => set('kind', kind)} /></div>
    <div className="field"><span>Nghỉ</span><Pills<LeavePart> label="Nghỉ" value={form.part} options={choices(PARTS, (name) => name)} onChange={(part) => change({ part, ...(part !== 'day' && { to_day: form.from_day }) })} /></div>
    <div className="hr-duo"><Field label={single ? 'Ngày' : 'Từ ngày'}><input type="date" required value={form.from_day} onChange={(e) => change({ from_day: e.target.value, ...((single || form.to_day < e.target.value) && { to_day: e.target.value }) })} /></Field>{!single && <Field label="Đến hết ngày"><input type="date" required min={form.from_day} value={form.to_day} onChange={(e) => set('to_day', e.target.value)} /></Field>}</div>
    <Field label="Lý do"><input maxLength={300} value={form.reason} onChange={(e) => set('reason', e.target.value)} /></Field></form></Modal>;
}

// ---------- bonus, cut, advance ----------
export function ExtraForm({ people, picked = [], month, today, kind = 'advance', toast, onClose }: { people: { id: string; name: string }[]; picked?: string[]; month: string; today: string; kind?: ExtraKind; toast: Toast; onClose: () => void }) {
  const { form, set } = useForm({ kind, label: '', amount: 0, day: today.startsWith(month) ? today : month + '-01', employee_ids: picked }); const { busy, act } = useAct(toast); const one = picked.length === 1; const all = form.employee_ids.length === people.length;
  const toggle = (id: string) => set('employee_ids', form.employee_ids.includes(id) ? form.employee_ids.filter((x) => x !== id) : [...form.employee_ids, id]);
  return <Modal title={`${EXTRAS[form.kind]}, ${monthName(month).toLowerCase()}`} onClose={onClose} footer={<Foot form="extra-form" busy={busy || !form.employee_ids.length || !form.amount} onClose={onClose} />}><form id="extra-form" className="hr-form" onSubmit={(e) => { e.preventDefault(); void act(() => addExtras({ ...form, month }), `Đã ghi ${EXTRAS[form.kind].toLowerCase()}${form.employee_ids.length > 1 ? ` cho ${form.employee_ids.length} người` : ''}.`, onClose); }}>
    <Pills<ExtraKind> label="Loại" value={form.kind} options={choices(EXTRAS, (name) => name)} onChange={(k) => set('kind', k)} />
    <div className="hr-duo"><Field label={people.length > 1 && !one ? 'Số tiền mỗi người' : 'Số tiền'}><MoneyInput required autoFocus value={form.amount} onChange={(v) => set('amount', v)} /></Field><Field label="Ngày"><input type="date" value={form.day} onChange={(e) => set('day', e.target.value)} /></Field></div>
    <Field label="Nội dung"><input maxLength={80} placeholder={EXTRAS[form.kind]} value={form.label} onChange={(e) => set('label', e.target.value)} /></Field>
    {!one && <div className="field"><span>Nhân viên</span><div className="hr-people"><button type="button" className="linkish" onClick={() => set('employee_ids', all ? [] : people.map((p) => p.id))}>{all ? 'Bỏ chọn' : 'Chọn tất cả'}</button>{people.map((p) => <label key={p.id} className="check"><input type="checkbox" checked={form.employee_ids.includes(p.id)} onChange={() => toggle(p.id)} />{p.name}</label>)}</div></div>}</form></Modal>;
}
