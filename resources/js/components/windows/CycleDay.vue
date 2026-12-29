<script setup lang="ts">
// The day on which his cycle starts. The dates it gives show before he saves.
import { usePage } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import Alert from '@/components/Alert.vue';
import DayPicker from '@/components/DayPicker.vue';
import Modal from '@/components/Modal.vue';
import { Button } from '@/components/ui/button';
import { useSave } from '@/lib/save';
import type { SettingsIndexProps } from '@/types';

const open = defineModel<boolean>('open', { required: true });
const { cycle, days } = usePage().props as unknown as SettingsIndexProps;
const day = ref(cycle.day);
const same = computed(() => day.value === cycle.day);
const span = computed(() => days.find((d) => d.day === day.value)?.span ?? '');
const { busy, alert, save } = useSave();
const change = () => save({ method: 'put', url: '/settings/cycle', data: { day: day.value } });
</script>

<template>
    <Modal v-model:open="open" title="Pick the start day">
        <Alert v-if="alert" v-bind="alert" />
        <DayPicker v-model="day" label="Your cycle starts on" :now="cycle.day" />
        <dl class="space-y-2 text-[15px]" aria-live="polite">
            <div class="flex justify-between gap-3 text-muted-foreground">
                <dt>Now, day {{ cycle.day }}</dt>
                <dd>{{ cycle.span }}</dd>
            </div>
            <div class="flex justify-between gap-3 font-semibold">
                <dt>With day {{ day }}</dt>
                <dd>{{ span }}</dd>
            </div>
        </dl>
        <p class="text-sm text-muted-foreground">Counts follow the new dates. No payment or balance changes. A shorter month uses its last day.</p>
        <template #footer>
            <Button variant="neon" size="lg" class="tabular-nums" :disabled="busy || same" @click="change">{{ same ? 'Pick another day' : `Change to day ${day}` }}</Button>
        </template>
    </Modal>
</template>
