<script setup lang="ts">
// A line of a ledger: a name, dots, an amount.
import { Link } from '@inertiajs/vue3';
import { computed, getCurrentInstance } from 'vue';
import type { Component } from 'vue';

const props = defineProps<{
    title: string;
    small?: string | null;
    value?: string;
    icon?: Component;
    /** One word in coral, for a line that needs a look. */
    flag?: string;
    to?: string;
}>();
defineEmits<{ press: [] }>();

const pressed = !!getCurrentInstance()?.vnode.props?.onPress;
const as = computed(() => (props.to ? Link : pressed ? 'button' : 'div'));
const extra = computed(() => (props.to ? { href: props.to, prefetch: true, viewTransition: true } : pressed ? { type: 'button' } : {}));
</script>

<template>
    <li>
        <component
            :is="as"
            v-bind="extra"
            class="-mx-2 flex min-h-11 w-[calc(100%+1rem)] items-center gap-2.5 rounded-xl px-2 py-1.5 text-left outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
            :class="{ 'press hover:bg-accent active:bg-accent': as !== 'div' }"
            @click="$emit('press')"
        >
            <span v-if="icon" class="grid size-8 shrink-0 place-items-center rounded-[0.65rem] bg-muted">
                <component :is="icon" class="size-4" aria-hidden="true" />
            </span>
            <span class="min-w-0 shrink">
                <span class="block text-[15px] leading-snug text-balance">{{ title }}</span>
                <span v-if="small" class="block truncate text-xs text-muted-foreground">{{ small }}</span>
            </span>
            <span v-if="value" class="leader" aria-hidden="true" />
            <span v-if="flag" class="flag shrink-0">{{ flag }}</span>
            <span v-if="value" class="amount shrink-0">{{ value }}</span>
        </component>
    </li>
</template>
