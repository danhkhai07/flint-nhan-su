// The overview of whoever runs the staff: who is here now, what waits for an answer, what the month comes to.
import { useState, type ReactNode } from 'react';
import { Icon } from '../../kit/icons';
import { useRows } from '../../kit/motion';
import { PageHead, type PageProps } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtMoney } from '../../shared/format';
import { Link } from '../../shared/router';
import { can } from '../../shared/session';
import type { BoardRow, PaySum } from '../../shared/types.gen';
import { home } from './api';
import EmployeeForm from './EmployeeForm';
import { DaySheet, Shifts } from './forms';
import { dayMonth, monthName, nearDay, num, short, span, weekday } from './labels';
import { Bar, Here, Remarks, Request, ShiftChip, useFresh, Waiting, Who } from './parts';
import { clock } from '../../kit/list';

/** What the pay of a month is made of. */
export function PayParts({ sum }: { sum: PaySum }) {
  const parts: [string, number][] = [['Lương theo công', sum.wage], ['Hoa hồng', sum.commissions], ['Phụ cấp, thưởng', sum.extras]];
  return <ul className="hr-parts">{parts.map(([label, n]) => <li key={label}><span>{label}</span><b>{short(n)}</b><Bar value={n} of={sum.gross} /></li>)}</ul>;
}

const NOW = ['overdue', 'missing', 'here', 'expected', 'done', 'away'];
function Person({ row, shifts, onOpen }: { row: BoardRow; shifts: Parameters<typeof ShiftChip>[0]['shifts']; onOpen: () => void }) {
  const at = row.day.records.at(-1); const time = at && (row.state === 'here' ? `Vào ${clock(at.in_at)}` : at.out_at && `Ra ${clock(at.out_at)}`);
  return <li><button type="button" onClick={onOpen}><Who name={row.name} state={row.state} sub={row.position} /><span className="hr-chips">{row.day.shifts.map((id) => <ShiftChip key={id} id={id} shifts={shifts} />)}</span><span className="hr-when"><Here state={row.state} />{row.state === 'here' && row.day.late > 0 ? <Remarks day={row.day} /> : time && <small>{time}</small>}</span></button></li>;
}

function Start({ config, toast }: PageProps) {
  const [open, setOpen] = useState<'person' | 'shifts' | null>(null); const step = (title: string, note: string) => <><b>{title}</b><span className="muted">{note}</span></>;
  return <><PageHead title="Bắt đầu" /><ol className="hr-start"><li><button type="button" onClick={() => setOpen('person')}>{step('Thêm nhân viên đầu tiên', 'Tên, ngày vào làm và mức lương. Mất chừng một phút.')}</button></li>
    <li><button type="button" onClick={() => setOpen('shifts')}>{step('Đặt các ca làm', 'Ví dụ ca sáng, ca chiều, hành chính.')}</button></li>
    {can('settings') && <li><Link to="/cau-hinh">{step('Xem lại cách tính công và lương', 'Công chuẩn, ngày nghỉ, tăng ca, bảo hiểm và thuế.')}</Link></li>}
    {can('users') && config.auth.mode === 'own' && <li><Link to="/tai-khoan">{step('Tạo tài khoản cho nhân viên', 'Để mỗi người tự chấm công trên điện thoại.')}</Link></li>}</ol>
    {open === 'person' && <EmployeeForm config={config} toast={toast} onClose={() => setOpen(null)} />}{open === 'shifts' && <Shifts shifts={[]} toast={toast} onClose={() => setOpen(null)} />}</>;
}

export default function Home({ config, toast }: PageProps) {
  const { data: d, error } = useApi(home); const [open, setOpen] = useState<string | null>(null); const box = useRows<HTMLUListElement>(); useFresh();
  if (error && !d) return <p className="form-error">{error}</p>; if (!d) return <Waiting />; if (d.unused) return <Start config={config} toast={toast} />;
  const { board } = d; const count = (state: string) => board.rows.filter((r) => r.state === state).length; const here = count('here'); const planned = board.rows.filter((r) => r.state !== 'off' && r.state !== 'away').length; const people = board.rows.filter((r) => NOW.includes(r.state)); const i = d.issues;
  const tally = ([['overdue', 'chưa đến'], ['missing', 'vắng'], ['expected', 'sắp vào ca'], ['done', 'đã về'], ['away', 'nghỉ phép']] satisfies [string, string][]).map(([k, text]): [number, string] => [count(k), text]).filter(([n]) => n > 0);
  const best = Math.max(1, ...d.trend.map((t) => t.net)); const month = monthName(d.month, false).toLowerCase();
  const todo = ([
    d.to_close && ['Chốt', <>lương {monthName(d.to_close, false).toLowerCase()}</>, '/bang-luong?thang=' + d.to_close], d.to_pay > 0 && [short(d.to_pay), 'lương đã chốt, chưa trả', '/bang-luong?thang=' + (d.trend.findLast((t) => t.unpaid > 0)?.month ?? '')],
    i.open > 0 && [i.open, 'lần chấm công thiếu giờ ra', '/bang-cong'], i.offered > 0 && [span(i.offered), 'ở lại sau ca, chưa duyệt tăng ca', '/bang-cong'], i.absent > 0 && [i.absent, 'buổi vắng không phép trong tháng', '/bang-cong'], i.no_terms > 0 && [i.no_terms, 'người chưa có mức lương', '/nhan-vien'], !d.rostered && ['Xếp', 'lịch ca cho tháng này', '/lich-ca'],
  ] satisfies (false | '' | [ReactNode, ReactNode, string])[]).filter((x) => Array.isArray(x));
  return <><PageHead title="Tổng quan" sub={`${weekday(board.today)}, ngày ${Number(board.today.slice(8))} ${month}${board.holiday && `. ${board.holiday}`}`} />
    <div className="hr-home">
      <div className="hr-col">
        <section className="hr-card hr-now"><header><h2>Đang làm việc</h2><Link to="/cham-cong" className="linkish">Chấm công</Link></header><strong>{here}<small>/ {planned || d.people} người</small></strong><p>{tally.length ? tally.map(([n, text]) => <span key={text}><b>{n}</b> {text}</span>) : here ? <span>Mọi người đã vào ca</span> : <span>Hôm nay chưa có lịch ca</span>}</p></section>
        {d.pay && <section className="hr-card"><header><h2>Lương {month}, tạm tính</h2><Link to="/bang-luong" className="linkish">Bảng lương</Link></header><div className="hr-money"><strong>{fmtMoney(d.pay.net)}<small>{config.currency.symbol}</small></strong><span>thực nhận của {d.pay.people} người, tính đến hôm nay</span></div><PayParts sum={d.pay} />
          {d.trend.length > 0 && <figure className="hr-trend" aria-label="Lương các tháng đã chốt"><figcaption>Các tháng đã chốt</figcaption><div>{d.trend.map((t) => <Link key={t.month} to={'/bang-luong?thang=' + t.month} title={fmtMoney(t.net)}><b>{short(t.net)}</b><i style={{ height: Math.max(3, t.net / best * 64) + 'px' }} /><small>T{Number(t.month.slice(5))}</small></Link>)}</div></figure>}</section>}
        <section className="hr-card"><dl className="hr-figures"><div><dt>Công trong tháng</dt><dd>{num(d.paid_days)}</dd></div><div><dt>Tăng ca</dt><dd>{num(d.overtime / 60)} giờ</dd></div><div><dt>Trễ, về sớm</dt><dd>{d.late_times} lần</dd></div></dl></section>
      </div>
      <div className="hr-col">
        {d.asked.length > 0 && <section className="hr-card"><header><h2>Đơn nghỉ chờ duyệt</h2><span className="muted">{d.asked.length}</span></header><ul className="hr-requests" ref={box}>{d.asked.map((l) => <Request key={l.id} leave={l} toast={toast} />)}</ul></section>}
        {todo.length > 0 && <section className="hr-card"><header><h2>Việc cần làm</h2></header><ul className="hr-todo">{todo.map(([n, text, to], k) => <li key={k}><Link to={to}><b>{n}</b><span>{text}</span><Icon name="next" size={16} /></Link></li>)}</ul></section>}
        <section className="hr-card"><header><h2>Hôm nay</h2><Link to="/lich-ca" className="linkish">Lịch ca</Link></header>{people.length ? <ul className="hr-today">{people.map((r) => <Person key={r.id} row={r} shifts={board.shifts} onOpen={() => setOpen(r.id)} />)}</ul> : <p className="muted">Chưa xếp ca cho ai. <Link to="/lich-ca">Xếp lịch ca</Link></p>}</section>
        {d.contract.length > 0 && <section className="hr-card"><header><h2>Hợp đồng sắp hết hạn</h2></header><ul className="hr-todo">{d.contract.map((c) => <li key={c.id}><Link to={'/nhan-vien?mo=' + c.id}><b>{dayMonth(c.day)}</b><span>{c.name}, {nearDay(c.day, board.today).toLowerCase()}</span><Icon name="next" size={16} /></Link></li>)}</ul></section>}
      </div></div>
    {open && <DaySheet person={open} day={board.day} toast={toast} onClose={() => setOpen(null)} />}</>;
}
