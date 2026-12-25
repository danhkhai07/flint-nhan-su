// What everybody sees about themselves, made for the phone in their pocket: one button to come and go, then shifts, days, leave and pay.
import { useEffect, useState } from 'react';
import { Icon } from '../../kit/icons';
import { clock } from '../../kit/list';
import { PageHead, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtMoney } from '../../shared/format';
import type { Mine as Me, Shift } from '../../shared/types.gen';
import { mine, mySlip, punch, takeBack } from './api';
import { mark } from './Attendance';
import { Earning } from './Commission';
import { LeaveForm } from './forms';
import { dateOf, dayMonth, leaveLetter, LEAVES, monthName, nearDay, num, range, span, weekday, weekShort } from './labels';
import { Bar, Remarks, ShiftChip, useAct, useFresh, Waiting } from './parts';
import Payslip from './Payslip';

const later = () => { const d = new Date(); return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`; };
function useClock() { const [now, setNow] = useState(later); useEffect(() => { const t = setInterval(() => setNow(later()), 1000); return () => clearInterval(t); }, []); return now; }
const since = (iso: string) => Math.max(0, Math.floor((Date.now() - new Date(iso).getTime()) / 60000));

function Punch({ me, toast }: { me: Me; toast: PageProps['toast'] }) {
  const now = useClock(); const { busy, act } = useAct(toast); const here = me.state === 'here'; const day = me.day; const last = day?.records.find((r) => !r.out_at); const shifts = (day?.shifts ?? []).map((id) => me.shifts.find((s) => s.id === id)).filter((s): s is Shift => Boolean(s)); const done = !here && (day?.records.length ?? 0) > 0;
  const touch = () => { if (here && last && since(last.in_at) < 5 && !window.confirm('Bạn vừa vào ca chưa được 5 phút. Vẫn ghi giờ ra?')) return; void act(punch, (r) => r.in ? `Vào ca lúc ${clock(r.at)}${r.late > 0 ? `, trễ ${span(r.late)}` : ''}.` : `Ra về lúc ${clock(r.at)}.`); };
  const says = here && last ? `Vào lúc ${clock(last.in_at)}, đã làm ${span(since(last.in_at))}` : shifts.length ? shifts.map((s) => `${s.name} ${s.start} đến ${s.end}`).join(', ') : day?.leave ? `Hôm nay bạn nghỉ, ${LEAVES[day.leave][0].toLowerCase()}` : day?.holiday ? `Hôm nay nghỉ ${day.holiday}` : 'Hôm nay bạn không có ca';
  return <section className={'hr-punch' + (here ? ' here' : '')}><p>{weekday(me.today)}, ngày {Number(me.today.slice(8))} tháng {Number(me.today.slice(5, 7))}</p><button type="button" disabled={!me.punch || busy} onClick={touch}><b>{now}</b><span>{!me.punch ? 'Chấm công' : here ? 'Ra về' : done ? 'Vào lại' : 'Vào ca'}</span></button><p className="says">{says}</p>{me.refusal && <p className="no">{me.refusal}</p>}
    {day && day.records.some((r) => r.out_at) && <ul>{day.records.filter((r) => r.out_at).map((r) => <li key={r.id}>{clock(r.in_at)} → {clock(r.out_at)}</li>)}</ul>}{day && <Remarks day={{ ...day, holiday: '', leave: '' as never }} />}</section>;
}

function Days({ me }: { me: Me }) {
  const s = me.sheet!; const first = (dateOf(me.month + '-01').getDay() + 6) % 7; const paid = s.worked + s.leave_paid + s.holidays; const over = s.overtime + s.rest_overtime + s.holiday_overtime;
  return <section className="hr-card"><header><h2>Công {monthName(me.month, false).toLowerCase()}</h2></header><dl className="hr-figures"><div><dt>Công</dt><dd>{num(paid)}<small> / {num(s.standard)}</small></dd></div><div><dt>Tăng ca</dt><dd>{num(over / 60)} giờ</dd></div><div><dt>Trễ, về sớm</dt><dd>{s.late_times} lần</dd></div></dl>
    <div className="hr-cal">{['T2', 'T3', 'T4', 'T5', 'T6', 'T7', 'CN'].map((w) => <small key={w}>{w}</small>)}{Array.from({ length: first }, (_, i) => <span key={'x' + i} />)}{me.days.map((d) => { const [tone, text] = mark(d, me.today); return <span key={d.day} className={'hr-dot ' + tone + (d.day === me.today ? ' is-today' : '')}><i>{Number(d.day.slice(8))}</i>{text}</span>; })}</div>{s.open > 0 && <p className="notice">{s.open} lần chưa có giờ ra. Báo quản lý ghi giúp.</p>}</section>;
}
function Slip({ month, config, onClose }: { month: string; config: PageProps['config']; onClose: () => void }) { const { data } = useApi(mySlip(month)); return data && <Payslip own row={data} config={config} onClose={onClose} />; }

export default function Mine({ config, toast }: PageProps) {
  const { data: me, error } = useApi(mine); const [asking, setAsking] = useState(false); const [slip, setSlip] = useState<string | null>(null); const { busy, act } = useAct(toast); useFresh();
  if (!me) return error ? <p className="form-error">{error}</p> : <Waiting />;
  if (!me.employee) return <><PageHead title="Của tôi" /><section className="list"><div className="list-none"><span><Icon name="person" size={26} /></span><b>Tài khoản này chưa gắn với hồ sơ nhân viên</b><p>Người tính lương mở hồ sơ của bạn trong mục Nhân viên và chọn tài khoản đăng nhập này. Sau đó bạn chấm công và xem phiếu lương ở đây.</p></div></section></>;
  const mark = (l: Me['leaves'][number]) => l.state === 'asked' ? <em className="amber">Chờ duyệt</em> : l.state === 'granted' ? <em className="good">Đã duyệt</em> : <em className="red">Không duyệt</em>;
  return <><PageHead title={me.employee.name} sub={me.employee.position}><button type="button" className="button" onClick={() => setAsking(true)}><Icon name="calendar" size={18} />Xin nghỉ</button></PageHead><div className="hr-home hr-mine"><div className="hr-col"><Punch me={me} toast={toast} />
      <section className="hr-card"><header><h2>Lịch ca tới</h2></header><ul className="hr-ahead">{me.ahead.filter((d) => !d.off).map((d) => <li key={d.day} className={d.day === me.today ? 'is-today' : ''}><span>{d.day === me.today ? 'Hôm nay' : nearDay(d.day, me.today) === 'Ngày mai' ? 'Ngày mai' : weekShort(d.day)}<small>{dayMonth(d.day)}</small></span><div>{d.leave && <span className={'hr-off' + (d.asked ? ' asked' : '')}>{leaveLetter(d.leave, d.part)}{d.asked && ', chờ duyệt'}</span>}{d.shifts.map((id) => <ShiftChip key={id} full id={id} shifts={me.shifts} />)}{!d.shifts.length && !d.leave && <em>{d.holiday || 'Nghỉ'}</em>}</div></li>)}</ul></section></div>
    <div className="hr-col">{me.earned.length > 0 && <section className="hr-card"><header><h2>Hoa hồng {monthName(me.month, false).toLowerCase()}</h2></header><div className="hr-money"><strong>{fmtMoney(me.total)}<small>{config.currency.symbol}</small></strong></div><ul className="hr-earned">{me.earned.map((e) => <Earning key={e.label} earned={e} />)}</ul></section>}{me.sheet && <Days me={me} />}
      <section className="hr-card"><header><h2>Nghỉ phép</h2><button type="button" className="linkish" onClick={() => setAsking(true)}>Xin nghỉ</button></header>{me.leave.entitled > 0 && <div className="hr-left"><b>Còn {num(me.leave.left)} ngày</b><small>đã nghỉ {num(me.leave.used)} trên {num(me.leave.entitled)}{me.leave.asked > 0 && `, chờ duyệt ${num(me.leave.asked)}`}</small><Bar value={me.leave.used} of={me.leave.entitled} /></div>}{me.leaves.length > 0 ? <ul className="hr-lines">{me.leaves.map((l) => <li key={l.id}><div>{range(l.from_day, l.to_day)}<small>{LEAVES[l.kind][0]}{l.answer && `. ${l.answered_by}: ${l.answer}`}</small></div>{mark(l)}{l.state === 'asked' && <button type="button" className="icon-btn" aria-label="Rút đơn" title="Rút đơn" disabled={busy} onClick={() => void act(() => takeBack(l.id), 'Đã rút đơn nghỉ.')}><Icon name="close" size={15} /></button>}</li>)}</ul> : <p className="muted">Bạn chưa xin nghỉ lần nào.</p>}</section>
      {me.slips.length > 0 && <section className="hr-card"><header><h2>Phiếu lương</h2></header><ul className="hr-todo">{me.slips.map((s) => <li key={s.month}><button type="button" onClick={() => setSlip(s.month)}><b>T{Number(s.month.slice(5))}</b><span>{fmtMoney(s.net)}<small>{s.paid_at ? 'Đã trả' : 'Chờ trả'}</small></span><Icon name="next" size={16} /></button></li>)}</ul></section>}</div></div>
    {asking && <LeaveForm today={me.today} toast={toast} onClose={() => setAsking(false)} />}{slip && <Slip month={slip} config={config} onClose={() => setSlip(null)} />}</>;
}
