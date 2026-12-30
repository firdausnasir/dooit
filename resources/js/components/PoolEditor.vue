<script setup lang="ts">
// Add a pool, or change one. A name is enough. What he typed is kept on this device until
// he saves or discards it, see lib/drafts.ts.
import { computed } from 'vue';
import Alert from '@/components/Alert.vue';
import FormFrame from '@/components/FormFrame.vue';
import MoneyField from '@/components/MoneyField.vue';
import TextField from '@/components/TextField.vue';
import { Button } from '@/components/ui/button';
import { act } from '@/lib/act';
import { read } from '@/lib/cents';
import { isWhole } from '@/lib/day';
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
const { draft, has, remove, reset } = useDraft(`pool:${props.form.id ?? 'new'}`, () => props.form);
const fields = computed(() => draft.value.fields);
const { busy, errors, alert, save } = useSave((name) => name in fields.value);

const problem = (name: 'balance' | 'goal') => read(fields.value[name])?.problem ?? errors.value[name];
const hint = useHint<PoolHint>(
    () => {
        const { balance, goal, by } = fields.value;
        if (!isWhole(by)) return null;
        return `/api/pool-hint?${new URLSearchParams({ pool: String(props.form.id ?? ''), balance, goal, by })}`;
    },
    { cycles: '', amount: '', text: '' },
);

function send() {
    const { balance, goal, name, by } = fields.value;
    if (off.value || read(balance)?.problem || read(goal)?.problem) return;
    const data = isNew ? { name, balance, goal, by, key: draft.value.key } : { name, goal, by };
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
        <TextField v-model="fields.by" label="Reach it by" type="date" opt="Optional" :min="isNew ? form.today : undefined" :error="errors.by" />
        <!-- He gives the date, and Dooit counts the cycles to it. It is as high without a date. -->
        <div role="status" class="flex min-h-17 flex-col justify-center rounded-2xl bg-muted px-4 py-2.5 text-sm leading-snug text-muted-foreground">
            <p :class="{ 'text-[17px] font-bold text-foreground': hint.cycles && !hint.amount }">{{ hint.cycles || 'Pick a date, and Dooit counts the cycles to it.' }}</p>
            <p v-if="hint.amount" class="text-[17px] text-foreground tabular-nums"><b>MYR {{ hint.amount }}</b> {{ hint.text }}</p>
        </div>
        <div class="flex min-h-11 justify-between gap-3">
            <Button v-if="has" type="button" variant="quiet" size="text" @click="reset">Discard what I typed</Button>
            <Button v-if="!isNew" type="button" variant="quiet" size="text" class="ml-auto" :disabled="off" @click="drop">Delete this pool</Button>
        </div>
        <template #foot><Button type="submit" variant="neon" size="lg" :disabled="busy || off">Save</Button></template>
    </FormFrame>
</template>
