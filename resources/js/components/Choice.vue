<script setup lang="ts" generic="T extends string">
// Two answers side by side, and one of them is always chosen. They are radio buttons, so
// the arrow keys move between them.
import { useId } from 'vue';

defineProps<{ label: string; options: { value: T; title: string }[]; hint?: string }>();
const value = defineModel<T>({ required: true });
const id = useId();
</script>

<template>
    <fieldset class="min-w-0" :aria-describedby="hint ? `${id}-hint` : undefined">
        <legend class="mb-1.5 text-sm font-medium">{{ label }}</legend>
        <div class="flex rounded-[1.1rem] bg-muted p-1">
            <label
                v-for="option in options"
                :key="option.value"
                class="press relative grid min-h-11 flex-1 cursor-pointer place-items-center rounded-[0.9rem] px-2 text-center text-[15px] leading-tight font-semibold text-muted-foreground has-checked:bg-primary has-checked:text-primary-foreground has-focus-visible:ring-3 has-focus-visible:ring-ring/50"
            >
                <input v-model="value" type="radio" :name="id" :value="option.value" class="absolute inset-0 cursor-pointer appearance-none outline-none" />
                {{ option.title }}
            </label>
        </div>
        <p v-if="hint" :id="`${id}-hint`" class="mt-1.5 text-sm text-muted-foreground">{{ hint }}</p>
    </fieldset>
</template>
