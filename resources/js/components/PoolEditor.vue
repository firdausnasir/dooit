<script setup lang="ts">
// Add a pool, or change one. A name is enough. What he typed is kept on this device until
// he saves or discards it, see lib/drafts.ts.
import { computed } from 'vue';
import Alert from '@/components/Alert.vue';
import FormFrame from '@/components/FormFrame.vue';
import MoneyField from '@/components/MoneyField.vue';
import NumberField from '@/components/NumberField.vue';
import TextField from '@/components/TextField.vue';
import { Button } from '@/components/ui/button';
import { act } from '@/lib/act';
import { read } from '@/lib/cents';
import { show } from '@/lib/dialogs';
import { useDraft } from '@/lib/drafts';
import { useHint } from '@/lib/hint';
import { useOff } from '@/lib/offline';
import { useSave } from '@/lib/save';
import { wide } from '@/lib/wide';
import type { PoolForm, PoolHint } from '@/types';

const props = defineProps<{ form: PoolForm }>();
const off = useOff();
const isNew = props.form.id === null;
const path = isNew ? '/pools' : `/pools/${props.form.id}`;
const { draft, has, remove, reset } = useDraft(`pool:${props.form.id ?? 'new'}`, () => ({ fields: props.form.fields, was: props.form.fields.cycles }));
const fields = computed(() => draft.value.fields);
const { busy, errors, alert, save } = useSave((name) => name in fields.value);

const problem = (name: 'balance' | 'goal') => read(fields.value[name])?.problem ?? errors.value[name];
const hint = useHint<PoolHint>(
    () => {
        const { balance, goal, cycles } = fields.value;
        if (!goal || !cycles) return null;
        return `/api/pool-hint?${new URLSearchParams({ pool: String(props.form.id ?? ''), balance, goal, cycles, cyclesWas: draft.value.was })}`;
    },
    { amount: '', text: '' },
);

function send() {
    const { balance, goal, name, cycles } = fields.value;
    if (off.value || read(balance)?.problem || read(goal)?.problem) return;
    const data = isNew ? { name, balance, goal, cycles, key: draft.value.key } : { name, goal, cycles, cyclesWas: draft.value.was };
    void save({ method: isNew ? 'post' : 'put', url: path, data }, [], remove, false);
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
    <FormFrame :title="isNew ? 'Add a pool' : 'Edit pool'" :back="path" :label="isNew ? 'Back to all pools' : 'Back to the pool'" @submit="send">
        <Alert v-if="alert" v-bind="alert" />
        <TextField v-model="fields.name" label="Name" :error="errors.name" :start="isNew && wide" />
        <MoneyField v-if="isNew" v-model="fields.balance" label="In it now" opt="Empty means 0.00" :error="problem('balance')" />
        <MoneyField v-model="fields.goal" label="Goal" opt="Optional" :error="problem('goal')" />
        <NumberField v-model="fields.cycles" label="Cycles to reach it" opt="Optional" hint="This cycle is the first one." :error="errors.cycles" />
        <p role="status" class="min-h-6 text-[15px]">
            <template v-if="hint.amount"><b class="tabular-nums">MYR {{ hint.amount }}</b> {{ hint.text }}</template>
        </p>
        <div class="flex min-h-11 justify-between gap-3">
            <Button v-if="has" type="button" variant="quiet" size="text" @click="reset">Discard what I typed</Button>
            <Button v-if="!isNew" type="button" variant="quiet" size="text" class="ml-auto" :disabled="off" @click="drop">Delete this pool</Button>
        </div>
        <template #foot><Button type="submit" variant="neon" size="lg" :disabled="busy || off">Save</Button></template>
    </FormFrame>
</template>
