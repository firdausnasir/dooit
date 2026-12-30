<script setup lang="ts">
// Add a bill, or change one. Four fields, and the rest behind More. What he typed is kept
// on this device until he saves or discards it, see lib/drafts.ts.
import { ChevronDown, CircleCheck } from '@lucide/vue';
import { computed, nextTick, ref } from 'vue';
import Alert from '@/components/Alert.vue';
import Choice from '@/components/Choice.vue';
import FormField from '@/components/FormField.vue';
import FormFrame from '@/components/FormFrame.vue';
import MoneyField from '@/components/MoneyField.vue';
import NumberField from '@/components/NumberField.vue';
import RepeatField from '@/components/RepeatField.vue';
import TextField from '@/components/TextField.vue';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select';
import { act } from '@/lib/act';
import { read } from '@/lib/cents';
import { isWhole } from '@/lib/day';
import { show } from '@/lib/dialogs';
import { useDraft } from '@/lib/drafts';
import { useHint } from '@/lib/hint';
import { useOff } from '@/lib/offline';
import { useSave } from '@/lib/save';
import { wide } from '@/lib/wide';
import type { BillForm, BillHint } from '@/types';

const props = defineProps<{ form: BillForm }>();
const off = useOff();
const isNew = props.form.id === null;
const path = isNew ? '/bills' : `/bills/${props.form.id}`;
const { draft, has, remove, reset } = useDraft(`bill:${props.form.id ?? 'new'}`, () => ({ fields: props.form.fields, was: props.form.dueWas }));
const fields = computed(() => draft.value.fields);
const { busy, errors, alert, save } = useSave((name) => name in fields.value);

const PAYS = [
    { value: 'tick', title: 'I tick it' },
    { value: 'auto', title: 'Pays by itself' },
] as const;

// "End this bill" opens the form at its end date.
const ending = location.hash === '#end';
const { subscription, ends, times, note } = fields.value;
const more = ref(ending || subscription || !!ends || !!times || !!note);
const open = computed(() => more.value || ['ends', 'times', 'note'].some((name) => name in errors.value));

type End = 'never' | 'date' | 'times';
const endOf = (): End => {
    if (fields.value.times) return 'times';
    return fields.value.ends || ending ? 'date' : 'never';
};
const end = ref(endOf());
/** Only the answer that he sees is sent. */
function pickEnd(to: End) {
    end.value = to;
    fields.value.ends = '';
    fields.value.times = '';
}
const once = computed(() => fields.value.repeat === 'once');
function clear() {
    reset();
    end.value = endOf();
}

const hint = useHint<BillHint>(
    () => {
        const { due, repeat, every, on, weekend, pays, ends: day, times: count } = fields.value;
        if (!isWhole(due)) return null;
        const query = new URLSearchParams({
            bill: String(props.form.id ?? ''),
            due,
            dueWas: draft.value.was,
            repeat,
            every,
            weekend,
            pays,
            ends: isWhole(day) ? day : '',
            times: count,
        });
        for (const set of on) query.append('on', set);
        return `/api/bill-hint?${query}`;
    },
    { flag: '', text: '', replaces: '', dates: '', last: '' },
);
const amountProblem = computed(() => read(fields.value.amount)?.problem ?? errors.value.amount);

async function send(another = false) {
    if (off.value || read(fields.value.amount)?.problem) return;
    const { key, was } = draft.value;
    const data = isNew ? { ...fields.value, key, another } : { ...fields.value, dueWas: was };
    const saved = await save({ method: isNew ? 'post' : 'put', url: path, data }, [], remove, false);
    if (!saved || !another) return;
    // The page stays, so that the next bill starts with an empty form of its own.
    clear();
    more.value = false;
    await nextTick();
    document.querySelector<HTMLElement>('[data-name] input')?.focus();
}
const drop = () =>
    show({
        kind: 'delete',
        what: props.form.deletes,
        onYes: async () => {
            if (await act({ method: 'delete', url: path }, `${props.form.fields.name} is still there`)) remove();
        },
    });
</script>

<template>
    <FormFrame :title="isNew ? 'Add a bill' : 'Edit bill'" :back="isNew ? '/' : path" :label="isNew ? 'Back to all bills' : 'Back to the bill'" @submit="send()">
        <template #note>
            <p v-if="form.saved" role="status" class="flex shrink-0 items-center gap-1.5 text-[13px] font-semibold tabular-nums">
                <CircleCheck class="size-4.5" aria-hidden="true" />{{ form.saved }}
            </p>
        </template>

        <Alert v-if="alert" v-bind="alert" />
        <TextField v-model="fields.name" data-name label="Name" :error="errors.name" :start="isNew && wide" />
        <div>
            <div class="grid gap-5 lg:grid-cols-2">
                <TextField v-model="fields.due" :label="once ? 'Due date' : 'Next due date'" type="date" :min="form.dueMin" :max="form.dueMax" :error="errors.due" />
                <!-- On a phone the line stands under the date that it is about. -->
                <RepeatField :key="draft.key" v-model="draft.fields" :errors="errors" :hint="hint" />
                <div role="status" class="-mt-3 min-h-6 text-sm leading-6 lg:col-span-2">
                    <span v-if="hint.flag" class="flag mr-2">{{ hint.flag }}</span>{{ hint.text }}
                    <b v-if="hint.replaces" class="block font-semibold">{{ hint.replaces }}</b>
                </div>
            </div>
        </div>
        <Choice v-model="fields.pays" label="How it is paid" :options="[...PAYS]" hint="A standing order or autopay pays by itself." />
        <MoneyField v-model="fields.amount" label="Amount" opt="Leave empty if it varies" placeholder="Varies" :error="amountProblem" />

        <div>
            <button
                type="button"
                class="flex min-h-11 w-full items-center gap-2 rounded-lg text-left text-[15px] font-semibold outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
                :aria-expanded="open"
                @click="more = !open"
            >
                <ChevronDown class="size-4 shrink-0 transition-transform duration-200 ease-(--ease-out)" :class="{ 'rotate-180': open }" aria-hidden="true" />
                <span>More<span class="font-normal text-muted-foreground">: subscription, end date, note or link</span></span>
            </button>
            <div v-if="open" class="mt-3 animate-rise space-y-5">
                <label class="flex min-h-11 cursor-pointer items-center gap-3 text-base"> <Checkbox v-model="fields.subscription" class="size-6" />Subscription </label>
                <div v-if="!once" class="grid gap-3 lg:grid-cols-2">
                    <FormField v-slot="{ bind }" label="Ends">
                        <NativeSelect v-bind="bind" :model-value="end" class="h-13 rounded-2xl bg-card px-4 text-base dark:bg-card" @update:model-value="pickEnd($event as End)">
                            <NativeSelectOption value="never">Never</NativeSelectOption>
                            <NativeSelectOption value="date">On a date</NativeSelectOption>
                            <NativeSelectOption value="times">After a number of times</NativeSelectOption>
                        </NativeSelect>
                    </FormField>
                    <TextField v-if="end === 'date'" v-model="fields.ends" label="End date" type="date" :error="errors.ends" :start="ending" />
                    <NumberField
                        v-else-if="end === 'times'"
                        v-model="fields.times"
                        label="Times"
                        :hint="hint.last ? `The last one is ${hint.last}.` : undefined"
                        :error="errors.times"
                    />
                </div>
                <TextField v-model="fields.note" label="Note or link" opt="Optional" hint="A web address opens the page to pay." :error="errors.note" />
            </div>
        </div>
        <div class="flex min-h-11 justify-between gap-3">
            <Button v-if="has" type="button" variant="quiet" size="text" @click="clear">Discard what I typed</Button>
            <Button v-if="!isNew" type="button" variant="quiet" size="text" class="ml-auto" :disabled="off" @click="drop">Delete this bill</Button>
        </div>

        <template #foot>
            <Button v-if="isNew" type="button" variant="secondary" size="lg" class="px-3" :disabled="busy || off" @click="send(true)">Save, add another</Button>
            <Button type="submit" variant="neon" size="lg" :disabled="busy || off">Save</Button>
        </template>
    </FormFrame>
</template>
