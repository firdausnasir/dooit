<script setup lang="ts">
// The one row of every list. to opens a page, a press listener does something, and look is
// lime: it needs you. group gives the icon the colour of a group of spending, and skin
// the colour of a card.
import { Link } from '@inertiajs/vue3';
import { ChevronRight } from '@lucide/vue';
import { computed, getCurrentInstance } from 'vue';
import type { Component } from 'vue';

const props = defineProps<{
    title: string;
    small?: string | null;
    value?: string;
    tag?: string | null;
    icon?: Component;
    group?: string;
    skin?: number;
    look?: boolean;
    to?: string;
    href?: string;
    chevron?: boolean;
}>();
defineEmits<{ press: [] }>();

const pressed = !!getCurrentInstance()?.vnode.props?.onPress;
const as = computed(() => (props.to ? Link : props.href ? 'a' : pressed ? 'button' : 'div'));
const extra = computed(() =>
    props.to ? { href: props.to, prefetch: true, viewTransition: true } : props.href ? { href: props.href, download: '' } : pressed ? { type: 'button' } : {},
);
</script>

<template>
    <li>
        <component
            :is="as"
            v-bind="extra"
            class="flex min-h-16 w-full items-center gap-3 px-4 py-2.5 text-left outline-none focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:ring-inset"
            :class="{ 'hover:bg-accent active:bg-accent': as !== 'div' }"
            @click="$emit('press')"
        >
            <span
                v-if="icon"
                class="grid size-10 shrink-0 place-items-center rounded-[0.85rem]"
                :class="
                    look
                        ? 'bg-neon text-neon-foreground ring-1 ring-neon-edge ring-inset'
                        : skin !== undefined
                          ? 'plastic'
                          : group !== undefined
                            ? 'cat-soft'
                            : 'bg-muted text-foreground'
                "
                :data-cat="group"
                :data-skin="skin"
            >
                <component :is="icon" class="size-4.5" aria-hidden="true" />
            </span>
            <span class="min-w-0 flex-1">
                <span class="block text-base leading-snug break-words">{{ title }}</span>
                <span v-if="small" class="block text-[13px] leading-snug text-muted-foreground">{{ small }}</span>
            </span>
            <span class="flex shrink-0 items-center gap-2">
                <span
                    v-if="tag"
                    class="rounded-full bg-neon px-2 py-0.5 font-mono text-[10px] font-semibold tracking-[0.08em] text-neon-foreground uppercase ring-1 ring-neon-edge ring-inset"
                    >{{ tag }}</span
                >
                <span v-if="value" class="amount">{{ value }}</span>
                <slot name="end" />
                <ChevronRight v-if="to || chevron" class="size-4 text-quiet" aria-hidden="true" />
            </span>
        </component>
        <slot name="below" />
    </li>
</template>
