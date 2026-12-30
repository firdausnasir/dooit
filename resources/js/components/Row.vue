<script setup lang="ts">
// The one row of every list. to opens a page, out another website, and a press listener
// does something. What the row can do besides, a tick or a button, goes in the action
// slot: it stands outside the link, always at the right end. lead takes the place of the
// icon. The arrow then moves to the
// name, because the right end belongs to the action.
import { Link } from '@inertiajs/vue3';
import { ChevronRight, ExternalLink } from '@lucide/vue';
import { computed, getCurrentInstance } from 'vue';
import type { Component } from 'vue';
import Name from '@/components/Name.vue';

const props = defineProps<{ title: string; small?: string; icon?: Component; to?: string; out?: string; strong?: boolean; off?: boolean }>();
defineEmits<{ press: [] }>();

const pressed = !!getCurrentInstance()?.vnode.props?.onPress;
const as = computed(() => (props.to ? Link : props.out ? 'a' : pressed ? 'button' : 'div'));
const extra = computed(() => {
    if (props.to) return { href: props.to, viewTransition: true };
    if (props.out) return { href: props.out, target: '_blank', rel: 'noopener noreferrer' };
    return pressed ? { type: 'button', disabled: props.off } : {};
});
</script>

<template>
    <li class="flex items-center">
        <component
            :is="as"
            v-bind="extra"
            class="flex min-w-0 flex-1 items-center gap-3 py-2.5 pl-4 text-left outline-none focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:ring-inset"
            :class="[$slots.action ? 'min-h-16 pr-2' : strong ? 'min-h-14 pr-4' : 'min-h-16 pr-4', { 'hover:bg-accent active:bg-accent': as !== 'div' && !off }]"
            @click="$emit('press')"
        >
            <span v-if="icon" class="grid size-10 shrink-0 place-items-center rounded-[0.85rem] bg-muted text-foreground">
                <component :is="icon" class="size-4.5" aria-hidden="true" />
            </span>
            <slot name="lead" />
            <span class="min-w-0 flex-1">
                <span class="block leading-snug wrap-anywhere" :class="strong ? 'text-[15px] font-semibold' : $slots.action ? 'text-[15px] font-medium lg:text-base' : 'text-base'">
                    <Name v-if="$slots.action && to" :name="title" />
                    <template v-else>{{ title }}</template>
                </span>
                <span v-if="small || $slots.small" class="mt-0.5 block text-[13px] leading-snug text-muted-foreground"><slot name="small">{{ small }}</slot></span>
            </span>
            <span class="flex shrink-0 items-center gap-2">
                <slot name="end" />
                <ExternalLink v-if="out" class="size-4 text-quiet" aria-hidden="true" />
                <ChevronRight v-else-if="(to || pressed) && !$slots.action && !$slots.end" class="size-4 text-quiet" aria-hidden="true" />
            </span>
        </component>
        <span v-if="$slots.action" class="shrink-0 pr-2"><slot name="action" /></span>
    </li>
</template>
