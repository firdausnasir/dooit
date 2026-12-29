<script setup lang="ts">
// Another amount for money that was put in before.
import { computed, ref, useId } from 'vue';
import Alert from '@/components/Alert.vue';
import Modal from '@/components/Modal.vue';
import MoneyField from '@/components/MoneyField.vue';
import { Button } from '@/components/ui/button';
import { read } from '@/lib/cents';
import { findPool } from '@/lib/pools';
import { useSave } from '@/lib/save';
import type { PoolRow } from '@/types';

const open = defineModel<boolean>('open', { required: true });
const props = defineProps<{ pool: PoolRow; url: string; amount: string; day: string }>();
const id = useId();
const typed = ref(props.amount);
const pressed = ref(false);
const { busy, errors, alert, save } = useSave((name) => name === 'amount');

const value = computed(() => read(typed.value));
const problem = computed(() => value.value?.problem ?? (pressed.value && !value.value?.cents ? 'More than 0.00.' : errors.value.amount));

function change() {
    pressed.value = true;
    if (!value.value?.cents) return;
    void save({ method: 'patch', url: props.url, data: { amount: typed.value, seen: (findPool(props.pool.id) ?? props.pool).seen } });
}
</script>

<template>
    <Modal v-model:open="open" :title="pool.name" :small="`Put in, ${day}`">
        <Alert v-if="alert" v-bind="alert" />
        <form :id="id" novalidate @submit.prevent="change">
            <MoneyField v-model="typed" label="I put in" big first :error="problem" />
        </form>
        <template #footer>
            <Button type="submit" :form="id" variant="neon" size="lg" :disabled="busy">Save</Button>
        </template>
    </Modal>
</template>
