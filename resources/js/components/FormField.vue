<script setup lang="ts">
// One field of a form: its label, what is optional about it, and one line under it that
// is the hint, or the reason why the value was refused.
import { useId } from 'vue';
import { Field, FieldError, FieldLabel } from '@/components/ui/field';

defineProps<{ label: string; opt?: string; hint?: string; error?: string }>();
const id = useId();
</script>

<template>
    <Field class="gap-1.5" :data-invalid="!!error || undefined">
        <div class="flex items-baseline justify-between gap-3">
            <FieldLabel :for="id">{{ label }}</FieldLabel>
            <span v-if="opt" :id="`${id}-opt`" class="text-right text-sm text-muted-foreground">{{ opt }}</span>
        </div>
        <slot
            :bind="{ id, 'aria-invalid': !!error || undefined, 'aria-describedby': [opt && `${id}-opt`, (error || hint) && `${id}-more`].filter(Boolean).join(' ') || undefined }"
        />
        <FieldError v-if="error" :id="`${id}-more`">{{ error }}</FieldError>
        <p v-else-if="hint" :id="`${id}-more`" class="text-sm text-muted-foreground">{{ hint }}</p>
    </Field>
</template>
