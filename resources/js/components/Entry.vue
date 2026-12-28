<script setup lang="ts">
// A line of a ledger: a name, dots, an amount. With share, a bar takes the place of the
// dots and shows how large the amount is next to the others.
import { Link } from '@inertiajs/vue3';
import { computed, getCurrentInstance } from 'vue';
import type { Component } from 'vue';
import { Badge } from '@/components/ui/badge';

const props = defineProps<{
    title: string;
    small?: string | null;
    value?: string;
    tag?: string | null;
    icon?: Component;
    to?: string;
    share?: number;
    marked?: boolean;
    /** Names share one width, so the bars of a list start in line. */
    even?: boolean;
}>();
defineEmits<{ press: [] }>();

const pressed = !!getCurrentInstance()?.vnode.props?.onPress;
const as = computed(() => (props.to ? Link : pressed ? 'button' : 'div'));
const extra = computed(() => (props.to ? { href: props.to, prefetch: true } : pressed ? { type: 'button' } : {}));
</script>

<template>
    <li class="break-inside-avoid">
        <component
            :is="as"
            v-bind="extra"
            class="-mx-2 flex min-h-11 w-[calc(100%+1rem)] items-center gap-2.5 rounded-xl px-2 py-1.5 text-left outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
            :class="{ 'press hover:bg-accent active:bg-accent': as !== 'div' }"
            @click="$emit('press')"
        >
            <span
                v-if="icon"
                class="grid size-8 shrink-0 place-items-center rounded-lg"
                :class="marked ? 'bg-neon text-neon-foreground ring-1 ring-neon-edge ring-inset' : 'bg-muted text-foreground'"
            >
                <component :is="icon" class="size-4" aria-hidden="true" />
            </span>
            <span class="min-w-0" :class="even ? 'w-28 shrink-0' : 'shrink'">
                <span class="block text-[15px] leading-snug text-balance" :class="{ 'font-semibold': marked }">{{ title }}</span>
                <span v-if="small" class="block truncate text-xs text-muted-foreground">{{ small }}</span>
            </span>
            <span v-if="share !== undefined" class="h-1.5 min-w-6 flex-1 self-center overflow-hidden rounded-full bg-muted" aria-hidden="true">
                <span
                    class="block h-full origin-left animate-fill rounded-full"
                    :class="marked ? 'bg-neon ring-1 ring-neon-edge ring-inset' : 'bg-primary'"
                    :style="{ width: `${Math.max(share, 2)}%` }"
                />
            </span>
            <span v-else-if="value" class="leader" aria-hidden="true" />
            <Badge v-if="tag" class="border-0 bg-neon text-neon-foreground ring-1 ring-neon-edge ring-inset">{{ tag }}</Badge>
            <span v-if="value" class="amount shrink-0">{{ value }}</span>
        </component>
    </li>
</template>
