<script setup lang="ts">
// Several dates at once: Catch up, or one bill with more than one unpaid date. All of them
// are ticked, and he takes out what he did not pay.
import { Check } from '@lucide/vue';
import { computed, reactive, ref, useId } from 'vue';
import Alert from '@/components/Alert.vue';
import Choice from '@/components/Choice.vue';
import Modal from '@/components/Modal.vue';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Input } from '@/components/ui/input';
import { rowOf } from '@/lib/bills';
import { read } from '@/lib/cents';
import { useSave } from '@/lib/save';
import type { CatchUp } from '@/types';

const open = defineModel<boolean>('open', { required: true });
const props = defineProps<{ title: string; groups: CatchUp['groups'] }>();
const id = useId();

const groups = reactive(props.groups.map((group) => ({ ...group, dates: group.dates.map((date) => ({ ...date, amount: date.amount as string, on: true })) })));
const chosen = computed(() => groups.flatMap((group) => group.dates.filter((date) => date.on)));
const paidOn = ref<'due' | 'today'>('due');
const DAYS = [
    { value: 'due', title: 'Their due dates' },
    { value: 'today', title: 'Today' },
] as const;
const { busy, errors, alert, save } = useSave((name) => /^dates\.\d+\.amount$/.test(name));

type Date = (typeof groups)[number]['dates'][number];
const sent = ref<Date[]>([]);
/** The server names a date by its place in what was sent. */
const problem = (date: Date) => read(date.amount)?.problem ?? errors.value[`dates.${sent.value.indexOf(date)}.amount`];

function mark() {
    if (!chosen.value.length || chosen.value.some((date) => read(date.amount)?.problem)) return;
    sent.value = chosen.value;
    const dates = chosen.value.map(({ bill, due, amount }) => ({ bill, due, amount }));
    void save({ method: 'post', url: '/ticks', data: { dates, paidOn: paidOn.value } }, [...new Set(dates.map(({ bill }) => rowOf(bill)))]);
}
</script>

<template>
    <Modal v-model:open="open" :title="title" text="Untick what you did not pay.">
        <Alert v-if="alert" v-bind="alert" />
        <form :id="id" class="space-y-5" novalidate @submit.prevent="mark">
            <section v-for="group in groups" :key="group.bill">
                <div v-if="groups.length > 1 || group.last" class="mb-1.5 flex items-baseline justify-between gap-3 px-1">
                    <h3 class="min-w-0 text-base font-bold wrap-anywhere" :class="{ 'sr-only': groups.length < 2 }">{{ group.name }}</h3>
                    <p v-if="group.last" class="shrink-0 text-[13px] text-muted-foreground">Last time MYR {{ group.last }}</p>
                </div>
                <ul class="rounded-2xl ring-1 ring-border [&>li+li]:border-t">
                    <li v-for="date in group.dates" :key="date.due" class="px-3 py-1.5">
                        <div class="flex items-center gap-3">
                            <label class="flex min-h-11 min-w-0 flex-1 cursor-pointer items-center gap-3 text-base font-medium">
                                <Checkbox v-model="date.on" class="size-6" :aria-label="`${group.name}, ${date.label}`"
                                    ><Check class="size-4" stroke-width="3" aria-hidden="true"
                                /></Checkbox>
                                {{ date.label }}
                            </label>
                            <div class="relative flex w-36 shrink-0 items-center">
                                <span class="pointer-events-none absolute left-3 text-[11px] font-semibold text-muted-foreground" aria-hidden="true">MYR</span>
                                <Input
                                    v-model="date.amount"
                                    inputmode="decimal"
                                    autocomplete="off"
                                    placeholder="Optional"
                                    :disabled="!date.on"
                                    :aria-label="`Amount for ${group.name}, ${date.label}`"
                                    :aria-invalid="!!problem(date) || undefined"
                                    class="h-11 rounded-xl bg-card pr-2 pl-11 tabular-nums md:text-base dark:bg-card"
                                />
                            </div>
                        </div>
                        <p v-if="problem(date)" role="alert" class="pb-1 text-right text-sm text-destructive">{{ problem(date) }}</p>
                    </li>
                </ul>
            </section>
            <Choice v-model="paidOn" label="Paid on" :options="[...DAYS]" />
        </form>
        <template #footer>
            <Button type="submit" :form="id" variant="neon" size="lg" class="tabular-nums" :disabled="busy || !chosen.length">
                <Check class="size-5" stroke-width="2.5" aria-hidden="true" />Mark {{ chosen.length }} {{ chosen.length === 1 ? 'payment' : 'payments' }} paid
            </Button>
        </template>
    </Modal>
</template>
