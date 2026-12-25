// The settings of the staff pages. Each part keeps its own changes and saves only those.
import { useState, type ReactNode } from 'react';
import { Icon } from '../../kit/icons';
import { Field, MoneyInput } from '../../kit/ui';
import { useApi } from '../../shared/api';
import type { HR } from '../../shared/types.gen';
import { Words, type SectionBase } from '../access/Section';
import { mine, saveRules } from './api';
import { WEEK } from './labels';
import { useAct } from './parts';

type Set = <K extends keyof HR>(key: K, value: HR[K]) => void;
function Part({ title, note, config, toast, onSaved, children }: SectionBase & { title: string; note?: string; children: (form: HR, set: Set) => ReactNode }) {
  const [draft, setDraft] = useState<Partial<HR>>({}); const { busy, act } = useAct(toast);
  return <section className="setting"><h2>{title}</h2>{note && <p className="muted">{note}</p>}<div className="form-grid">{children({ ...config.hr, ...draft }, (k, v) => setDraft((d) => ({ ...d, [k]: v })))}</div>{Object.keys(draft).length > 0 && <div className="page-actions"><button type="button" className="button" onClick={() => setDraft({})}>Bỏ thay đổi</button><button type="button" className="button primary" disabled={busy} onClick={() => void act(async () => { await saveRules(draft); await onSaved(); setDraft({}); }, 'Đã lưu cấu hình.')}>Lưu</button></div>}</section>;
}
type NumberKey = { [K in keyof HR]: HR[K] extends number ? K : never }[keyof HR];
const Num = ({ form, set, k, label, hint, max = 1000, step = 1, min = 0 }: { form: HR; set: Set; k: NumberKey; label: string; hint?: string; max?: number; step?: number; min?: number }) => <Field label={label} hint={hint}><input type="number" min={min} max={max} step={step} value={form[k]} onChange={(e) => set(k, Number(e.target.value))} /></Field>;
const Cash = ({ form, set, k, label }: { form: HR; set: Set; k: NumberKey; label: string }) => <Field label={label}><MoneyInput value={form[k]} onChange={(v) => set(k, v)} /></Field>;

function Networks({ form, set }: { form: HR; set: Set }) {
  const { data } = useApi(mine); const here = data?.address; const known = here && form.networks.includes(here);
  return <><Words label="Chỉ chấm công từ mạng" hint="Bỏ trống thì chấm được ở bất cứ đâu. Mở trang này bằng wifi của cửa hàng rồi thêm mạng đang dùng." value={form.networks} onChange={(v) => set('networks', v)} />{here && !known && <button type="button" className="linkish wide" onClick={() => set('networks', [...form.networks, here])}>Thêm mạng đang dùng ({here})</button>}</>;
}
export default function HrSettings(common: SectionBase) {
  return <>
    <Part title="Vị trí và bộ phận" {...common}>{(f, set) => <><Words label="Vị trí" value={f.positions} onChange={(v) => set('positions', v)} /><Words label="Bộ phận" value={f.teams} onChange={(v) => set('teams', v)} /></>}</Part>
    <Part title="Tính công" {...common}>{(f, set) => <><Num {...{ form: f, set }} k="standardDays" label="Công chuẩn mỗi tháng" hint="0 là mọi ngày trừ ngày nghỉ tuần" max={31} step={0.5} /><Num {...{ form: f, set }} k="dayHours" label="Giờ của một công" min={1} max={24} step={0.5} />
      <Num {...{ form: f, set }} k="grace" label="Bỏ qua trễ, về sớm (phút)" max={120} /><Num {...{ form: f, set }} k="overtimeFrom" label="Ở lại từ (phút) mới là tăng ca" max={240} />
      <div className="field wide"><span>Ngày nghỉ hằng tuần</span><div className="pills">{[1, 2, 3, 4, 5, 6, 0].map((d) => <button key={d} type="button" aria-pressed={f.restDays.includes(d)} onClick={() => set('restDays', f.restDays.includes(d) ? f.restDays.filter((x) => x !== d) : [...f.restDays, d])}>{WEEK[d]}</button>)}</div></div></>}</Part>
    <Part title="Tự chấm công" {...common}>{(f, set) => <><label className="check wide"><input type="checkbox" checked={f.selfPunch} onChange={(e) => set('selfPunch', e.target.checked)} />Nhân viên tự chấm công trên điện thoại</label>{f.selfPunch && <Networks form={f} set={set} />}<label className="check wide"><input type="checkbox" checked={f.showEarned} onChange={(e) => set('showEarned', e.target.checked)} />Cho nhân viên xem hoa hồng trong tháng của mình</label></>}</Part>
    <Part title="Ngày lễ" note="Ngày lễ được hưởng đủ công. Đi làm thì tính thêm theo tỷ lệ ngày lễ." {...common}>{(f, set) => <div className="wide hr-holidays">{f.holidays.map((h, i) => { const change = (v: Partial<HR['holidays'][number]>) => set('holidays', f.holidays.map((x, j) => j === i ? { ...x, ...v } : x)); return <div key={i}><input type="date" aria-label="Ngày" value={h.day} onChange={(e) => change({ day: e.target.value })} /><input aria-label="Tên ngày lễ" maxLength={60} value={h.label} onChange={(e) => change({ label: e.target.value })} /><button type="button" className="icon-btn" aria-label={'Bỏ ' + h.label} onClick={() => set('holidays', f.holidays.filter((_, j) => j !== i))}><Icon name="close" size={16} /></button></div>; })}<button type="button" className="linkish" onClick={() => set('holidays', [...f.holidays, { day: '', label: '' }])}>Thêm ngày lễ</button></div>}</Part>
    <Part title="Tiền tăng ca" note="Phần trăm so với lương giờ bình thường." {...common}>{(f, set) => <><Num {...{ form: f, set }} k="overtimePct" label="Ngày thường (%)" /><Num {...{ form: f, set }} k="restPct" label="Ngày nghỉ tuần (%)" /><Num {...{ form: f, set }} k="holidayPct" label="Ngày lễ (%)" /><Num {...{ form: f, set }} k="payDay" label="Ngày trả lương" hint="Của tháng sau" min={1} max={31} /></>}</Part>
    <Part title="Bảo hiểm và thuế" note="Mức đang điền theo quy định cuối năm 2026. Hỏi kế toán khi luật thay đổi." {...common}>{(f, set) => <><Num {...{ form: f, set }} k="socialPct" label="Bảo hiểm xã hội (%)" max={50} step={0.1} /><Num {...{ form: f, set }} k="healthPct" label="Bảo hiểm y tế (%)" max={50} step={0.1} /><Num {...{ form: f, set }} k="jobPct" label="Bảo hiểm thất nghiệp (%)" max={50} step={0.1} /><Num {...{ form: f, set }} k="employerPct" label="Cửa hàng đóng (%)" max={50} step={0.1} />
      <Cash {...{ form: f, set }} k="insuranceCap" label="Lương đóng xã hội, y tế tối đa" /><Cash {...{ form: f, set }} k="jobCap" label="Lương đóng thất nghiệp tối đa" /><Cash {...{ form: f, set }} k="selfRelief" label="Giảm trừ bản thân" /><Cash {...{ form: f, set }} k="dependentRelief" label="Giảm trừ mỗi người phụ thuộc" />
      <Num {...{ form: f, set }} k="flatPct" label="Thuế một mức (%)" max={50} step={0.1} /><Cash {...{ form: f, set }} k="flatFrom" label="Chỉ khấu trừ khi trả từ" /></>}</Part></>;
}
