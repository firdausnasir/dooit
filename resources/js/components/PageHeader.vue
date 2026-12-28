<script setup lang="ts">
import { Head, router } from '@inertiajs/vue3';
import { ArrowLeft } from '@lucide/vue';
import { cameFrom } from '@/lib/trail';

const props = defineProps<{ title: string; small?: string; back?: string; wide?: boolean }>();

// Back returns to where the list was scrolled to, when the list is the page before this one.
function goBack() {
    if (props.back && cameFrom(props.back)) history.back();
    else router.visit(props.back ?? '/', { viewTransition: true });
}
</script>

<template>
    <Head :title="title" />
    <header
        class="sticky top-0 z-20 -mx-4 mb-3 bg-background/80 px-4 pt-[env(safe-area-inset-top)] backdrop-blur-xl sm:-mx-6 sm:px-6 lg:static lg:mb-6 lg:bg-transparent lg:backdrop-blur-none"
    >
        <div class="mx-auto flex min-h-16 items-center gap-3" :class="{ 'max-w-2xl': !wide }">
            <a
                v-if="back"
                :href="back"
                class="press -ml-1 grid size-11 shrink-0 place-items-center rounded-full bg-card ring-1 ring-border/70 outline-none hover:bg-accent focus-visible:ring-3 focus-visible:ring-ring/50"
                aria-label="Back"
                @click.exact.prevent="goBack"
            >
                <ArrowLeft class="size-5" aria-hidden="true" />
            </a>
            <div class="min-w-0 flex-1 py-2">
                <p v-if="small" class="eyebrow truncate">{{ small }}</p>
                <h1 tabindex="-1" class="truncate font-display text-[1.7rem] leading-tight font-extrabold tracking-tight outline-none lg:text-4xl">
                    <slot name="title">{{ title }}</slot>
                </h1>
            </div>
            <slot name="action" />
        </div>
    </header>
</template>
