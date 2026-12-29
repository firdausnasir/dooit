<script setup lang="ts">
// A field for an amount. It stays the text that he typed: the server reads it. big is the
// one amount of a window.
import FormField from '@/components/FormField.vue';
import { Input } from '@/components/ui/input';

defineProps<{ label: string; opt?: string; hint?: string; error?: string; placeholder?: string; big?: boolean; first?: boolean }>();
const value = defineModel<string>({ required: true });
</script>

<template>
    <FormField v-slot="{ bind }" :label="label" :opt="opt" :hint="hint" :error="error">
        <div class="relative flex items-center">
            <span class="pointer-events-none absolute left-4 font-semibold text-muted-foreground" :class="big ? 'text-base' : 'text-sm'" aria-hidden="true">MYR</span>
            <Input
                v-bind="bind"
                v-model="value"
                inputmode="decimal"
                autocomplete="off"
                enterkeyhint="done"
                :placeholder="placeholder"
                :data-first="first || undefined"
                class="rounded-2xl bg-card tabular-nums dark:bg-card"
                :class="big ? 'h-16 pl-17 text-[1.75rem]! font-bold' : 'h-13 pl-14.5 md:text-base'"
            />
        </div>
    </FormField>
</template>
