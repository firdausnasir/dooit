import { act } from '@/lib/act';
import { choose } from '@/lib/dialogs';
import type { Transaction } from '@/types';

const url = '/settings/shops';

export const changeCategory = (row: Transaction, categories: string[]) =>
    choose({
        title: 'Change category',
        text: `${row.title}. This changes every purchase from this shop.`,
        value: row.group,
        options: categories.map((c) => ({ value: c, title: c })),
        onPick: (category) => act({ method: 'put', url, data: { id: row.id, category } }, { method: 'put', url, data: { id: row.id, category: row.own } }),
    });
