<script setup lang="ts">
import { Check } from '@lucide/vue';
import type { Option } from '@/lib/text';

defineProps<{ options: Option[]; value?: string; disabled?: boolean }>();
defineEmits<{ pick: [value: string] }>();
</script>

<template>
    <ul class="overflow-hidden rounded-2xl border [&>li+li]:border-t">
        <li v-for="o in options" :key="o.value">
            <button
                type="button"
                :disabled="disabled"
                :aria-pressed="o.value === value"
                class="flex min-h-13 w-full items-center gap-3 px-4 py-3 text-left outline-none hover:bg-accent focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:ring-inset"
                @click="$emit('pick', o.value)"
            >
                <span class="flex-1">
                    <span class="block text-base">{{ o.title }}</span>
                    <span v-if="o.small" class="block text-[13px] text-muted-foreground">{{ o.small }}</span>
                </span>
                <Check v-if="o.value === value" class="size-5 text-primary" aria-hidden="true" />
            </button>
        </li>
    </ul>
</template>
