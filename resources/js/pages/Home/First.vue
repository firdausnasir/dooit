<script setup lang="ts">
// The first day: no bill and no pool. One thing to press, and a quiet one.
import { Head } from '@inertiajs/vue3';
import { Plus } from '@lucide/vue';
import Aurora from '@/components/Aurora.vue';
import Eyes from '@/components/Eyes.vue';
import LinkButton from '@/components/LinkButton.vue';
import Logo from '@/components/Logo.vue';
import OfflineBar from '@/components/OfflineBar.vue';
import { useOff } from '@/lib/offline';
import { wide } from '@/lib/wide';

const off = useOff();
</script>

<template>
    <Head title="Bills" />
    <section
        class="stage -mx-4 min-h-160 rounded-b-[2.25rem] px-5 pt-[max(1rem,env(safe-area-inset-top))] pb-8 sm:-mx-6 sm:px-6 lg:mx-0 lg:rounded-[2.25rem] lg:p-14"
        data-mood="less"
        :style="{ viewTransitionName: 'stage' }"
    >
        <Aurora />
        <div v-if="!wide" class="flex h-11 items-center"><Logo /></div>
        <Eyes class="mt-10 text-[5rem] lg:mt-6 lg:text-[8rem]" />
        <h1 tabindex="-1" class="mt-9 text-[3rem] leading-[1.02] font-extrabold outline-none lg:mt-12 lg:text-[5.5rem]">What do you have to <span class="text-neon">pay?</span></h1>
        <p class="mt-5 text-lg leading-relaxed text-ink-muted">A name and a date is enough to start.</p>
        <div class="mt-8 flex flex-col gap-3 lg:flex-row">
            <LinkButton href="/bills/create" variant="neon" size="xl" :off="off"><Plus class="size-5" stroke-width="2.5" aria-hidden="true" />Add a bill</LinkButton>
            <LinkButton href="/pools/create" variant="frost" size="xl" :off="off">Add a savings pool</LinkButton>
        </div>
    </section>
    <OfflineBar class="mt-6" />
</template>
