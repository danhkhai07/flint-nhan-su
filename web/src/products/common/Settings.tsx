import { useState } from 'react';
import { message, useApi } from '../../shared/api';
import { fmtDateTime } from '../../shared/format';
import { asset } from '../../shared/site';
import type { PageProps } from '../../kit/ui';
import { backupFile, backupSize, backups, backUpNow, resetDemo } from '../../domains/access/api';
import { logoFile } from '../../domains/access/logo';

export { logoFile };
export function Backups({ toast }: Pick<PageProps, 'toast'>) {
  const { data, error, reload } = useApi(backups); const [busy, setBusy] = useState(false);
  async function now() { setBusy(true); try { await backUpNow(); reload(); toast('Đã sao lưu.'); } catch (e) { toast(message(e), 'error'); } finally { setBusy(false); } }
  return <section className="setting"><h2>Sao lưu</h2><p className="muted">Máy chủ tự sao lưu mỗi ngày và kiểm tra bản sao đọc được. Nên tải một bản về máy khác mỗi tuần.</p>{error && <p className="form-error">{error}</p>}
    <ul className="rows">{data?.slice(0, 7).map((b) => <li key={b.name}><div className="row"><div>{fmtDateTime(b.at)}<small>{backupSize(b.size)}</small></div><a href={asset(backupFile(b.name))} download>Tải về</a></div></li>)}</ul>
    <div className="page-actions"><button className="button" disabled={busy} onClick={now}>{busy ? 'Đang sao lưu…' : 'Sao lưu ngay'}</button></div></section>;
}

export function SampleData({ config, toast, reloadConfig }: PageProps & { reloadConfig: () => Promise<void> }) {
  const [busy, setBusy] = useState(false);
  async function reset() {
    if (!window.confirm('Xóa toàn bộ dữ liệu hiện tại và nạp lại dữ liệu mẫu?')) return;
    setBusy(true); try { await resetDemo(); await reloadConfig(); toast('Đã nạp lại dữ liệu mẫu.'); } catch (e) { toast(message(e), 'error'); } finally { setBusy(false); }
  }
  return <section className="setting"><h2>Dữ liệu mẫu</h2><p className="muted">{config.demo.local && 'Dữ liệu demo được lưu riêng trên trình duyệt của bạn. '}Nạp lại để trả mọi thứ về ban đầu.</p><div className="page-actions"><button className="button danger" disabled={busy} onClick={reset}>{busy ? 'Đang nạp…' : 'Nạp lại dữ liệu mẫu'}</button></div></section>;
}
