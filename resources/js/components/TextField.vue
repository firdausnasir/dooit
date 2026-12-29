<script setup lang="ts">
// A field for a word or a date. A date comes and goes as 2026-12-29, and the browser
// shows it in the way of the device. start: the focus goes here when the page opens, see
// app.ts. first: the same for a window.
import FormField from '@/components/FormField.vue';
import { Input } from '@/components/ui/input';

defineProps<{ label: string; opt?: string; hint?: string; error?: string; type?: string; min?: string; max?: string; first?: boolean; start?: boolean }>();
const value = defineModel<string>({ required: true });
</script>

<template>
    <FormField v-slot="{ bind }" :label="label" :opt="opt" :hint="hint" :error="error">
        <Input
            v-bind="bind"
            v-model="value"
            :type="type ?? 'text'"
            autocomplete="off"
            :min="min"
            :max="max"
            :data-first="first || undefined"
            :data-start="start || undefined"
            class="h-13 rounded-2xl bg-card px-4 md:text-base dark:bg-card"
        />
    </FormField>
</template>
