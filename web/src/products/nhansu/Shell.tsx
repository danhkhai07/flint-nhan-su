import AppShell, { type Product } from '../common/AppShell';
import type { MenuSection } from '../common/sections';
import { twoLooks } from '../common/twoLooks';
import './look.css';
import Audit from '../../domains/access/Audit';
import Users from '../../domains/access/Users';
import Pages from '../../domains/hr/Pages';
import { Icon } from '../../kit/icons';
import { Link } from '../../shared/router';
import { can } from '../../shared/session';
import type { App } from '../../shared/types.gen';
import Settings from './Settings';

// The staff module alone: shifts, time put in, leave, pay and commission. Somebody without any permission has one page, about themselves.
const sections = (): MenuSection[] => [
  { label: 'Tổng quan', icon: 'home', links: [['/', 'Tổng quan', 'staff']] },
  { label: 'Lịch ca', icon: 'calendar', links: [['/lich-ca', 'Lịch ca', 'staff']] },
  { label: 'Chấm công', icon: 'clock', links: [['/cham-cong', 'Chấm công', 'staff'], ['/bang-cong', 'Bảng công', 'staff']] },
  { label: 'Nghỉ phép', icon: 'sun', links: [['/nghi-phep', 'Nghỉ phép', 'staff']] },
  { label: 'Lương', icon: 'money', links: [['/bang-luong', 'Bảng lương', 'payroll'], ['/hoa-hong', 'Hoa hồng', 'payroll']] },
  { label: 'Nhân viên', icon: 'users', links: [['/nhan-vien', 'Nhân viên', 'staff|payroll']] },
  { label: 'Của tôi', icon: 'person', links: [['/cua-toi', 'Của tôi', '']] },
  { label: 'Cấu hình', icon: 'gear', links: [['/cau-hinh', 'Cấu hình', 'settings'], ['/tai-khoan', 'Tài khoản', 'users'], ['/nhat-ky', 'Nhật ký', 'settings']] },
];

const nhanSu: Product = {
  layouts: ['side', 'top'], pile: twoLooks(import.meta.glob<string>('./bo-cuc/*.webp', { eager: true, query: '?url&no-inline', import: 'default' })),
  sections, order: ['home', 'calendar', 'clock', 'sun', 'money', 'users', 'person'], visitors: () => ['owner', 'manager', 'accountant', 'staff'],
  route(path, props) {
    if (path === '/cau-hinh') return <Settings {...props} />;
    if (path === '/tai-khoan') return <Users {...props} />;
    if (path === '/nhat-ky') return <Audit />;
    return ['/', '/lich-ca', '/cham-cong', '/bang-cong', '/nghi-phep', '/bang-luong', '/hoa-hong', '/nhan-vien', '/cua-toi'].includes(path) ? <Pages path={path === '/' ? '/nhan-su' : path} config={props.config} toast={props.toast} /> : null;
  },
  Primary: ({ config, className }) => can('staff') && config.user?.role === 'owner' ? <Link to="/cham-cong" className={className}><Icon name="check" size={18} />Chấm công</Link> : <Link to="/cua-toi" className={className}><Icon name="clock" size={18} />Chấm công của tôi</Link>,
};
export default function Shell({ first }: { first: App }) { return <AppShell first={first} product={nhanSu} />; }
