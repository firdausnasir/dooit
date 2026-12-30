<script setup lang="ts">
// A field for a whole number. It stays the text that he typed: the server reads it.
import FormField from '@/components/FormField.vue';
import { Input } from '@/components/ui/input';

defineProps<{ label: string; opt?: string; hint?: string; error?: string; placeholder?: string }>();
const value = defineModel<string>({ required: true });
</script>

<template>
    <FormField v-slot="{ bind }" :label="label" :opt="opt" :hint="hint" :error="error">
        <Input
            v-bind="bind"
            v-model="value"
            inputmode="numeric"
            autocomplete="off"
            enterkeyhint="done"
            maxlength="3"
            :placeholder="placeholder"
            class="h-13 rounded-2xl bg-card px-4 tabular-nums md:text-base dark:bg-card"
        />
    </FormField>
</template>
