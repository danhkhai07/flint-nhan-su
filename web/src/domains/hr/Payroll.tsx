// The pay of a month: worked out while it goes on, settled once it is closed.
import { useState, type ReactNode } from 'react';
import type { FilterValues } from '../../kit/filters';
import { Icon } from '../../kit/icons';
import { List, Money, State } from '../../kit/list';
import { Field, Menu, Modal, PageHead, type PageProps, type Tab } from '../../kit/ui';
import { download, useApi } from '../../shared/api';
import { fmtDate, fmtMoney, normalize } from '../../shared/format';
import { Link, useParam } from '../../shared/router';
import { can } from '../../shared/session';
import type { ExtraKind, PayRow, PayrollView } from '../../shared/types.gen';
import { closeMonth, markPaid, payroll, payrollCsv, removeExtra, reopenMonth } from './api';
import { ExtraForm } from './forms';
import { PayParts } from './Home';
import { dayOf, monthName, num, short, span } from './labels';
import { MonthPick, useAct, Who } from './parts';
import Payslip from './Payslip';

const issues = ({ issues: i, month }: PayrollView): [stops: boolean, text: ReactNode, to: string][] => {
  const all: [number, boolean, ReactNode, string][] = [[i.open, true, `${i.open} lần chấm công thiếu giờ ra`, '/bang-cong'], [i.leaves, true, `${i.leaves} đơn nghỉ chưa trả lời`, '/nghi-phep'], [i.no_terms, false, `${i.no_terms} người chưa có mức lương`, '/nhan-vien'], [i.offered, false, `${span(i.offered)} ở lại sau ca chưa duyệt tăng ca`, '/bang-cong'], [i.absent, false, `${i.absent} buổi vắng không phép, không tính công`, '/bang-cong']];
  return all.filter(([n]) => n > 0).map(([, stops, text, to]) => [stops, text, to === '/bang-cong' ? `${to}?thang=${month}` : to]);
};
const Issues = ({ view }: { view: PayrollView }) => <ul className="hr-issues">{issues(view).map(([stops, text, to]) => <li key={to + String(stops) + String(text)} className={stops ? 'red' : ''}>{can('staff') ? <Link to={to}>{text}<Icon name="next" size={14} /></Link> : <span>{text}</span>}</li>)}</ul>;

function Closing({ view, toast, onClose }: { view: PayrollView; toast: PageProps['toast']; onClose: () => void }) {
  const { busy, act } = useAct(toast); const stopped = issues(view).some(([stops]) => stops); const month = monthName(view.month).toLowerCase();
  return <Modal title={`Chốt lương ${month}`} onClose={onClose} footer={<><button type="button" className="button" onClick={onClose}>Để sau</button><button type="button" className="button primary" disabled={busy || stopped} onClick={() => void act(() => closeMonth(view.month), `Đã chốt lương ${month}.`, onClose)}>Chốt lương</button></>}>
    <div className="hr-net"><span>Thực nhận của {view.sum.people} người</span><strong>{fmtMoney(view.sum.net)}</strong></div>{issues(view).length > 0 && <><p>{stopped ? 'Cần xử lý trước khi chốt:' : 'Nên xem lại trước khi chốt:'}</p><Issues view={view} /></>}
    <p className="muted">Sau khi chốt, giờ công, nghỉ phép và hoa hồng của tháng này không đổi nữa. Nhân viên xem được phiếu lương của mình. Chưa trả ai thì vẫn mở lại được.</p></Modal>;
}
function Paying({ view, config, toast, onClose }: PageProps & { view: PayrollView; onClose: () => void }) {
  const left = view.rows.filter((r) => !r.paid_at); const [picked, setPicked] = useState(left.map((r) => r.id)); const [method, setMethod] = useState(config.paymentMethods[0] ?? ''); const { busy, act } = useAct(toast); const total = left.filter((r) => picked.includes(r.id)).reduce((n, r) => n + r.net, 0);
  return <Modal title="Đánh dấu đã trả lương" onClose={onClose} footer={<><b className="hr-foot-sum">{fmtMoney(total)}</b><button type="button" className="button" onClick={onClose}>Bỏ qua</button><button type="button" className="button primary" disabled={busy || !picked.length} onClick={() => void act(() => markPaid(view.month, { employee_ids: picked, method, undo: false }), `Đã ghi trả lương cho ${picked.length} người.`, onClose)}>Đã trả {picked.length} người</button></>}>
    <Field label="Hình thức"><select value={method} onChange={(e) => setMethod(e.target.value)}>{config.paymentMethods.map((m) => <option key={m}>{m}</option>)}</select></Field>
    <ul className="hr-payees">{left.map((r) => <li key={r.id}><label className="check"><input type="checkbox" checked={picked.includes(r.id)} onChange={(e) => setPicked(e.target.checked ? [...picked, r.id] : picked.filter((x) => x !== r.id))} /><span>{r.name}<small>{r.account ? `${r.bank}, ${r.account}` : 'Chưa có tài khoản ngân hàng'}</small></span><b>{fmtMoney(r.net)}</b></label></li>)}</ul></Modal>;
}

type Look = 'all' | 'due' | 'paid';
export default function Payroll({ config, toast }: PageProps) {
  const now = dayOf(new Date()).slice(0, 7); const asked = useParam('thang'); const [month, setMonth] = useState(asked && /^\d{4}-\d\d$/.test(asked) ? asked : now); const { data, error } = useApi(payroll(month)); const [look, setLook] = useState<Look>('all'); const [q, setQ] = useState('');
  const [open, setOpen] = useState<string | null>(null); const [dialog, setDialog] = useState<'close' | 'pay' | null>(null); const [extra, setExtra] = useState<{ picked: string[]; kind: ExtraKind } | null>(null); const { busy, act } = useAct(toast);
  const closed = Boolean(data?.closing); const due = data?.rows.filter((r) => !r.paid_at).length ?? 0; const rows = (data?.rows ?? []).filter((r) => (look === 'all' || (look === 'paid') === Boolean(r.paid_at)) && normalize(`${r.name} ${r.code} ${r.team}`).includes(normalize(q.trim()))); const row = data?.rows.find((r) => r.id === open);
  const tabs: Tab<Look>[] = [['all', 'Tất cả', data?.rows.length], ['due', 'Chưa trả', due], ['paid', 'Đã trả', (data?.rows.length ?? 0) - due]]; const change = (m: string) => { setMonth(m); setLook('all'); setOpen(null); }; const label = monthName(month).toLowerCase(); const x = data?.sum;
  return <><PageHead title="Bảng lương"><MonthPick value={month} now={now} onChange={change} /><Menu label="Thêm" items={[!closed && { label: 'Tạm ứng, thưởng, khấu trừ', onClick: () => setExtra({ picked: [], kind: 'advance' }) }, { label: 'Tải Excel', onClick: () => void act(() => download(payrollCsv(month), `bang-luong-${month}.csv`), 'Đã tải bảng lương.') }, closed && { label: 'Mở lại để sửa', danger: true, onClick: () => { if (window.confirm(`Mở lại bảng lương ${label}? Số liệu sẽ được tính lại từ đầu.`)) void act(() => reopenMonth(month), `Đã mở lại ${label}.`); } }]} />
    {data && !closed && data.over && data.rows.length > 0 && <button type="button" className="button primary" onClick={() => setDialog('close')}><Icon name="check" size={18} />Chốt lương</button>}{closed && due > 0 && <button type="button" className="button primary" onClick={() => setDialog('pay')}><Icon name="money" size={18} />Trả lương</button>}</PageHead>
    {x && x.people > 0 && data && <section className="hr-card hr-pay-top"><div><div className="hr-money"><span>{closed ? `Đã chốt ${fmtDate(data.closing!.closed_at)}, ${data.closing!.closed_by}` : data.over ? 'Chưa chốt' : 'Tạm tính đến hôm nay'}</span><strong>{fmtMoney(x.net)}<small>{config.currency.symbol}</small></strong><span>{x.people} người thực nhận{closed && (due ? <>, còn phải trả <b>{fmtMoney(x.unpaid)}</b></> : ', đã trả hết')}</span></div></div><PayParts sum={x} />
      <dl><div><dt>Bảo hiểm trừ lương</dt><dd>{short(x.insurance)}</dd></div><div><dt>Thuế thu nhập</dt><dd>{short(x.tax)}</dd></div><div><dt>Đã tạm ứng</dt><dd>{short(x.advances)}</dd></div><div><dt>Tổng chi của cửa hàng</dt><dd title="Thu nhập của nhân viên và phần bảo hiểm cửa hàng đóng">{short(x.gross + x.employer)}</dd></div></dl>{!closed && issues(data).length > 0 && <Issues view={data} />}</section>}
    <List<PayRow, FilterValues, Look> name="hr-l-pay" rows={data ? rows : null} error={error} onOpen={(r) => setOpen(r.id)} tabs={closed ? { tabs, value: look, onChange: setLook, label: 'Trả lương', home: 'all' } : undefined} search={closed || (data?.rows.length ?? 0) > 8 ? { q, onQ: setQ, placeholder: 'Tìm nhân viên', fields: [], values: {}, onChange: () => {} } : null}
      none={{ icon: 'money', title: `${monthName(month)} chưa có ai để tính lương`, note: 'Thêm nhân viên và mức lương trước.', action: <Link to="/nhan-vien" className="button">Mở danh sách nhân viên</Link> }} columns={[
        { key: 'who', title: 'Nhân viên', at: 'main', cell: (r) => <Who name={r.name} sub={r.position} tag={r.no_terms && <State tone="amber">Chưa có mức lương</State>} /> },
        { key: 'days', title: 'Công', num: true, cell: (r) => <>{num(r.sheet.worked + r.sheet.leave_paid + r.sheet.holidays)}<small>/ {num(r.sheet.standard)}</small></> }, { key: 'wage', title: 'Lương', num: true, cell: (r) => <Money quiet value={r.wage} /> }, { key: 'com', title: 'Hoa hồng', num: true, cell: (r) => r.commissions ? <Money quiet value={r.commissions} /> : '' },
        { key: 'extra', title: 'Phụ cấp, thưởng', num: true, className: closed ? 'slack' : 'spare', cell: (r) => r.extras ? <Money quiet value={r.extras} /> : '' }, { key: 'cut', title: 'Trừ', num: true, className: 'spare', cell: (r) => r.gross > r.net ? <span className="quiet">−{fmtMoney(r.gross - r.net)}</span> : '' },
        { key: 'net', title: 'Thực nhận', at: 'end', num: true, cell: (r) => <Money value={r.net} tone={r.net < 0 ? 'text-danger' : ''} /> },
        closed && { key: 'paid', title: '', at: 'side', num: true, cell: (r) => r.paid_at ? <State tone="green">Đã trả</State> : <State tone="amber">Chưa trả</State> }]} />
    {row && data && <Payslip row={row} config={config} open={!closed} onClose={() => setOpen(null)} onRemoveExtra={(id) => void act(() => removeExtra(id), 'Đã xóa.')} menu={[Boolean(row.paid_at) && { label: 'Bỏ đánh dấu đã trả', danger: true, onClick: () => void act(() => markPaid(month, { employee_ids: [row.id], method: '', undo: true }), 'Đã bỏ đánh dấu.') }]}
      footer={!closed ? <><button type="button" className="button" onClick={() => setExtra({ picked: [row.id], kind: 'advance' })}>Tạm ứng</button><button type="button" className="button" onClick={() => setExtra({ picked: [row.id], kind: 'bonus' })}>Thưởng, trừ</button></> : !row.paid_at && <button type="button" className="button primary" disabled={busy} onClick={() => void act(() => markPaid(month, { employee_ids: [row.id], method: config.paymentMethods[0] ?? '', undo: false }), `Đã ghi trả lương cho ${row.name}.`)}>Đã trả lương</button>} />}
    {dialog === 'close' && data && <Closing view={data} toast={toast} onClose={() => setDialog(null)} />}{dialog === 'pay' && data && <Paying view={data} config={config} toast={toast} onClose={() => setDialog(null)} />}
    {extra && data && <ExtraForm people={data.rows.map((r) => ({ id: r.id, name: r.name }))} picked={extra.picked} kind={extra.kind} month={month} today={dayOf(new Date())} toast={toast} onClose={() => setExtra(null)} />}</>;
}
