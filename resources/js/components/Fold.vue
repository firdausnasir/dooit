<script setup lang="ts">
// A group that is folded until he asks for it. On its own it is a box with a button, and
// what it holds comes under it. row makes it the last line of a list, and what it holds
// are more rows of that list.
import { ChevronDown } from '@lucide/vue';
import { ref } from 'vue';

defineOptions({ inheritAttrs: false });
defineProps<{ title: string; count?: number; small?: string; row?: boolean }>();
const open = ref(false);
</script>

<template>
    <component :is="row ? 'li' : 'section'" v-bind="$attrs">
        <button
            type="button"
            :aria-expanded="open"
            class="flex min-h-14 w-full items-center gap-3 px-4 text-left text-[15px] outline-none hover:bg-accent focus-visible:ring-3 focus-visible:ring-ring/50"
            :class="row ? 'focus-visible:ring-inset' : 'panel'"
            @click="open = !open"
        >
            <span class="flex-1 py-2.5">
                <span class="font-semibold">{{ title }}</span>
                <span v-if="count !== undefined" class="ml-1.5 font-medium text-muted-foreground tabular-nums">{{ count }}</span>
                <span v-if="small" class="block text-[13px] leading-snug text-muted-foreground">{{ small }}</span>
            </span>
            <ChevronDown class="size-4 text-quiet transition-transform duration-200 ease-(--ease-out)" :class="{ 'rotate-180': open }" aria-hidden="true" />
        </button>
        <div v-if="open && !row" class="mt-3 animate-rise"><slot /></div>
    </component>
    <slot v-if="open && row" />
</template>
