<script setup lang="ts">
// What the pool really has. For interest, a withdrawal or a mistake.
import { computed, ref, useId } from 'vue';
import Alert from '@/components/Alert.vue';
import Modal from '@/components/Modal.vue';
import MoneyField from '@/components/MoneyField.vue';
import { Button } from '@/components/ui/button';
import { centsOf, read, write } from '@/lib/cents';
import { findPool, pathOf } from '@/lib/pools';
import { useSave } from '@/lib/save';
import type { PoolRow } from '@/types';

const open = defineModel<boolean>('open', { required: true });
const props = defineProps<{ pool: PoolRow }>();
const id = useId();
const pool = computed(() => findPool(props.pool.id) ?? props.pool);
const typed = ref(props.pool.balance);
const pressed = ref(false);
const { busy, errors, alert, save } = useSave((name) => name === 'balance');

const value = computed(() => read(typed.value));
const problem = computed(() => value.value?.problem ?? (pressed.value && !value.value ? 'Type what is in it, 0.00 or more.' : errors.value.balance));
const change = computed(() => {
    if (value.value?.cents === undefined) return `MYR ${pool.value.balance} now.`;
    const more = value.value.cents - centsOf(pool.value.balance);
    if (!more) return 'The same as now.';
    return more > 0 ? `MYR ${write(more)} more than now.` : `MYR ${write(-more)} less than now.`;
});

function correct() {
    pressed.value = true;
    if (value.value?.cents === undefined) return;
    void save({ method: 'post', url: `${pathOf(pool.value)}/corrections`, data: { balance: typed.value, seen: pool.value.seen } });
}
</script>

<template>
    <Modal v-model:open="open" title="Correct balance">
        <Alert v-if="alert" v-bind="alert" />
        <form :id="id" novalidate @submit.prevent="correct">
            <MoneyField v-model="typed" :label="`${pool.name} has`" big first :error="problem" />
        </form>
        <p class="text-[15px] leading-relaxed" aria-live="polite">
            <b class="tabular-nums">{{ change }}</b> <span class="text-muted-foreground">This does not count as money put in.</span>
        </p>
        <template #footer>
            <Button type="submit" :form="id" variant="neon" size="lg" :disabled="busy">Save balance</Button>
        </template>
    </Modal>
</template>
