<script setup lang="ts">
import { ref } from 'vue';
import Modal from '@/components/Modal.vue';
import { Button } from '@/components/ui/button';
import { Field, FieldDescription, FieldError, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { say, send } from '@/lib/act';
import type { Card } from '@/types';

const open = defineModel<boolean>('open', { required: true });
const props = defineProps<{ card: Card }>();

const name = ref(props.card.name);
const bank = ref(props.card.bank);
const busy = ref(false);
const error = ref('');
const { kind } = props.card;
const url = `/cards/${props.card.id}`;

async function save() {
    if (busy.value) return;
    if (name.value.trim() === props.card.name && bank.value.trim() === props.card.bank) {
        open.value = false;
        return;
    }
    const was = { name: props.card.own, bank: props.card.ownBank };
    busy.value = true;
    const { problem, text } = await send({ method: 'patch', url, data: { name: name.value, bank: bank.value } });
    busy.value = false;
    error.value = problem ?? '';
    if (problem) return;
    open.value = false;
    say(text, () => void send({ method: 'patch', url, data: was }).then((r) => say(r.problem ?? 'Undone')));
}
</script>

<template>
    <Modal v-model:open="open" :title="`Edit ${kind} ${card.last4}`">
        <form id="edit-card" class="space-y-5 px-1 pt-1" novalidate @submit.prevent="save">
            <Field>
                <FieldLabel for="card-name">{{ kind === 'card' ? 'Card name' : 'Account name' }}</FieldLabel>
                <Input id="card-name" v-model="name" class="h-13 rounded-2xl" :placeholder="card.bank" maxlength="40" autocomplete="off" spellcheck="false" />
            </Field>
            <Field>
                <FieldLabel for="bank-name">Bank name</FieldLabel>
                <Input id="bank-name" v-model="bank" class="h-13 rounded-2xl" :placeholder="card.printed" maxlength="40" autocomplete="off" spellcheck="false" />
                <FieldDescription v-if="card.sameBank > 1">Changes all {{ card.sameBank }} cards from this bank</FieldDescription>
            </Field>
            <FieldError v-if="error">{{ error }}</FieldError>
        </form>
        <template #footer><Button type="submit" form="edit-card" size="lg" :disabled="busy">Save</Button></template>
    </Modal>
</template>
