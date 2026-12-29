// The two layouts of a product, as pictures for the pile: the menu on the left or on top. On a phone both look the same, so there is no pile there.
import type { Layout } from '../../kit/layout';
import type { Pile } from './LayoutPile';
import './two-looks.css';

const LOOKS: { id: Layout; name: string; note: string }[] = [{ id: 'side', name: 'Menu trái', note: 'Dễ làm quen, thấy hết các mục' }, { id: 'top', name: 'Menu ngang', note: 'Trang rộng hơn, bộ lọc luôn mở' }];
/** `files`: the real screenshots of the product by their path, made by tools/layout-pictures.mjs. */
export function twoLooks(files: Record<string, string>): Pile {
  const picture = (name: string) => files[`./bo-cuc/${name}.webp`] ?? '';
  return { wide: LOOKS.map((x) => ({ ...x, small: picture(x.id + '-nho'), large: picture(x.id) })), phone: [], everybody: 'Đổi cho cả công ty' };
}
