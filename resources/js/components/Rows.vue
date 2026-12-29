<script setup lang="ts">
// A list in its box, with a heading. note is a few words at the right end of the heading,
// and head replaces the whole heading. move names the part for lib/settle.ts.
import ListHead from '@/components/ListHead.vue';

defineProps<{ title?: string; count?: number; note?: string; small?: string; move?: string }>();
</script>

<template>
    <section :data-move="move">
        <slot name="head">
            <ListHead v-if="title" :title="title" :count="count" :note="note"><template v-if="small" #default>{{ small }}</template></ListHead>
        </slot>
        <ul class="panel overflow-hidden [&>li+li]:border-t [&>li+li]:border-border/70">
            <slot />
        </ul>
    </section>
</template>
