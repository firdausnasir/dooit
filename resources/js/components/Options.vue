<script setup lang="ts">
import { Check } from '@lucide/vue';
import type { Option } from '@/lib/text';

defineProps<{ options: Option[]; value?: string; disabled?: boolean }>();
defineEmits<{ pick: [value: string] }>();
</script>

<template>
    <ul class="space-y-2">
        <li v-for="o in options" :key="o.value">
            <button
                type="button"
                :disabled="disabled"
                :aria-pressed="o.value === value"
                class="press flex min-h-14 w-full items-center gap-3 rounded-2xl bg-muted px-4 py-3 text-left outline-none hover:bg-secondary focus-visible:ring-3 focus-visible:ring-ring/50 aria-pressed:bg-neon aria-pressed:text-neon-foreground aria-pressed:ring-1 aria-pressed:ring-neon-edge aria-pressed:ring-inset"
                @click="$emit('pick', o.value)"
            >
                <span class="flex-1">
                    <span class="block text-base font-medium">{{ o.title }}</span>
                    <span v-if="o.small" class="block text-[13px] opacity-65">{{ o.small }}</span>
                </span>
                <Check v-if="o.value === value" class="size-5" stroke-width="2.5" aria-hidden="true" />
            </button>
        </li>
    </ul>
</template>
