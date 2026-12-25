// Commission: what everybody earned with their sales or repairs, and the plans it is worked out from.
import { useState, type FormEvent } from 'react';
import { Icon } from '../../kit/icons';
import { State } from '../../kit/list';
import { Field, Modal, MoneyInput, PageHead, type PageProps, type Toast } from '../../kit/ui';
import { useApi } from '../../shared/api';
import { fmtMoney } from '../../shared/format';
import { Link } from '../../shared/router';
import type { Basis, CommissionRow, CommissionView, Earned, Plan, Rule } from '../../shared/types.gen';
import { commission, savePlan, typeFigure } from './api';
import { Foot, Pills } from './forms';
import { BASES, dayOf, monthName, num, short } from './labels';
import { Bar, MonthPick, useAct, Waiting, Who } from './parts';

const tiers = (r: Rule) => r.tiers.map((t) => (t.from ? `từ ${short(t.from)}: ` : '') + num(t.pct) + '%').join(', ');
/** One kind of commission and how far the next step is. */
export function Earning({ earned: e }: { earned: Earned }) {
  return <li><div><b>{e.label}</b><small>{num(e.pct)}% của {short(e.figure)}</small></div><strong>{fmtMoney(e.amount)}</strong>{e.next && <div className="hr-next"><Bar value={e.figure} of={e.next.from} /><small>Còn {short(e.next.from - e.figure)} nữa lên {num(e.next.pct)}%</small></div>}</li>;
}
function Typed({ row, month, toast, onClose }: { row: CommissionRow; month: string; toast: Toast; onClose: () => void }) {
  const [amount, setAmount] = useState(row.typed); const { busy, act } = useAct(toast);
  return <Modal title={row.name} onClose={onClose} footer={<Foot form="figure-form" busy={busy} onClose={onClose} />}><form id="figure-form" className="hr-form" onSubmit={(e) => { e.preventDefault(); void act(() => typeFigure({ month, employee_id: row.id, amount }), 'Đã ghi doanh số.', onClose); }}><Field label={`Doanh số ${monthName(month).toLowerCase()}`} hint="Hoa hồng tính theo số này."><MoneyInput autoFocus value={amount} onChange={setAmount} /></Field></form></Modal>;
}

type DraftRule = { label: string; basis: Basis; stepwise: boolean; tiers: { from: number; pct: string }[] };
function PlanForm({ plan, bases, toast, onClose }: { plan?: Plan; bases: Basis[]; toast: Toast; onClose: () => void }) {
  const fresh = (): DraftRule => ({ label: 'Hoa hồng', basis: bases[0] ?? 'typed', stepwise: false, tiers: [{ from: 0, pct: '1' }] }); const [name, setName] = useState(plan?.name ?? ''); const [rules, setRules] = useState<DraftRule[]>(plan ? plan.rules.map((r) => ({ ...r, tiers: r.tiers.map((t) => ({ from: t.from, pct: String(t.pct).replace('.', ',') })) })) : [fresh()]); const { busy, act } = useAct(toast);
  const change = (i: number, v: Partial<DraftRule>) => setRules(rules.map((r, j) => j === i ? { ...r, ...v } : r)); const tier = (i: number, k: number, v: Partial<DraftRule['tiers'][number]>) => change(i, { tiers: rules[i]!.tiers.map((t, j) => j === k ? { ...t, ...v } : t) });
  const store = (active: boolean) => act(() => savePlan(plan?.id, { name, active, rules: rules.map((r) => ({ ...r, tiers: r.tiers.map((t) => ({ from: t.from, pct: t.pct.replace(',', '.') })) })) }), active ? 'Đã lưu cách tính.' : 'Đã ngưng dùng cách tính này.', onClose); const submit = (e: FormEvent) => { e.preventDefault(); void store(true); };
  return <Modal title={plan ? 'Sửa cách tính hoa hồng' : 'Thêm cách tính hoa hồng'} onClose={onClose} footer={<Foot form="plan-form" busy={busy} onClose={onClose}>{plan?.active && <button type="button" className="button danger foot-left" onClick={() => void store(false)}>Ngưng dùng</button>}</Foot>}><form id="plan-form" className="hr-form" onSubmit={submit}>
    <Field label="Tên cách tính"><input required autoFocus={!plan} maxLength={60} placeholder="Nhân viên bán hàng" value={name} onChange={(e) => setName(e.target.value)} /></Field>
    {rules.map((r, i) => <fieldset key={i} className="hr-rule"><div className="hr-duo"><Field label="Khoản"><input required maxLength={60} value={r.label} onChange={(e) => change(i, { label: e.target.value })} /></Field><Field label="Tính trên"><select value={r.basis} onChange={(e) => change(i, { basis: e.target.value as Basis })}>{bases.map((b) => <option key={b} value={b}>{BASES[b]}</option>)}</select></Field></div>
      <ul>{r.tiers.map((t, k) => <li key={k}><span>Từ</span><MoneyInput aria-label="Từ mức" placeholder="0" value={t.from} onChange={(from) => tier(i, k, { from })} /><span>hưởng</span><input inputMode="decimal" required aria-label="Tỷ lệ" value={t.pct} onChange={(e) => tier(i, k, { pct: e.target.value })} /><span>%</span>{r.tiers.length > 1 && <button type="button" className="icon-btn" aria-label="Bỏ mức này" onClick={() => change(i, { tiers: r.tiers.filter((_, j) => j !== k) })}><Icon name="close" size={15} /></button>}</li>)}</ul>
      <button type="button" className="linkish" onClick={() => change(i, { tiers: [...r.tiers, { from: (r.tiers.at(-1)?.from ?? 0) + 50_000_000, pct: r.tiers.at(-1)?.pct ?? '1' }] })}>Thêm mức</button>{rules.length > 1 && <button type="button" className="linkish danger" onClick={() => setRules(rules.filter((_, j) => j !== i))}>Bỏ khoản này</button>}
      {r.tiers.length > 1 && <Pills label="Cách áp dụng mức" value={r.stepwise ? 'steps' : 'whole'} options={[['whole', 'Đạt mức nào hưởng cả doanh số'], ['steps', 'Chỉ phần vượt hưởng mức cao']]} onChange={(v) => change(i, { stepwise: v === 'steps' })} />}</fieldset>)}
    <button type="button" className="linkish" onClick={() => setRules([...rules, { ...fresh(), basis: bases.find((b) => !rules.some((r) => r.basis === b)) ?? bases[0] ?? 'typed' }])}>Thêm khoản hoa hồng</button></form></Modal>;
}

const Unknown = ({ view }: { view: CommissionView }) => <section className="hr-card hr-unknown"><h2>Chưa biết là của ai</h2><p className="muted">Những tên này có trên đơn hoặc phiếu sửa nhưng chưa gắn với hồ sơ nào. Mở nhân viên, chọn tên ở mục "Tên trên đơn".</p><ul>{view.unknown.map((u) => <li key={u.name + u.basis}><b>{u.name}</b><span>{BASES[u.basis].toLowerCase()} {short(u.figure)}</span></li>)}</ul><Link to="/nhan-vien" className="linkish">Mở danh sách nhân viên</Link></section>;
export default function Commission({ toast }: PageProps) {
  const now = dayOf(new Date()).slice(0, 7); const [month, setMonth] = useState(now); const { data, error } = useApi(commission(month)); const [typing, setTyping] = useState<CommissionRow | null>(null); const [plan, setPlan] = useState<Plan | 'new' | null>(null);
  const rows = data?.rows.filter((r) => r.plan_id || r.total) ?? []; const plans = data?.plans.filter((p) => p.active) ?? []; const none = (data?.rows.length ?? 0) - rows.length; const best = Math.max(1, ...rows.map((r) => r.total));
  return <><PageHead title="Hoa hồng" sub={data?.closed ? 'Đã chốt lương' : undefined}><MonthPick value={month} now={now} onChange={setMonth} /></PageHead>{error && <p className="form-error">{error}</p>}
    {!data ? !error && <Waiting /> : <div className="hr-commission"><div className="hr-col">
      <section className="hr-card hr-now"><header><h2>Hoa hồng {monthName(month, false).toLowerCase()}</h2></header><strong className="long">{fmtMoney(data.total)}</strong><p><span>{rows.filter((r) => r.total > 0).length} người có hoa hồng{none > 0 && `, ${none} người không áp dụng`}</span></p></section>
      {rows.length ? <section className="hr-card"><ul className="hr-earners">{rows.map((r) => <li key={r.id}><header><Who name={r.name} sub={r.plan_name || r.position} /><div><strong>{fmtMoney(r.total)}</strong><Bar value={r.total} of={best} /></div></header><ul className="hr-earned">{r.earned.map((e) => <Earning key={e.label} earned={e} />)}</ul>{!data.closed && r.needs_type && <button type="button" className="linkish" onClick={() => setTyping(r)}>{r.typed ? 'Sửa doanh số nhập tay' : 'Nhập doanh số tháng này'}</button>}{!r.sales_name && r.earned.some((e) => e.basis !== 'typed') && <State tone="amber">Chưa chọn tên trên đơn</State>}</li>)}</ul></section>
      : <section className="list"><div className="list-none"><span><Icon name="target" size={26} /></span><b>Chưa ai có hoa hồng</b><p>{plans.length ? 'Mở hồ sơ nhân viên và chọn cách tính hoa hồng cho họ.' : 'Đặt cách tính trước, ví dụ 1% doanh số, rồi chọn cho từng nhân viên.'}</p>{plans.length ? <Link to="/nhan-vien" className="button">Mở danh sách nhân viên</Link> : <button type="button" className="button primary" onClick={() => setPlan('new')}>Thêm cách tính</button>}</div></section>}</div>
      <div className="hr-col"><section className="hr-card"><header><h2>Cách tính</h2><button type="button" className="linkish" onClick={() => setPlan('new')}>Thêm</button></header>{plans.length ? <ul className="hr-plans">{plans.map((p) => <li key={p.id}><button type="button" onClick={() => setPlan(p)}><b>{p.name}</b>{p.rules.map((r, i) => <span key={i}>{r.label}, {BASES[r.basis].toLowerCase()}<small>{tiers(r)}{r.stepwise && r.tiers.length > 1 && ', tính phần vượt'}</small></span>)}<em>{data.rows.filter((r) => r.plan_id === p.id).length} người</em></button></li>)}</ul> : <p className="muted">Chưa có cách tính nào.</p>}</section>{data.unknown.length > 0 && <Unknown view={data} />}</div></div>}
    {typing && <Typed row={typing} month={month} toast={toast} onClose={() => setTyping(null)} />}{plan && data && <PlanForm plan={plan === 'new' ? undefined : plan} bases={data.bases} toast={toast} onClose={() => setPlan(null)} />}</>;
}
