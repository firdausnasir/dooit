<script setup lang="ts">
// A tick on a bill that varies: the amount and the day, for one date.
import { Check } from '@lucide/vue';
import { computed, ref, useId } from 'vue';
import Alert from '@/components/Alert.vue';
import Modal from '@/components/Modal.vue';
import MoneyField from '@/components/MoneyField.vue';
import TextField from '@/components/TextField.vue';
import { Button } from '@/components/ui/button';
import { rowOf } from '@/lib/bills';
import { read } from '@/lib/cents';
import { today } from '@/lib/day';
import { useSave } from '@/lib/save';
import type { CatchUp } from '@/types';

const open = defineModel<boolean>('open', { required: true });
const props = defineProps<{ title: string; group: CatchUp['groups'][number] }>();
const id = useId();
const [date] = props.group.dates;
const max = today();
const amount = ref<string>(date.amount);
const paidOn = ref(max);
const { busy, errors, alert, save } = useSave((name) => name === 'dates.0.amount' || name === 'paidOn');

const problem = computed(() => read(amount.value)?.problem ?? errors.value['dates.0.amount']);
const hint = computed(() => `${props.group.last ? `Last time MYR ${props.group.last}. ` : ''}Leave it empty if you do not know.`);

function mark() {
    if (read(amount.value)?.problem) return;
    const { bill, due } = date;
    const data = { dates: [{ bill, due, amount: amount.value }], paidOn: paidOn.value === max ? 'today' : paidOn.value };
    void save({ method: 'post', url: '/ticks', data }, [rowOf(bill)]);
}
</script>

<template>
    <Modal v-model:open="open" :title="title">
        <Alert v-if="alert" v-bind="alert" />
        <form :id="id" class="space-y-5" novalidate @submit.prevent="mark">
            <MoneyField v-model="amount" label="Amount" big first :hint="hint" :error="problem" />
            <TextField v-model="paidOn" label="Paid on" type="date" :max="max" :error="errors.paidOn" />
        </form>
        <template #footer>
            <Button type="submit" :form="id" variant="neon" size="lg" :disabled="busy"><Check class="size-5" stroke-width="2.5" aria-hidden="true" />Mark paid</Button>
        </template>
    </Modal>
</template>
