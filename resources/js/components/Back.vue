<script setup lang="ts">
// Back to the list, and to where it was scrolled to when the list is the page before this.
import { router } from '@inertiajs/vue3';
import { ArrowLeft } from '@lucide/vue';
import { cameFrom } from '@/lib/trail';

const props = defineProps<{ to: string; label?: string }>();

function go() {
    if (cameFrom(props.to)) history.back();
    else router.visit(props.to, { viewTransition: true });
}
</script>

<template>
    <a
        :href="to"
        class="press -ml-1 grid size-11 shrink-0 place-items-center rounded-full bg-card ring-1 ring-border/70 outline-none hover:bg-accent focus-visible:ring-3 focus-visible:ring-ring/50"
        :aria-label="label ?? 'Back'"
        @click.exact.prevent="go"
    >
        <ArrowLeft class="size-5" aria-hidden="true" />
    </a>
</template>
