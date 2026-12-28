<script setup lang="ts">
// The one row of every list. to opens a page, a press listener does something, and look is
// yellow: it needs you.
import { Link } from '@inertiajs/vue3';
import { ChevronRight } from '@lucide/vue';
import { computed, getCurrentInstance } from 'vue';
import type { Component } from 'vue';
import { Badge } from '@/components/ui/badge';
import { Item, ItemActions, ItemContent, ItemDescription, ItemMedia, ItemTitle } from '@/components/ui/item';

const props = defineProps<{
    title: string;
    small?: string | null;
    value?: string;
    tag?: string | null;
    icon?: Component;
    look?: boolean;
    to?: string;
    href?: string;
    chevron?: boolean;
    share?: number;
}>();
defineEmits<{ press: [] }>();

const pressed = !!getCurrentInstance()?.vnode.props?.onPress;
const as = computed(() => (props.to ? Link : props.href ? 'a' : pressed ? 'button' : 'div'));
const extra = computed(() => (props.to ? { href: props.to, prefetch: true } : props.href ? { href: props.href, download: '' } : pressed ? { type: 'button' } : {}));
</script>

<template>
    <li>
        <Item
            as-child
            size="sm"
            class="min-h-13 w-full flex-nowrap gap-3 rounded-none border-0 text-left focus-visible:ring-inset"
            :class="{ 'hover:bg-accent active:bg-accent': as !== 'div' }"
        >
            <component :is="as" v-bind="extra" @click="$emit('press')">
                <ItemMedia
                    v-if="icon"
                    class="size-8 translate-y-0! self-center! rounded-lg"
                    :class="look ? 'bg-neon text-neon-foreground ring-1 ring-neon-edge ring-inset' : 'bg-muted text-primary'"
                >
                    <component :is="icon" class="size-4.5" aria-hidden="true" />
                </ItemMedia>
                <ItemContent class="min-w-0 gap-0.5">
                    <ItemTitle class="w-full text-base font-normal break-words">
                        <span class="min-w-0">{{ title }}</span>
                    </ItemTitle>
                    <ItemDescription v-if="small" class="line-clamp-none text-[13px] text-wrap">{{ small }}</ItemDescription>
                    <span v-if="share !== undefined" class="mt-1 block h-1.5 rounded-full bg-muted" aria-hidden="true">
                        <span class="block h-full rounded-full bg-primary" :style="{ width: `${share}%` }" />
                    </span>
                </ItemContent>
                <ItemActions class="shrink-0">
                    <Badge v-if="tag" class="bg-neon text-neon-foreground ring-1 ring-neon-edge ring-inset">{{ tag }}</Badge>
                    <span v-if="value" class="text-base font-semibold tabular-nums">{{ value }}</span>
                    <slot name="end" />
                    <ChevronRight v-if="to || chevron" class="size-4 text-quiet" aria-hidden="true" />
                </ItemActions>
            </component>
        </Item>
        <slot name="below" />
    </li>
</template>
