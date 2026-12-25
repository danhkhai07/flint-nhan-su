// The roster of a week. Pick a shift and paint it over the days, or touch a day to choose. A phone shows one day at a time.
import { useEffect, useRef, useState } from 'react';
import { Icon } from '../../kit/icons';
import { Drop, PageHead, type PageProps } from '../../kit/ui';
import { message, useApi } from '../../shared/api';
import type { RosterCell, RosterRow, RosterView, Shift } from '../../shared/types.gen';
import { arrange, copyWeek, roster } from './api';
import { Shifts } from './forms';
import { dayMonth, dayOf, LEAVES, leaveLetter, num, plusDays, shortShift, tint, weekShort } from './labels';
import { Face, ShiftChip, useAct, Waiting } from './parts';

const at = (id: string, day: string) => id + ' ' + day;
const same = (a: string[], b: string[]) => a.length === b.length && a.every((x) => b.includes(x));
const teams = (rows: RosterRow[]) => { const out = new Map<string, RosterRow[]>(); for (const r of rows) out.set(r.team, [...(out.get(r.team) ?? []), r]); return [...out]; };

export default function Roster({ toast }: PageProps) {
  const [week, setWeek] = useState(''); const { data, error } = useApi(roster(week)); const [setup, setSetup] = useState(false); const [brush, setBrush] = useState(''); const [open, setOpen] = useState(''); const [day, setDay] = useState(dayOf(new Date()));
  const [draft, setDraft] = useState<Record<string, string[]>>({}); const waiting = useRef(new Map<string, { employee_id: string; day: string; shifts: string[] }>()); const timer = useRef<number | undefined>(undefined); const painting = useRef<boolean | null>(null); const { busy, act } = useAct(toast);
  // Changes show at once and go to the server together, a moment after the last one.
  const send = async () => { clearTimeout(timer.current); timer.current = undefined; const changes = [...waiting.current.values()]; if (!changes.length) return; waiting.current.clear(); try { await arrange({ changes }); } catch (e) { toast(message(e), 'error'); setDraft({}); } };
  const last = useRef(send); last.current = send; useEffect(() => () => void last.current(), []);
  useEffect(() => { if (data && !waiting.current.size) setDraft((d) => Object.fromEntries(Object.entries(d).filter(([key, list]) => !data.rows.some((r) => r.cells.some((c, i) => at(r.id, data.days[i]?.day ?? '') === key && same(c.shifts, list)))))); }, [data]);
  useEffect(() => { const up = () => { painting.current = null; }; window.addEventListener('pointerup', up); window.addEventListener('pointercancel', up); return () => { window.removeEventListener('pointerup', up); window.removeEventListener('pointercancel', up); }; }, []);
  if (!data) return <><PageHead title="Lịch ca" />{error ? <p className="form-error">{error}</p> : <Waiting />}</>;
  const shifts = data.shifts.filter((s) => s.active); const shown = (r: RosterRow, i: number) => draft[at(r.id, data.days[i]!.day)] ?? r.cells[i]!.shifts;
  const put = (r: RosterRow, i: number, list: string[]) => { const d = data.days[i]!.day; const key = at(r.id, d); setDraft((x) => ({ ...x, [key]: list })); waiting.current.set(key, { employee_id: r.id, day: d, shifts: list }); clearTimeout(timer.current); timer.current = window.setTimeout(() => void send(), 500); };
  const toggle = (r: RosterRow, i: number, id: string, on = !shown(r, i).includes(id)) => { const now = shown(r, i); if (now.includes(id) !== on) put(r, i, on ? data.shifts.filter((s) => s.id === id || now.includes(s.id)).map((s) => s.id) : now.filter((x) => x !== id)); };
  const paint = (r: RosterRow, i: number, start: boolean) => { if (r.cells[i]!.off) return; if (brush === 'none') { if (start) painting.current = false; if (shown(r, i).length) put(r, i, []); return; } if (start) painting.current = !shown(r, i).includes(brush); if (painting.current !== null) toggle(r, i, brush, painting.current); };
  const go = (n: number) => { void send(); const to = plusDays(data.from, n * 7); setWeek(to); setDay(to); setOpen(''); }; const end = data.days[6]!.day; const home = data.days.some((d) => d.day === data.today); const active = Math.max(0, data.days.findIndex((d) => d.day === day));
  const total = (i: number) => data.rows.filter((r) => shown(r, i).length).length; const minutes = (r: RosterRow) => data.days.reduce((n, _, i) => n + shown(r, i).reduce((m, id) => m + length(data.shifts.find((s) => s.id === id)), 0), 0);
  return <><PageHead title="Lịch ca"><button type="button" className="button" onClick={() => setSetup(true)}><Icon name="clock" size={18} />Các ca</button>{data.before && <button type="button" className="button" disabled={busy} onClick={() => void act(() => copyWeek({ from: plusDays(data.from, -7), to: data.from }), ({ count }) => count ? `Đã chép ${count} ngày từ tuần trước.` : 'Tuần này đã có đủ lịch.')}><Icon name="copy" size={18} />Chép tuần trước</button>}</PageHead>
    <section className="list hr-roster"><div className="hr-tools"><div className="hr-move"><button type="button" className="icon-btn" aria-label="Tuần trước" onClick={() => go(-1)}><Icon name="back" /></button><b>{dayMonth(data.from)} đến {dayMonth(end)}</b><button type="button" className="icon-btn" aria-label="Tuần sau" onClick={() => go(1)}><Icon name="next" /></button>{!home && <button type="button" className="button compact" onClick={() => { void send(); setWeek(''); setDay(data.today); }}>Tuần này</button>}</div>
      {shifts.length > 0 && data.rows.length > 0 && <div className="hr-brushes" role="group" aria-label="Chọn ca rồi quét lên lịch">{shifts.map((s) => <button key={s.id} type="button" className={'hr-shift ' + tint(data.shifts, s.id)} aria-pressed={brush === s.id} onClick={() => { setBrush(brush === s.id ? '' : s.id); setOpen(''); }}><b>{shortShift(s.name)}</b><small>{s.start}–{s.end}</small></button>)}<button type="button" className="hr-shift none" aria-pressed={brush === 'none'} onClick={() => { setBrush(brush === 'none' ? '' : 'none'); setOpen(''); }}><b>Xóa ca</b></button></div>}</div>
      {!data.rows.length ? <div className="list-none"><span><Icon name="users" size={26} /></span><b>Chưa có nhân viên</b><p>Thêm nhân viên trước, rồi xếp ca cho họ ở đây.</p></div> : !shifts.length ? <div className="list-none"><span><Icon name="clock" size={26} /></span><b>Chưa có ca nào</b><p>Đặt giờ các ca trước, rồi quét lên lịch của từng người.</p><button type="button" className="button primary" onClick={() => setSetup(true)}>Thêm ca</button></div> : <>
        <p className="hr-hint">{brush === 'none' ? 'Quét lên những ô cần xóa.' : brush ? 'Quét lên các ngày để xếp ca này. Quét lại để bỏ.' : 'Chọn một ca ở trên rồi quét lên lịch, hoặc bấm vào từng ô.'}</p>
        <div className="hr-days" role="group" aria-label="Chọn ngày">{data.days.map((d, i) => <button key={d.day} type="button" aria-pressed={active === i} className={d.day === data.today ? 'is-today' : ''} onClick={() => setDay(d.day)}><small>{weekShort(d.day)}</small><b>{Number(d.day.slice(8))}</b><i>{total(i) || ''}</i></button>)}</div>
        <div className={'hr-week' + (brush ? ' painting' : '')} style={{ '--on': active } as React.CSSProperties}>
          <div className="hr-line head"><span />{data.days.map((d, i) => <span key={d.day} className={(d.day === data.today ? 'is-today ' : '') + (d.rest || d.holiday ? 'rest' : '')} title={d.holiday}><small>{weekShort(d.day)}</small><b>{Number(d.day.slice(8))}</b><em>{d.holiday || (total(i) ? `${total(i)} người` : '')}</em></span>)}</div>
          {teams(data.rows).map(([team, rows]) => <div key={team}>{team && <p className="hr-team">{team}</p>}{rows.map((r) => <div key={r.id} className="hr-line"><div className="hr-who"><Face name={r.name} /><div><b>{r.name}</b><small>{num(minutes(r) / 60)} giờ</small></div></div>
            {r.cells.map((c, i) => <Cell key={data.days[i]!.day} cell={c} list={shown(r, i)} shifts={data.shifts} view={data} i={i} on={active === i} label={`${r.name}, ${dayMonth(data.days[i]!.day)}`} open={open === at(r.id, data.days[i]!.day)} onToggle={(id) => toggle(r, i, id)}
              onPress={() => brush ? paint(r, i, true) : !c.off && setOpen(open === at(r.id, data.days[i]!.day) ? '' : at(r.id, data.days[i]!.day))} onOver={() => { if (brush && painting.current !== null) paint(r, i, false); }} onClose={() => setOpen('')} />)}</div>)}</div>)}</div></>}</section>
    {setup && <Shifts shifts={data.shifts} toast={toast} onClose={() => setSetup(false)} />}</>;
}
const clockOf = (t: string) => Number(t.slice(0, 2)) * 60 + Number(t.slice(3)); const length = (s?: Shift) => { if (!s) return 0; const n = clockOf(s.end) - clockOf(s.start); return (n <= 0 ? n + 1440 : n) - s.rest; };

interface CellProps { cell: RosterCell; list: string[]; shifts: Shift[]; view: RosterView; i: number; on: boolean; label: string; open: boolean; onPress: () => void; onOver: () => void; onToggle: (id: string) => void; onClose: () => void }
function Cell({ cell: c, list, shifts, view, i, on, label, open, onPress, onOver, onToggle, onClose }: CellProps) {
  const box = useRef<HTMLDivElement>(null); const d = view.days[i]!; const used = shifts.filter((s) => s.active);
  useEffect(() => { if (!open) return undefined; const away = (e: Event) => { if (!box.current?.contains(e.target as Node)) onClose(); }; const esc = (e: KeyboardEvent) => e.key === 'Escape' && onClose(); document.addEventListener('pointerdown', away); window.addEventListener('keydown', esc); return () => { document.removeEventListener('pointerdown', away); window.removeEventListener('keydown', esc); }; }, [open]);
  const leave = c.leave && <span className={'hr-off' + (c.asked ? ' asked' : '')} title={LEAVES[c.leave][0]}>{leaveLetter(c.leave, c.part)}{c.asked && '?'}</span>;
  return <div ref={box} className={'hr-cell' + (d.day === view.today ? ' is-today' : '') + (d.rest || d.holiday ? ' rest' : '') + (c.off ? ' off' : '') + (on ? ' on' : '') + (list.length ? ' full' : '')}>
    <button type="button" className="hr-spot" aria-label={label} aria-expanded={open} disabled={c.off} onPointerDown={(e) => { if (e.button) return; e.currentTarget.releasePointerCapture?.(e.pointerId); onPress(); }} onPointerEnter={onOver} onKeyDown={(e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); onPress(); } }}>{leave}{list.map((id) => <ShiftChip key={id} id={id} shifts={shifts} />)}{!list.length && !leave && !c.off && <Icon name="plus" size={15} />}</button>
    <div className="hr-cell-day">{leave}{!c.off && used.map((s) => <button key={s.id} type="button" className={'hr-shift ' + tint(shifts, s.id)} aria-pressed={list.includes(s.id)} onClick={() => onToggle(s.id)}><b>{shortShift(s.name)}</b></button>)}</div>
    {open && <Drop className="hr-choose" role="group" aria-label={'Ca của ' + label}>{used.map((s) => <button key={s.id} type="button" aria-pressed={list.includes(s.id)} onClick={() => onToggle(s.id)}><i className={tint(shifts, s.id)}>{list.includes(s.id) && <Icon name="check" size={14} />}</i><b>{s.name}</b><small>{s.start}–{s.end}</small></button>)}</Drop>}</div>;
}
