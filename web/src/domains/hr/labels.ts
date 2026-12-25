import { fmtMoney } from '../../shared/format';
import type { Basis, ExtraKind, LeaveKind, LeavePart, PayKind, Presence, Shift, TaxMode } from '../../shared/types.gen';

export const LEAVES: Record<LeaveKind, [name: string, letter: string]> = { annual: ['Phép năm', 'P'], personal: ['Việc riêng có lương', 'R'], sick: ['Nghỉ ốm', 'O'], unpaid: ['Không lương', 'KL'] };
export const PARTS: Record<LeavePart, string> = { day: 'Cả ngày', morning: 'Buổi sáng', afternoon: 'Buổi chiều' };
export const PRESENCE: Record<Presence, [name: string, tone: string]> = { overdue: ['Chưa đến', 'red'], missing: ['Vắng', 'red'], here: ['Đang làm', 'on'], expected: ['Sắp vào ca', 'gray'], done: ['Đã về', 'done'], away: ['Nghỉ phép', 'amber'], off: ['Không có ca', 'gray'] };
export const PAY: Record<PayKind, [name: string, per: string]> = { month: ['Theo tháng', 'tháng'], day: ['Theo ngày', 'ngày'], hour: ['Theo giờ', 'giờ'] };
export const TAX: Record<TaxMode, string> = { none: 'Không khấu trừ', steps: 'Lũy tiến, hợp đồng từ 3 tháng', flat: 'Một mức, hợp đồng dưới 3 tháng' };
export const BASES: Record<Basis, string> = { revenue: 'Doanh số bán', margin: 'Lãi gộp', labour: 'Tiền công sửa xe', advised: 'Phiếu sửa đã nhận', typed: 'Số nhập tay' };
export const EXTRAS: Record<ExtraKind, string> = { bonus: 'Thưởng', cut: 'Khấu trừ', advance: 'Tạm ứng' };
export const choices = <K extends string, V>(of: Record<K, V>, name: (v: V) => string) => (Object.entries(of) as [K, V][]).map(([k, v]): [K, string] => [k, name(v)]);

/** Up to two decimals: 25,5 */
export const num = (n: number) => n.toLocaleString('vi-VN', { maximumFractionDigits: 2 });
export const short = (n: number) => { const of = (v: number, d: number) => v.toLocaleString('vi-VN', { maximumFractionDigits: d }); return Math.abs(n) >= 1e9 ? of(n / 1e9, 2) + ' tỷ' : Math.abs(n) >= 1e6 ? of(n / 1e6, 1) + ' tr' : fmtMoney(n); };
/** 95 -> 1 giờ 35 phút */
export const span = (minutes: number) => { const h = Math.floor(minutes / 60); const m = minutes % 60; return [h && `${h} giờ`, (m || !h) && `${m} phút`].filter(Boolean).join(' '); };

// ---------- days and months ----------
const pad = (n: number) => String(n).padStart(2, '0');
export const dateOf = (day: string) => new Date(day + 'T00:00:00');
export const dayOf = (d: Date) => `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
export const plusDays = (day: string, n: number) => { const d = dateOf(day); d.setDate(d.getDate() + n); return dayOf(d); };
export const plusMonths = (month: string, n: number) => { const d = dateOf(month + '-01'); d.setMonth(d.getMonth() + n); return dayOf(d).slice(0, 7); };
/** 2026-12-24 -> 24/12 */
export const dayMonth = (day: string) => `${day.slice(8)}/${day.slice(5, 7)}`;
export const monthName = (month: string, year = true) => `Tháng ${Number(month.slice(5))}${year ? ', ' + month.slice(0, 4) : ''}`;
export const WEEK = ['CN', 'T2', 'T3', 'T4', 'T5', 'T6', 'T7'];
const WEEKDAYS = ['Chủ nhật', 'Thứ hai', 'Thứ ba', 'Thứ tư', 'Thứ năm', 'Thứ sáu', 'Thứ bảy'];
export const weekday = (day: string) => WEEKDAYS[dateOf(day).getDay()] ?? '';
export const weekShort = (day: string) => WEEK[dateOf(day).getDay()] ?? '';
export const nearDay = (day: string, today: string) => day === today ? 'Hôm nay' : day === plusDays(today, 1) ? 'Ngày mai' : day === plusDays(today, -1) ? 'Hôm qua' : `${weekday(day)}, ${dayMonth(day)}`;
export const range = (from: string, to: string) => from === to ? `${weekShort(from)} ${dayMonth(from)}` : `${dayMonth(from)} đến ${dayMonth(to)}`;

/** Every shift keeps its colour: by its place among the shifts in use. */
export const tint = (shifts: Shift[], id: string) => 'tone-' + (Math.max(0, shifts.findIndex((s) => s.id === id)) % 6);
/** Ca sáng -> Sáng */
export const shortShift = (name: string) => { const n = name.replace(/^ca\s+/i, ''); return n.charAt(0).toUpperCase() + n.slice(1); };
export const hours = (s: Shift) => `${s.start} đến ${s.end}`;
/** Leave in a small space: P, or P sáng. */
export const leaveLetter = (kind: LeaveKind, part: LeavePart) => part === 'day' ? LEAVES[kind][0] : `${LEAVES[kind][1]} ${part === 'morning' ? 'sáng' : 'chiều'}`;
