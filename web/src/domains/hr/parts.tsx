// Pieces that several staff pages are made of.
import { useEffect, useState, type ReactNode } from 'react';
import { Icon } from '../../kit/icons';
import type { Toast } from '../../kit/ui';
import { message, refresh } from '../../shared/api';
import type { DayView, LeaveKind, LeavePart, LeaveRow, Presence, Shift } from '../../shared/types.gen';
import { answerLeave } from './api';
import { dayMonth, hours, LEAVES, monthName, num, PARTS, plusDays, plusMonths, PRESENCE, range, shortShift, span, tint, weekday } from './labels';

/** Does something on the server, says how it went, and tells whether it is still going on. */
export function useAct(toast: Toast) {
  const [busy, setBusy] = useState(false);
  const act = async <T,>(work: () => Promise<T>, done: string | ((reply: T) => string), after?: () => void) => {
    setBusy(true);
    try { const reply = await work(); toast(typeof done === 'string' ? done : done(reply)); after?.(); return true; } catch (e) { toast(message(e), 'error'); return false; } finally { setBusy(false); }
  };
  return { busy, act };
}

/** Who is here changes by itself, so an open page looks again every minute and when it comes back into view. */
export function useFresh() {
  useEffect(() => {
    const again = () => { if (document.visibilityState === 'visible') refresh(); }; const t = setInterval(again, 60000);
    document.addEventListener('visibilitychange', again); return () => { clearInterval(t); document.removeEventListener('visibilitychange', again); };
  }, []);
}

const Step = ({ label, back, onClick, disabled }: { label: string; back?: boolean; onClick: () => void; disabled?: boolean }) => <button type="button" className="icon-btn" aria-label={label} title={label} disabled={disabled} onClick={onClick}><Icon name={back ? 'back' : 'next'} /></button>;
export const MonthPick = ({ value, now, onChange }: { value: string; now: string; onChange: (month: string) => void }) => <div className="hr-move"><Step back label="Tháng trước" onClick={() => onChange(plusMonths(value, -1))} /><b>{monthName(value)}</b><Step label="Tháng sau" disabled={value >= now} onClick={() => onChange(plusMonths(value, 1))} /></div>;
export const DayPick = ({ value, today, onChange }: { value: string; today: string; onChange: (day: string) => void }) => <div className="hr-move"><Step back label="Ngày trước" onClick={() => onChange(plusDays(value, -1))} /><label><b>{value === today ? 'Hôm nay' : weekday(value)}, {dayMonth(value)}</b><input type="date" aria-label="Chọn ngày" value={value} max={today} onClick={(e) => { try { e.currentTarget.showPicker(); } catch { /* typed instead */ } }} onChange={(e) => e.target.value && onChange(e.target.value)} /></label><Step label="Ngày sau" disabled={value >= today} onClick={() => onChange(plusDays(value, 1))} /></div>;

const initials = (name: string) => { const w = name.trim().split(/\s+/); return ((w.at(-2)?.charAt(0) ?? '') + (w.at(-1)?.charAt(0) ?? '')).toUpperCase(); };
export const Face = ({ name, state }: { name: string; state?: Presence }) => <i className={'hr-face' + (state ? ' ' + PRESENCE[state][1] : '')} aria-hidden="true">{initials(name)}</i>;
export const Who = ({ name, sub, state, tag }: { name: string; sub?: ReactNode; state?: Presence; tag?: ReactNode }) => <div className="hr-who"><Face name={name} state={state} /><div><b>{name}</b>{tag}{sub && <small>{sub}</small>}</div></div>;
export const Here = ({ state }: { state: Presence }) => <span className={'hr-state ' + PRESENCE[state][1]}>{PRESENCE[state][0]}</span>;

export function ShiftChip({ id, shifts, full }: { id: string; shifts: Shift[]; full?: boolean }) {
  const s = shifts.find((x) => x.id === id); if (!s) return null;
  return <span className={'hr-shift ' + tint(shifts, id)} title={`${s.name}, ${hours(s)}`}><b>{shortShift(s.name)}</b>{full && <small>{s.start}–{s.end}</small>}</span>;
}
export const leaveText = (kind: LeaveKind, part: LeavePart) => LEAVES[kind][0] + (part === 'day' ? '' : ', ' + PARTS[part].toLowerCase());

/** What is worth saying about a day besides its hours. */
export function remarks(d: DayView): [text: string, tone: string][] {
  const out: [string, string][] = [];
  if (d.late) out.push([`Trễ ${span(d.late)}`, 'red']); if (d.early) out.push([`Về sớm ${span(d.early)}`, 'red']);
  if (d.overtime) out.push([`Tăng ca ${span(d.overtime)}`, 'good']); if (d.offered_overtime) out.push([`Ở lại ${span(d.offered_overtime)}, chưa duyệt`, 'amber']);
  if (d.leave) out.push([LEAVES[d.leave][0] + (d.leave_of < 1 ? ', nửa ngày' : ''), 'amber']); if (d.holiday) out.push([d.holiday, 'gray']);
  return out;
}
export const Remarks = ({ day }: { day: DayView }) => <span className="hr-remarks">{remarks(day).map(([text, tone]) => <em key={text} className={tone}>{text}</em>)}</span>;

/** One request for leave with its two answers. */
export function Request({ leave: l, toast, onOpen }: { leave: LeaveRow; toast: Toast; onOpen?: () => void }) {
  const { busy, act } = useAct(toast);
  const answer = (granted: boolean) => { const note = granted ? '' : window.prompt(`Không duyệt đơn của ${l.name}. Lý do (không bắt buộc):`); if (note !== null) void act(() => answerLeave(l.id, { granted, note }), granted ? `Đã duyệt cho ${l.name} nghỉ.` : 'Đã trả lời đơn nghỉ.'); };
  return <li data-key={l.id} className="hr-request"><button type="button" className="hr-plain" onClick={onOpen} disabled={!onOpen}><Who name={l.name} sub={<>{range(l.from_day, l.to_day)}, {num(l.days)} ngày. {leaveText(l.kind, l.part)}{l.kind === 'annual' && `, còn ${num(l.left)} ngày phép`}</>} />{l.reason && <p>{l.reason}</p>}</button>
    <div><button type="button" className="button compact" disabled={busy} onClick={() => answer(false)}>Từ chối</button><button type="button" className="button compact primary" disabled={busy} onClick={() => answer(true)}>Duyệt</button></div></li>;
}

export const Waiting = () => <div className="home-wait" data-wait aria-label="Đang tải"><i /><i /><i /></div>;
/** A share of something, as a bar. */
export const Bar = ({ value, of, tone = '' }: { value: number; of: number; tone?: string }) => <i className={'hr-bar ' + tone} aria-hidden="true"><span style={{ width: Math.min(100, of > 0 ? Math.max(value > 0 ? 2 : 0, value / of * 100) : 0) + '%' }} /></i>;
