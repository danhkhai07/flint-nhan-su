import { Section, Words } from '../../domains/access/Section';
import { Field, PageHead } from '../../kit/ui';
import { asset } from '../../shared/site';
import StaffRules from '../../domains/hr/Rules';
import type { RouteProps } from '../common/sections';
import { Backups, logoFile, SampleData } from '../common/Settings';

export default function Settings({ config, toast, reloadConfig }: RouteProps) {
  const common = { config, toast, onSaved: reloadConfig };
  return <><PageHead title="Cấu hình" /><div className="settings">
    <Section title="Doanh nghiệp" keys={['brand', 'layout', 'company', 'paymentMethods']} {...common}>{(f, set, sub) => <>
      <div className="wide logo-field">{f.brand.logo && <img src={asset(f.brand.logo)} alt="Logo" />}<label className="button">{f.brand.logo ? 'Đổi logo' : 'Chọn logo'}<input type="file" className="sr-only" accept="image/png,image/jpeg,image/webp,image/svg+xml" onChange={async (e) => { const file = e.target.files?.[0]; if (!file) return; try { sub('brand', { logo: await logoFile(file) }); } catch { toast('Không đọc được ảnh này.', 'error'); } }} /></label></div>
      <Field label="Tên hiện trên phần mềm"><input value={f.brand.name} maxLength={60} onChange={(e) => sub('brand', { name: e.target.value })} /></Field><Field label="Màu chính"><input type="color" value={f.brand.accent} onChange={(e) => sub('brand', { accent: e.target.value })} /></Field>
      <Field label="Vị trí menu" wide><select value={f.layout} onChange={(e) => set('layout', e.target.value)}><option value="side">Menu bên trái</option><option value="top">Menu ngang phía trên</option></select></Field>
      <Field label="Tên in trên phiếu lương" wide><input value={f.company.name} maxLength={160} onChange={(e) => sub('company', { name: e.target.value })} /></Field><Field label="Địa chỉ" wide><input value={f.company.address} maxLength={300} onChange={(e) => sub('company', { address: e.target.value })} /></Field>
      <Words label="Hình thức trả lương" value={f.paymentMethods} onChange={(v) => set('paymentMethods', v)} /></>}</Section>
    <StaffRules {...common} />
    {config.backups && config.user?.role === 'owner' && <Backups toast={toast} />}
    {config.demo.enabled && <SampleData config={config} toast={toast} reloadConfig={reloadConfig} />}
  </div></>;
}
