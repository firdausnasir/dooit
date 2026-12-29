<script setup lang="ts">
// Put money in, or Add. Two places of one height at the bottom in every state, so nothing
// moves while he types. One clear answer is lime. Less than what is asked has two
// answers, so both have an outline and each says what it means. Before there is an amount
// the first is dashed.
import { usePage } from '@inertiajs/vue3';
import { computed, nextTick, ref, shallowRef, useId, watch } from 'vue';
import Alert from '@/components/Alert.vue';
import Modal from '@/components/Modal.vue';
import MoneyField from '@/components/MoneyField.vue';
import { Button } from '@/components/ui/button';
import { centsOf, read, write } from '@/lib/cents';
import { askPool, findPool, pathOf, rowOf } from '@/lib/pools';
import { useSave } from '@/lib/save';
import type { CycleNow, PoolRow } from '@/types';

const open = defineModel<boolean>('open', { required: true });
const props = defineProps<{ pool: PoolRow }>();
const id = useId();

// The page is asked again and again: the pool can change on another device meanwhile.
const kept = shallowRef(props.pool);
const pool = computed(() => findPool(props.pool.id) ?? kept.value);
const until = computed(() => {
    const { cycle, list } = usePage().props as unknown as { cycle?: CycleNow; list?: { cycle: CycleNow } };
    return (cycle ?? list?.cycle)?.until;
});

const typed = ref(props.pool.asks ?? '');
const pressed = ref(false);
const { busy, errors, alert, save } = useSave((name) => name === 'amount');
watch(typed, () => (pressed.value = false));

const asks = computed(() => (pool.value.asks ? centsOf(pool.value.asks) : 0));
const value = computed(() => read(typed.value));
const cents = computed(() => value.value?.cents ?? 0);
const kind = computed(() => {
    if (!cents.value) return 'none';
    if (cents.value < asks.value) return 'less';
    return asks.value && cents.value > asks.value ? 'more' : 'full';
});

const NOT_ZERO = 'More than 0.00.';
const error = computed(() => {
    if (value.value?.problem) return value.value.problem;
    if (pressed.value && !cents.value) return asks.value ? `${NOT_ZERO} For nothing, skip this cycle.` : NOT_ZERO;
    return errors.value.amount;
});

const amount = computed(() => write(cents.value));
const first = computed(() => {
    if (kind.value === 'none') return { variant: 'wait', title: 'I put it in', small: 'Type an amount first' } as const;
    if (kind.value === 'less') return { variant: 'ring', title: `I put in ${amount.value}, more later`, small: `Still asks for ${write(asks.value - cents.value)}` } as const;
    return { variant: 'neon', title: `I put in ${amount.value}`, small: asks.value ? 'Done for this cycle' : `Into ${pool.value.name}` } as const;
});
const sums = computed(() => {
    const balance = cents.value ? { name: 'New balance', value: write(centsOf(pool.value.balance) + cents.value) } : { name: 'Balance now', value: pool.value.balance };
    const asked = { name: until.value ? `Still asked, until ${until.value}` : 'Still asked', value: pool.value.asks };
    return asked.value ? [asked, balance] : [balance];
});

/** rest: that is all for this cycle. */
async function put(rest: boolean) {
    pressed.value = true;
    if (!cents.value) return void nextTick(() => document.querySelector<HTMLElement>('[data-first]')?.focus());
    const { seen } = pool.value;
    const lit = kind.value === 'less' ? [] : [rowOf(props.pool.id)];
    await save({ method: 'post', url: `${pathOf(props.pool)}/amounts`, data: { amount: typed.value, rest, seen } }, lit);
    await look();
}
async function skip() {
    await save({ method: 'post', url: `${pathOf(props.pool)}/skips`, data: { seen: pool.value.seen } });
    await look();
}
async function look() {
    if (errors.value.changed && !findPool(props.pool.id)) kept.value = await askPool(props.pool);
}
</script>

<template>
    <Modal v-model:open="open" :title="pool.name" :small="pool.asks ? 'Put money in' : 'Add money'" stack>
        <Alert v-if="alert" v-bind="alert" />
        <form :id="id" class="space-y-5" novalidate @submit.prevent="put(false)">
            <MoneyField v-model="typed" label="I put in" big first placeholder="0.00" hint="Dooit keeps the record. It moves no money." :error="error" />
        </form>
        <dl class="space-y-2 text-[15px]" aria-live="polite">
            <div v-for="sum in sums" :key="sum.name" class="flex justify-between gap-3">
                <dt class="text-muted-foreground">{{ sum.name }}</dt>
                <dd class="font-semibold tabular-nums">MYR {{ sum.value }}</dd>
            </div>
        </dl>
        <template #footer>
            <Button type="submit" :form="id" size="two" :variant="first.variant" :disabled="busy" :aria-disabled="kind === 'none' || undefined">
                {{ first.title }}<span class="max-w-full truncate text-[13px] leading-snug font-medium">{{ first.small }}</span>
            </Button>
            <template v-if="pool.asks">
                <Button v-if="kind === 'less'" size="two" variant="ring" :disabled="busy" @click="put(true)">
                    That is all for this cycle<span class="text-[13px] leading-snug font-medium">Records {{ amount }}. Asks again next cycle</span>
                </Button>
                <p v-else-if="kind === 'more'" class="grid min-h-15 place-items-center px-4 text-center text-[15px] leading-snug text-muted-foreground">
                    {{ write(cents - asks) }} more than asked. The next cycles ask for less.
                </p>
                <Button v-else size="two" variant="secondary" :disabled="busy" @click="skip">
                    {{ pool.partIn ? 'Skip the rest' : 'Skip this cycle' }}<span class="text-[13px] leading-snug font-medium">Records no money. Asks again next cycle</span>
                </Button>
            </template>
        </template>
    </Modal>
</template>
