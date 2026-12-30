<script setup lang="ts">
// How often a bill comes. One answer is enough for most of them, and Custom opens a box
// with the rest. The dates that it gives stand under it, so that he sees what he set.
import { Plus, X } from '@lucide/vue';
import { computed, ref } from 'vue';
import FormField from '@/components/FormField.vue';
import NumberField from '@/components/NumberField.vue';
import { Button } from '@/components/ui/button';
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select';
import { unbroken } from '@/lib/day';
import { KINDS, READY, UNITS, WEEKENDS, joined, partsOf, readyOf, whichOf } from '@/lib/repeat';
import type { BillFields, BillHint } from '@/types';

const props = defineProps<{ errors: Record<string, string>; hint: BillHint }>();
const fields = defineModel<BillFields>({ required: true });

const SELECT = 'h-13 rounded-2xl bg-card px-4 text-base dark:bg-card';
const SET = `${SELECT} max-[359px]:pr-7 max-[359px]:pl-3 max-[359px]:text-[15px]`;
const MOST_DAYS = 6;

// Custom stays open while he sets something that is also a ready answer.
const opened = ref(false);
const ready = computed(() => (opened.value ? undefined : readyOf(fields.value)));
function pick(value: string) {
    const answer = READY.find((one) => one.value === value);
    opened.value = !answer;
    if (answer) Object.assign(fields.value, answer.to);
    else if (fields.value.repeat === 'once') fields.value.repeat = 'month';
}

function pickUnit(unit: BillFields['repeat']) {
    fields.value.repeat = unit;
    if (unit !== 'month') fields.value.on = [];
}
const several = computed(() => (fields.value.every.trim() || '1') !== '1');

const days = computed(() => fields.value.on.map(partsOf));
const put = (at: number, set: string) => (fields.value.on = fields.value.on.map((was, i) => (i === at ? set : was)));
const drop = (at: number) => (fields.value.on = fields.value.on.filter((_, i) => i !== at));
/** The first one is the day of the due date, and the next ones are days that are not there yet. */
function add() {
    const { due, on } = fields.value;
    const first = String(Number(due.slice(8)) || 1);
    const free = [first, '1', '15', 'last', '10', '20', '25'].find((set) => !on.includes(set));
    fields.value.on = [...on, free ?? '5'];
}
const short = computed(() => days.value.some(({ which, kind }) => !kind && Number(which) > 28));
const dates = computed(() => props.hint.dates.split(', ').map(unbroken).join(', '));
</script>

<template>
    <FormField v-slot="{ bind }" label="Repeats" :error="errors.repeat" class="max-lg:order-last">
        <NativeSelect v-bind="bind" :model-value="ready?.value ?? 'custom'" :class="SELECT" @update:model-value="pick(String($event))">
            <NativeSelectOption v-for="answer in READY" :key="answer.value" :value="answer.value">{{ answer.label }}</NativeSelectOption>
            <NativeSelectOption value="custom">Custom</NativeSelectOption>
        </NativeSelect>
    </FormField>
    <div v-if="!ready" role="group" aria-label="Custom repeat" class="order-last animate-rise space-y-5 rounded-3xl bg-muted p-4 lg:col-span-2">
        <div class="grid grid-cols-[5.5rem_minmax(0,1fr)] gap-3">
            <NumberField v-model="fields.every" label="Every" placeholder="1" />
            <FormField v-slot="{ bind }" label="Unit">
                <NativeSelect v-bind="bind" :model-value="fields.repeat" :class="SELECT" @update:model-value="pickUnit($event as BillFields['repeat'])">
                    <NativeSelectOption v-for="unit in UNITS" :key="unit.value" :value="unit.value">{{ several ? unit.more : unit.one }}</NativeSelectOption>
                </NativeSelect>
            </FormField>
            <p v-if="errors.every" role="alert" class="col-span-2 -mt-1 text-sm text-destructive">{{ errors.every }}</p>
        </div>

        <fieldset v-if="fields.repeat === 'month'" class="min-w-0 space-y-2">
            <legend class="mb-1.5 text-sm font-medium">{{ days.length ? 'On these days' : 'On the day of the due date' }}</legend>
            <div
                v-for="(day, i) in days"
                :key="i"
                class="grid grid-cols-[minmax(0,2fr)_minmax(0,3fr)_2.75rem] items-center gap-2 *:w-full max-[359px]:grid-cols-[4.75rem_minmax(0,1fr)_2.75rem] max-[359px]:gap-1.5"
            >
                <NativeSelect :model-value="day.which" :aria-label="`Which one, ${i + 1}`" :class="SET" @update:model-value="put(i, joined(String($event), day.kind))">
                    <NativeSelectOption v-for="which in whichOf(day.kind)" :key="which.value" :value="which.value">{{ which.label }}</NativeSelectOption>
                </NativeSelect>
                <NativeSelect :model-value="day.kind" :aria-label="`Kind of day, ${i + 1}`" :class="SET" @update:model-value="put(i, joined(day.which, String($event)))">
                    <NativeSelectOption v-for="kind in KINDS" :key="kind.value" :value="kind.value">{{ kind.label }}</NativeSelectOption>
                </NativeSelect>
                <Button type="button" variant="ghost" size="icon" class="size-11 rounded-full" :aria-label="`Remove day ${i + 1}`" @click="drop(i)">
                    <X class="size-4.5" aria-hidden="true" />
                </Button>
            </div>
            <p v-if="errors.on" role="alert" class="text-sm text-destructive">{{ errors.on }}</p>
            <p v-if="short" class="text-sm text-muted-foreground">A shorter month uses its last day.</p>
            <Button v-if="days.length < MOST_DAYS" type="button" variant="secondary" size="pill" class="bg-card" @click="add">
                <Plus class="size-4" aria-hidden="true" />{{ days.length ? 'Another day' : 'Set the days' }}
            </Button>
        </fieldset>

        <FormField v-slot="{ bind }" label="On a weekend" :error="errors.weekend">
            <NativeSelect v-bind="bind" v-model="fields.weekend" :class="SELECT">
                <NativeSelectOption v-for="weekend in WEEKENDS" :key="weekend.value" :value="weekend.value">{{ weekend.label }}</NativeSelectOption>
            </NativeSelect>
        </FormField>

        <p role="status" class="min-h-6 text-sm leading-6 text-muted-foreground">
            <template v-if="hint.dates"><b class="font-semibold text-foreground">Due</b> {{ dates }}</template>
        </p>
    </div>
</template>
