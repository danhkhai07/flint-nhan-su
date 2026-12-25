// Days off: what was asked for, what was agreed, and how many paid days everybody has left.
import { useState } from 'react';
import type { FilterValues } from '../../kit/filters';
import { Icon } from '../../kit/icons';
import { List, State } from '../../kit/list';
import { Modal, PageHead, type PageProps, type Tab } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { normalize } from '../../shared/format';
import type { Balance, LeaveRow } from '../../shared/types.gen';
import { answerLeave, leaves, removeLeave } from './api';
import { LeaveForm } from './forms';
import { dayOf, LEAVES, num, PARTS, range, weekday, dayMonth } from './labels';
import { Bar, leaveText, Request, useAct, Who } from './parts';

type Look = 'all' | 'asked' | 'left';
const Answer = ({ leave: l }: { leave: LeaveRow }) => l.state === 'granted' ? <State tone="green">Đã duyệt</State> : l.state === 'refused' ? <State>Từ chối</State> : <State tone="amber">Chờ duyệt</State>;

export default function Leaves({ toast }: PageProps) {
  const today = dayOf(new Date()); const [year, setYear] = useState(today.slice(0, 4)); const { data, error } = useApi(leaves(year)); const [look, setLook] = useState<Look>('all'); const [q, setQ] = useState(''); const [open, setOpen] = useState<string | null>(null); const [adding, setAdding] = useState<string | null>(null);
  const has = (name: string) => normalize(name).includes(normalize(q.trim())); const people = (data?.people ?? []).filter((p) => has(p.name)); const asked = data?.rows.filter((l) => l.state === 'asked') ?? []; const shown = data?.rows.find((l) => l.id === open);
  const tabs: Tab<Look>[] = [['all', 'Đơn nghỉ', data?.rows.length], ['asked', 'Chờ duyệt', data?.asked], ['left', 'Ngày phép còn']]; const bar = { tabs: { tabs, value: look, onChange: setLook, label: 'Xem', home: look }, search: { q, onQ: setQ, placeholder: 'Tìm nhân viên', fields: [], values: {}, onChange: () => {} } };
  return <><PageHead title="Nghỉ phép"><div className="hr-move"><button type="button" className="icon-btn" aria-label="Năm trước" onClick={() => setYear(String(Number(year) - 1))}><Icon name="back" /></button><b>Năm {year}</b><button type="button" className="icon-btn" aria-label="Năm sau" disabled={Number(year) > Number(today.slice(0, 4))} onClick={() => setYear(String(Number(year) + 1))}><Icon name="next" /></button></div><button type="button" className="button primary" disabled={!data?.people.length} onClick={() => setAdding('')}><Icon name="plus" size={18} />Ghi ngày nghỉ</button></PageHead>
    {look === 'left' ? <List<Balance, FilterValues, Look> name="hr-l-left" rows={data ? people : null} error={error} {...bar} onOpen={(p) => setAdding(p.id)} none={{ icon: 'users', title: 'Chưa có nhân viên', note: 'Thêm nhân viên để theo dõi ngày phép.' }} columns={[
      { key: 'who', title: 'Nhân viên', at: 'main', cell: (p) => <Who name={p.name} sub={p.position} /> },
      { key: 'bar', title: 'Đã nghỉ', at: 'sub', width: '34%', cell: (p) => p.entitled ? <span className="hr-used"><Bar value={p.used} of={p.entitled} /><small>{num(p.used)} trên {num(p.entitled)} ngày{p.asked > 0 && `, ${num(p.asked)} ngày chờ duyệt`}</small></span> : <span className="muted">Không có ngày phép</span> },
      { key: 'left', title: 'Còn lại', at: 'end', num: true, cell: (p) => <span className={'strong' + (p.entitled && p.left <= 0 ? ' text-danger' : '')}>{num(p.left)} ngày</span> }]} />
    : look === 'asked' && asked.length ? <section className="list"><div className="list-tools"><div className="tabs" role="tablist">{tabs.map(([k, label, n]) => <button key={k} type="button" role="tab" aria-selected={look === k} onClick={() => setLook(k)}>{label}{n !== undefined && <span>{n}</span>}</button>)}</div></div><ul className="hr-requests in-list">{asked.map((l) => <Request key={l.id} leave={l} toast={toast} onOpen={() => setOpen(l.id)} />)}</ul></section>
    : <List<LeaveRow, FilterValues, Look> name="hr-l-leave" rows={data ? (look === 'asked' ? [] : data.rows.filter((l) => has(l.name))) : null} error={error} {...bar} onOpen={(l) => setOpen(l.id)} none={look === 'asked' ? { icon: 'check', title: 'Không có đơn nào chờ duyệt', note: 'Nhân viên gửi đơn từ điện thoại sẽ hiện ở đây.' } : { icon: 'calendar', title: `Năm ${year} chưa ai nghỉ`, note: 'Ngày nghỉ được duyệt tự vào lịch ca và bảng công.' }} columns={[
      { key: 'who', title: 'Nhân viên', at: 'main', cell: (l) => <Who name={l.name} sub={l.reason || undefined} /> },
      { key: 'days', title: 'Ngày nghỉ', at: 'sub', cell: (l) => <>{range(l.from_day, l.to_day)}{l.part !== 'day' && <small>{PARTS[l.part]}</small>}</> },
      { key: 'kind', title: 'Loại', at: 'side', cell: (l) => <span className="quiet">{LEAVES[l.kind][0]}</span> }, { key: 'n', title: 'Số ngày', num: true, cell: (l) => num(l.days) }, { key: 'state', title: 'Trả lời', at: 'end', num: true, cell: (l) => <Answer leave={l} /> }]} />}
    {shown && <LeaveSheet leave={shown} toast={toast} onClose={() => setOpen(null)} />}{adding !== null && data && <LeaveForm people={data.people} person={adding} today={today} toast={toast} onClose={() => setAdding(null)} />}</>;
}
function LeaveSheet({ leave: l, toast, onClose }: { leave: LeaveRow; toast: PageProps['toast']; onClose: () => void }) {
  const { busy, act } = useAct(toast); const [note, setNote] = useState(l.answer);
  return <Modal title={l.name} sub={<Answer leave={l} />} onClose={onClose} footer={<><button type="button" className="button danger" disabled={busy} onClick={() => { if (window.confirm(`Xóa đơn nghỉ của ${l.name}?`)) void act(() => removeLeave(l.id), 'Đã xóa đơn nghỉ.', onClose); }}>Xóa đơn</button>{l.state !== 'refused' && <button type="button" className="button" disabled={busy} onClick={() => void act(() => answerLeave(l.id, { granted: false, note }), 'Đã từ chối.', onClose)}>Từ chối</button>}{l.state !== 'granted' && <button type="button" className="button primary" disabled={busy} onClick={() => void act(() => answerLeave(l.id, { granted: true, note }), 'Đã duyệt.', onClose)}>Duyệt</button>}</>}>
    <div className="hr-day-top"><strong>{num(l.days)}<small>ngày</small></strong><span>{l.from_day === l.to_day ? `${weekday(l.from_day)}, ${dayMonth(l.from_day)}` : range(l.from_day, l.to_day)}<br />{leaveText(l.kind, l.part)}</span></div>
    {l.reason && <p className="hr-reason">{l.reason}</p>}{l.kind === 'annual' && <p className="muted">Còn {num(l.left)} ngày phép trong năm.</p>}{l.answered_by && <p className="muted">{l.answered_by} đã trả lời.</p>}
    <label className="field"><span>Nhắn lại cho nhân viên</span><input maxLength={300} value={note} onChange={(e) => setNote(e.target.value)} /></label></Modal>;
}
