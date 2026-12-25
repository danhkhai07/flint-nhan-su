// Time put in: who is where on a day, and the sheet of a whole month.
import { useState } from 'react';
import type { FilterValues } from '../../kit/filters';
import { Icon } from '../../kit/icons';
import { clock, List } from '../../kit/list';
import { PageHead, type PageProps, type Tab } from '../../kit/ui';
import { download, useApi } from '../../shared/api';
import { normalize } from '../../shared/format';
import { Link } from '../../shared/router';
import type { BoardRow, DayView, Timesheet as Sheet } from '../../shared/types.gen';
import { board, fill, timesheet, timesheetCsv } from './api';
import { DaySheet } from './forms';
import { dayMonth, dayOf, LEAVES, monthName, num, span, weekShort } from './labels';
import { DayPick, Here, MonthPick, remarks, Remarks, ShiftChip, useAct, useFresh, Waiting, Who } from './parts';

type Look = 'all' | 'now' | 'problem' | 'done' | 'away';
const IN: Record<Look, (r: BoardRow) => boolean> = { all: (r) => r.state !== 'off' || r.day.records.length > 0, now: (r) => r.state === 'here', problem: (r) => r.state === 'overdue' || r.state === 'missing' || r.day.late > 0 || r.day.early > 0 || r.day.offered_overtime > 0 || r.day.open, done: (r) => r.state === 'done', away: (r) => r.state === 'away' };
export function Board({ toast }: PageProps) {
  const [day, setDay] = useState(dayOf(new Date())); const { data, error } = useApi(board(day)); const [look, setLook] = useState<Look>('all'); const [q, setQ] = useState(''); const [open, setOpen] = useState<string | null>(null); const { busy, act } = useAct(toast); useFresh();
  const today = data?.today ?? dayOf(new Date()); const all = data?.rows ?? []; const rest = all.filter((r) => !IN.all(r)); const rows = all.filter((r) => IN[look](r) && normalize(`${r.name} ${r.code} ${r.position}`).includes(normalize(q.trim())));
  const tabs = ([['all', 'Có lịch'], ['now', 'Đang làm'], ['problem', 'Cần xem'], ['done', 'Đã về'], ['away', 'Nghỉ phép']] satisfies [Look, string][]).map(([k, label]): Tab<Look> => [k, label, data ? all.filter(IN[k]).length : undefined]);
  return <><PageHead title="Chấm công" sub={data?.holiday || (data?.closed ? 'Tháng này đã chốt lương' : undefined)}><DayPick value={day} today={today} onChange={setDay} />{data && data.blank > 0 && !data.closed && <button type="button" className="button" disabled={busy} title="Người có lịch mà chưa chấm được tính đủ công theo ca. Ca chưa hết giờ và người nghỉ phép được bỏ qua." onClick={() => void act(() => fill(day), ({ count }) => count ? `Đã ghi đủ công cho ${count} lượt.` : 'Chưa có ca nào kết thúc để ghi.')}><Icon name="check" size={18} />Ghi đủ công theo lịch</button>}</PageHead>
    <List<BoardRow, FilterValues, Look> name="hr-l-board" rows={data ? rows : null} error={error} onOpen={(r) => setOpen(r.id)} tabs={{ tabs, value: look, onChange: setLook, label: 'Tình trạng', home: 'all' }} search={{ q, onQ: setQ, placeholder: 'Tìm nhân viên', fields: [], values: {}, onChange: () => {} }}
      none={{ icon: 'calendar', title: 'Ngày này chưa ai có lịch', note: 'Xếp ca trong Lịch ca, hoặc bấm vào tên bên dưới để ghi giờ công.', action: <Link to="/lich-ca" className="button">Mở lịch ca</Link> }}
      columns={[
        { key: 'who', title: 'Nhân viên', at: 'main', cell: (r) => <Who name={r.name} sub={r.position} state={r.state} /> },
        { key: 'shift', title: 'Ca', at: 'sub', cell: (r) => <span className="hr-chips">{r.day.shifts.map((id) => <ShiftChip key={id} id={id} shifts={data!.shifts} />)}</span> },
        { key: 'time', title: 'Vào, ra', at: 'side', cell: (r) => r.day.records.map((x) => <span key={x.id} className="hr-times">{clock(x.in_at)}<i>→</i>{x.out_at ? clock(x.out_at) : <em>{r.state === 'here' ? 'đang làm' : 'thiếu'}</em>}</span>) },
        { key: 'note', title: 'Ghi nhận', at: 'more', cell: (r) => remarks(r.day).length > 0 && <Remarks day={r.day} /> },
        { key: 'credit', title: 'Công', num: true, className: 'spare', cell: (r) => r.day.records.length && !r.day.here ? <span className="strong">{num(r.day.credit)}</span> : '' },
        { key: 'state', title: 'Tình trạng', at: 'end', num: true, cell: (r) => <Here state={r.state} /> }]} />
    {data && !data.closed && rest.length > 0 && look === 'all' && !q && <section className="hr-rest"><span className="muted">Không có ca ngày này</span>{rest.map((r) => <button key={r.id} type="button" onClick={() => setOpen(r.id)}>{r.name}</button>)}</section>}
    {open && <DaySheet person={open} day={day} toast={toast} onClose={() => setOpen(null)} />}</>;
}

// ---------- the month ----------
/** How a day looks as a small square. */
export function mark(d: DayView, today: string): [tone: string, text: string] {
  if (d.here) return ['here', '•']; if (d.records.length && d.open) return ['open', '?']; if (d.leave && d.leave_of >= 1) return ['leave', LEAVES[d.leave][1]]; if (d.absent) return ['absent', 'V'];
  if (d.records.length) return [d.late || d.early ? 'late' : d.credit >= 1 ? 'whole' : 'part', num(Math.round(d.credit * 10) / 10)]; if (d.leave) return ['leave', LEAVES[d.leave][1]]; if (d.holiday) return ['holiday', 'L']; return [d.rest || d.day > today ? 'rest' : 'none', ''];
}
const said = (d: DayView) => [`${weekShort(d.day)} ${dayMonth(d.day)}`, d.here ? 'đang làm' : d.records.length > 0 && `${num(d.credit)} công`, d.absent && 'Vắng', ...remarks(d).map(([text]) => text)].filter(Boolean).join(', ');
export const Legend = () => <p className="hr-legend"><span className="whole">Đủ công</span><span className="part">Một phần</span><span className="late">Trễ, về sớm</span><span className="leave">Nghỉ phép</span><span className="absent">Vắng</span><span className="open">Thiếu giờ ra</span></p>;

export function Month({ toast }: PageProps) {
  const now = dayOf(new Date()).slice(0, 7); const [month, setMonth] = useState(now); const { data, error } = useApi(timesheet(month)); const [open, setOpen] = useState<[string, string] | null>(null); const [q, setQ] = useState(''); const { act } = useAct(toast);
  const rows = data?.rows.filter((r) => normalize(`${r.name} ${r.code} ${r.team}`).includes(normalize(q.trim()))) ?? [];
  return <><PageHead title="Bảng công" sub={data?.closed ? 'Đã chốt lương' : undefined}><MonthPick value={month} now={now} onChange={setMonth} /><button type="button" className="button" onClick={() => void act(() => download(timesheetCsv(month), `bang-cong-${month}.csv`), 'Đã tải bảng công.')}>Tải Excel</button></PageHead>
    {error && <p className="form-error">{error}</p>}{!data ? !error && <Waiting /> : <section className="list hr-month"><div className="hr-tools"><Legend />{data.rows.length > 8 && <input type="search" className="hr-find" placeholder="Tìm nhân viên" aria-label="Tìm nhân viên" value={q} onChange={(e) => setQ(e.target.value)} />}</div>
      {!rows.length ? <div className="list-none"><span><Icon name="calendar" size={26} /></span><b>{q ? 'Không tìm thấy ai' : `${monthName(month)} chưa có nhân viên nào`}</b><p>{!q && 'Bảng công hiện từ tháng nhân viên vào làm.'}</p></div> : <Grid data={{ ...data, rows }} onOpen={(id, day) => setOpen([id, day])} />}</section>}
    {open && <DaySheet person={open[0]} day={open[1]} toast={toast} onClose={() => setOpen(null)} />}</>;
}
function Grid({ data, onOpen }: { data: Sheet; onOpen: (id: string, day: string) => void }) {
  return <div className="hr-grid" style={{ '--days': data.days.length } as React.CSSProperties}><div className="hr-grid-row head"><span>Nhân viên</span><div>{data.days.map((d) => <span key={d.day} title={d.holiday} className={(d.day === data.today ? 'is-today ' : '') + (d.rest || d.holiday ? 'rest' : '')}><small>{weekShort(d.day)}</small>{Number(d.day.slice(8))}</span>)}</div><span>Công</span><span>Tăng ca</span><span>Trễ</span></div>
    {data.rows.map((r) => { const s = r.sheet; const over = s.overtime + s.rest_overtime + s.holiday_overtime; const extra = s.rest_worked + s.holiday_worked; const paid = s.worked + s.leave_paid + s.holidays; return <div key={r.id} className="hr-grid-row"><Who name={r.name} sub={r.position} />
      <div>{r.days.map((d) => { const [tone, text] = mark(d, data.today); return <button key={d.day} type="button" className={'hr-dot ' + tone + (d.day === data.today ? ' is-today' : '')} title={said(d)} aria-label={said(d)} disabled={d.day > data.today} onClick={() => onOpen(r.id, d.day)}>{text}</button>; })}</div>
      <span className="num" data-label="Công"><b>{num(paid)}</b><small>/ {num(s.standard)}{extra > 0 && ` +${num(extra)}`}</small></span><span className="num" data-label="Tăng ca">{over ? num(over / 60) + ' giờ' : ''}</span><span className="num" data-label="Trễ" title={s.late_minutes ? span(s.late_minutes) : ''}>{s.late_times ? s.late_times + ' lần' : ''}</span></div>; })}</div>;
}
