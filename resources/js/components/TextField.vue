<script setup lang="ts">
// A field for a word or a date. A date comes and goes as 2026-12-29, and the browser
// shows it in the way of the device. start: the focus goes here when the page opens, see
// app.ts. first: the same for a window. An iPhone shows an empty date as an empty box, so it
// gets a calendar there. Other browsers draw their own.
import { Calendar } from '@lucide/vue';
import FormField from '@/components/FormField.vue';
import { Input } from '@/components/ui/input';

defineProps<{ label: string; opt?: string; hint?: string; error?: string; type?: string; min?: string; max?: string; first?: boolean; start?: boolean }>();
const value = defineModel<string>({ required: true });
</script>

<template>
    <FormField v-slot="{ bind }" :label="label" :opt="opt" :hint="hint" :error="error">
        <div class="relative">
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
            <Calendar
                v-if="type === 'date'"
                class="pointer-events-none absolute inset-y-0 right-4 my-auto hidden size-5 text-muted-foreground supports-[-webkit-touch-callout:none]:block"
                aria-hidden="true"
            />
        </div>
    </FormField>
</template>
