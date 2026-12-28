// The two small things that can be changed about what Dooit read: what a card is called,
// and which category a shop belongs to.
import { Link } from 'framework7-react';
import { act, card, set, store } from '../lib/store.js';
import { Form, Modal, TextField, choose, closeModal } from '../parts.jsx';

export const EditLink = ({ id }) => <Link href="#" onClick={() => set({ modal: { name: 'card', id } })}>Edit</Link>;

export function EditCard({ id }) {
  const c = card(id);
  const same = store.data.cards.filter((x) => x.printed === c.printed).length;
  const kind = c.kind === 'Bank account' ? 'account' : 'card';
  const url = `/api/cards/${id}`;
  const save = async ({ name, bank }) => {
    const was = { name: c.own, bank: c.ownBank };
    if (name.trim() === c.name && bank.trim() === c.bank) return closeModal();
    if (await act(['POST', url, { name, bank }], 'Saved', ['POST', url, was])) closeModal();
  };
  return (
    <Modal title={`Edit ${kind} ${c.last4}`}>
      <Form action="Save" onSave={save}>
        <TextField name="name" label={kind === 'card' ? 'Card name' : 'Account name'} value={c.name} placeholder={c.bank} max={40} />
        <TextField name="bank" label="Bank name" value={c.bank} placeholder={c.printed} max={40} hint={same > 1 ? `Changes all ${same} cards from this bank` : null} />
      </Form>
    </Modal>
  );
}

export const changeCategory = (row) => choose({
  title: 'Change category',
  text: `${row.title}. This changes every purchase from this shop.`,
  value: row.group,
  options: store.data.categories.map((c) => [c, c]),
  onPick: (category) => act(['POST', '/api/category', { id: row.id, category }], `Now in ${category}`, ['POST', '/api/category', { id: row.id, category: row.own }]),
});
