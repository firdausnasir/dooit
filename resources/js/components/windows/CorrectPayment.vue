<script setup lang="ts">
// One past payment: its amount and its day, and the way back when it was not paid at all.
import { computed, ref, useId } from 'vue';
import Alert from '@/components/Alert.vue';
import Modal from '@/components/Modal.vue';
import MoneyField from '@/components/MoneyField.vue';
import TextField from '@/components/TextField.vue';
import { Button } from '@/components/ui/button';
import { read } from '@/lib/cents';
import { today } from '@/lib/day';
import { useSave } from '@/lib/save';
import type { Payment } from '@/types';

const open = defineModel<boolean>('open', { required: true });
const props = defineProps<{ name: string; payment: Payment }>();
const id = useId();
const amount = ref(props.payment.amount ?? '');
const paidOn = ref(props.payment.paidOn);
const { busy, errors, alert, save } = useSave((name) => name === 'amount' || name === 'paidOn');

const problem = computed(() => read(amount.value)?.problem ?? errors.value.amount);
const undoLabel = computed(() => ((props.payment.undo?.payments ?? 0) > 1 ? `Undo ${props.payment.undo?.payments} payments` : 'Undo this payment'));

function correct() {
    if (read(amount.value)?.problem) return;
    void save({ method: 'patch', url: props.payment.correctUrl, data: { amount: amount.value, paidOn: paidOn.value } });
}
</script>

<template>
    <Modal v-model:open="open" :title="name" :small="payment.label">
        <Alert v-if="alert" v-bind="alert" />
        <form :id="id" class="space-y-5" novalidate @submit.prevent="correct">
            <MoneyField v-model="amount" label="Amount" big first hint="Leave it empty if you do not know." :error="problem" />
            <TextField v-model="paidOn" label="Paid on" type="date" :max="today()" :error="errors.paidOn" />
        </form>
        <div v-if="payment.undo || payment.notPaid" class="flex">
            <Button v-if="payment.undo" variant="quiet" size="text" :disabled="busy" @click="save(payment.undo.change)">{{ undoLabel }}</Button>
            <Button v-else-if="payment.notPaid" variant="quiet" size="text" :disabled="busy" @click="save(payment.notPaid)">Not paid?</Button>
        </div>
        <template #footer>
            <Button type="submit" :form="id" variant="neon" size="lg" :disabled="busy">Save</Button>
        </template>
    </Modal>
</template>
