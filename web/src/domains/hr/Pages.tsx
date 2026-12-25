// The pages of the staff module by address. Products load this file, with its styles, when one of them is opened.
import type { ComponentType } from 'react';
import '../../kit/css/hr.css';
import type { PageProps } from '../../kit/ui';
import { Board, Month } from './Attendance';
import Commission from './Commission';
import Employees from './Employees';
import Home from './Home';
import Leaves from './Leaves';
import Mine from './Mine';
import Payroll from './Payroll';
import Roster from './Roster';

const PAGES: Record<string, ComponentType<PageProps>> = { '/nhan-su': Home, '/lich-ca': Roster, '/cham-cong': Board, '/bang-cong': Month, '/nghi-phep': Leaves, '/bang-luong': Payroll, '/hoa-hong': Commission, '/nhan-vien': Employees, '/cua-toi': Mine };
export default function Pages({ path, ...props }: PageProps & { path: string }) { const Found = PAGES[path]; return Found ? <Found {...props} /> : null; }
