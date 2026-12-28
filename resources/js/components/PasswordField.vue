<script setup lang="ts">
import { ref, useId } from 'vue';
import { Field, FieldError, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';

defineProps<{ label: string; error?: string; autocomplete?: string; name?: string }>();
const value = defineModel<string>({ required: true });
const shown = ref(false);
const id = useId();
</script>

<template>
    <Field :data-invalid="!!error || undefined">
        <FieldLabel :for="id">{{ label }}</FieldLabel>
        <div class="relative">
            <Input
                :id="id"
                v-model="value"
                :type="shown ? 'text' : 'password'"
                class="h-12 rounded-xl pr-18"
                :name="name"
                :autocomplete="autocomplete ?? 'off'"
                autocapitalize="none"
                spellcheck="false"
                :aria-invalid="!!error"
                :aria-describedby="error ? `${id}-error` : undefined"
            />
            <button
                type="button"
                :aria-pressed="shown"
                aria-label="Show password"
                class="absolute inset-y-1 right-1 rounded-lg px-3 text-sm font-semibold text-primary outline-none hover:bg-accent focus-visible:ring-3 focus-visible:ring-ring/50"
                @click="shown = !shown"
            >
                {{ shown ? 'Hide' : 'Show' }}
            </button>
        </div>
        <FieldError v-if="error" :id="`${id}-error`">{{ error }}</FieldError>
    </Field>
</template>
