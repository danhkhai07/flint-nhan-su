// A payslip: how the money of one person for one month comes about. The same sheet is printed.
import type { ReactNode } from 'react';
import { Icon } from '../../kit/icons';
import { Menu, Modal } from '../../kit/ui';
import { fmtDate, fmtMoney, moneyWords } from '../../shared/format';
import { asciiText } from '../../shared/text';
import type { App, SlipLine, PayRow } from '../../shared/types.gen';
import { BANKS, qrPath, transferPayload } from '../sales/transfer';
import { monthName, num, PAY } from './labels';

const Lines = ({ rows, minus, extra }: { rows: SlipLine[]; minus?: boolean; extra?: (line: SlipLine, i: number) => ReactNode }) => <ul className="hr-lines">{rows.map((l, i) => <li key={i}><div>{l.label}{l.detail && <small>{l.detail}</small>}</div><b className={minus ? 'text-danger' : ''}>{minus && '−'}{fmtMoney(l.amount)}</b>{extra?.(l, i)}</li>)}</ul>;

/** Anybody's banking app reads this and fills in the account, the amount and what it is for. */
function PayCode({ row: r }: { row: PayRow }) {
  const bin = BANKS.find(([, name]) => asciiText(name).toLowerCase() === asciiText(r.bank).trim().toLowerCase())?.[0]; const account = r.account.replace(/[^A-Za-z0-9]/g, ''); if (!bin || !account || r.net <= 0) return null;
  const { size, d } = qrPath(transferPayload({ bin, account, amount: r.net, content: `Luong T${Number(r.month.slice(5))} ${r.code}` }));
  return <figure className="hr-qr no-print"><svg viewBox={`-2 -2 ${size + 4} ${size + 4}`} role="img" aria-label="Mã QR chuyển lương"><path d={d} /></svg><figcaption><b>Quét để chuyển lương</b><span>{r.bank}, {r.account}</span><span>Mở ứng dụng ngân hàng, số tiền và nội dung điền sẵn.</span></figcaption></figure>;
}

interface Props { row: PayRow; config: App; open?: boolean; onClose: () => void; onRemoveExtra?: (id: string) => void; footer?: ReactNode; menu?: Parameters<typeof Menu>[0]['items']; own?: boolean }
export default function Payslip({ row: r, config, open, onClose, onRemoveExtra, footer, menu = [], own }: Props) {
  const left = [...r.extra]; const drop = (l: SlipLine) => { // the line of an amount that was added by hand can be taken away again
    if (!open || !onRemoveExtra || !['bonus', 'cut', 'advance'].includes(l.key)) return null; const at = left.findIndex((x) => x.kind === l.key && x.label === l.label && x.amount === l.amount); const [x] = at < 0 ? [] : left.splice(at, 1);
    return x && <button type="button" className="icon-btn no-print" aria-label={'Xóa ' + l.label} title="Xóa khoản này" onClick={() => { if (window.confirm(`Xóa ${l.label}, ${fmtMoney(l.amount)}?`)) onRemoveExtra(x.id); }}><Icon name="close" size={15} /></button>; };
  const s = r.sheet; const paid = s.worked + s.leave_paid + s.holidays; const state = r.paid_at ? `Đã trả ${fmtDate(r.paid_at)}${r.method && `, ${r.method.toLowerCase()}`}` : open ? 'Tạm tính' : 'Đã chốt, chưa trả';
  return <Modal sheet title={own ? `Phiếu lương ${monthName(r.month).toLowerCase()}` : r.name} sub={own ? undefined : <span className="muted">{monthName(r.month)}</span>} onClose={onClose} footer={<><Menu items={[{ label: 'In phiếu lương', onClick: () => window.print() }, ...menu]} />{footer}</>}>
    <div className="print-only"><div className="print-company"><div><b>{config.company.name}</b><p>{config.company.address}</p></div><div><b>Phiếu lương {monthName(r.month).toLowerCase()}</b><p>{r.code}, {r.name}</p><p>{r.position}</p></div></div></div>
    <div className="hr-net"><span>Thực nhận</span><strong>{fmtMoney(r.net)}<small>{config.currency.symbol}</small></strong><em className={r.paid_at ? 'good' : ''}>{state}</em></div>
    {r.no_terms && <p className="notice">{r.name} chưa có mức lương cho tháng này nên chỉ có hoa hồng và phụ cấp.</p>}
    <dl className="hr-figures"><div><dt>Công</dt><dd>{num(paid)}<small> / {num(s.standard)}</small></dd></div><div><dt>Tăng ca</dt><dd>{num((s.overtime + s.rest_overtime + s.holiday_overtime) / 60)} giờ</dd></div><div><dt>{PAY[r.kind || 'month'][0]}</dt><dd>{fmtMoney(r.base)}</dd></div></dl>
    <section className="hr-part"><header><h3>Thu nhập</h3><b>{fmtMoney(r.gross)}</b></header>{r.earnings.length ? <Lines rows={r.earnings} extra={drop} /> : <p className="muted">Chưa có khoản nào.</p>}</section>
    {r.cuts.length > 0 && <section className="hr-part"><header><h3>Trừ vào lương</h3><b className="text-danger">−{fmtMoney(r.gross - r.net)}</b></header><Lines rows={r.cuts} minus extra={drop} /></section>}
    <p className="hr-words">{r.net >= 0 && moneyWords(r.net) + '.'}{r.employer > 0 && !own && <span className="no-print"> Cửa hàng đóng thêm {fmtMoney(r.employer)} tiền bảo hiểm.</span>}</p>
    {!own && !open && !r.paid_at && <PayCode row={r} />}{!own && r.account && <p className="muted no-print">Tài khoản nhận lương: {r.bank}, {r.account}</p>}
    <div className="print-only"><div className="signatures"><span>Người lập</span><span /><span>Người nhận</span></div></div></Modal>;
}
