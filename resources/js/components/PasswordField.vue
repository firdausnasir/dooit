<script setup lang="ts">
import { onUnmounted, ref, useId } from 'vue';
import { Field, FieldError, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { gaze } from '@/lib/eyes';

defineProps<{ label: string; error?: string; autocomplete?: string; name?: string }>();
const value = defineModel<string>({ required: true });
const shown = ref(false);
const id = useId();

// The eyes do not read a password: they shut while it is typed, and look at one that
// its owner chose to show.
const watch = (inside: boolean) => (gaze.value = !inside ? 'look' : shown.value ? 'down' : 'shut');
function toggle() {
    shown.value = !shown.value;
    watch(true);
}
onUnmounted(() => watch(false));
</script>

<template>
    <Field :data-invalid="!!error || undefined">
        <FieldLabel :for="id">{{ label }}</FieldLabel>
        <div class="relative" @focusin="watch(true)" @focusout="watch(false)">
            <Input
                :id="id"
                v-model="value"
                :type="shown ? 'text' : 'password'"
                class="h-13 rounded-2xl bg-card pr-18 dark:bg-card"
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
                class="absolute inset-y-1.5 right-1.5 rounded-xl px-3 text-sm font-semibold text-primary outline-none hover:bg-accent focus-visible:ring-3 focus-visible:ring-ring/50"
                @click="toggle"
            >
                {{ shown ? 'Hide' : 'Show' }}
            </button>
        </div>
        <FieldError v-if="error" :id="`${id}-error`">{{ error }}</FieldError>
    </Field>
</template>
