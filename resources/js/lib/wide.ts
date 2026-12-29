// Whether two columns stand side by side, at the same width as Tailwind's lg. The phone
// and the desktop are two uses with two layouts. A part draws one of them, never both, or
// a screen reader meets everything twice.
import { shallowRef } from 'vue';

const query = matchMedia('(min-width: 1024px)');
export const wide = shallowRef(query.matches);
query.addEventListener('change', () => (wide.value = query.matches));
