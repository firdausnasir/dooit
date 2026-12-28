<script setup lang="ts">
// The door. One side is the stage, with the eyes on it: they watch whoever comes, and
// shut while the password is typed. The other side asks who is there.
import Eyes from '@/components/Eyes.vue';
import Logo from '@/components/Logo.vue';
import { Toaster } from '@/components/ui/sonner';

const PROMISES = ['Runs on your own server', 'No bank login', 'Checked against the printed total'];

// The login only travels over https, and a browser makes an exception for localhost.
// Anywhere else it would be thrown away without a word, so the page says it first.
const open = !window.isSecureContext;
</script>

<template>
    <div class="min-h-dvh lg:grid lg:grid-cols-[1.1fr_1fr] lg:p-4">
        <section
            class="stage flex flex-col justify-between gap-8 rounded-b-[2.25rem] px-6 pt-[max(1.5rem,env(safe-area-inset-top))] pb-9 sm:px-10 lg:sticky lg:top-4 lg:h-[calc(100dvh-2rem)] lg:rounded-[2.25rem] lg:px-14 lg:py-12"
            data-mood="less"
            aria-label="Dooit"
        >
            <div class="aurora" aria-hidden="true"><i /><i /><i /></div>
            <Logo plain class="text-[30px]" />
            <div class="animate-rise">
                <Eyes class="text-[clamp(4.5rem,18vw,9rem)]" />
                <p class="mt-6 font-display text-[clamp(2.5rem,10vw,5.25rem)] leading-[0.95] font-extrabold tracking-[-0.04em] lg:mt-10">
                    Where did the <span class="voice pr-1 font-normal text-neon">duit</span> go?
                </p>
                <p class="mt-4 max-w-md text-lg leading-relaxed text-ink-muted lg:mt-6 lg:text-xl">Your statements go in. What each month really cost comes out.</p>
            </div>
            <ul class="eyebrow hidden flex-wrap gap-x-6 gap-y-2 text-ink-muted lg:flex">
                <li v-for="p in PROMISES" :key="p" class="flex items-center gap-2"><span class="size-1.5 rounded-full bg-neon" aria-hidden="true" />{{ p }}</li>
            </ul>
        </section>
        <main class="grid place-items-center px-6 pt-10 pb-[max(2.5rem,env(safe-area-inset-bottom))] sm:px-10 lg:px-14">
            <div class="w-full max-w-sm animate-rise">
                <p v-if="open" role="alert" class="mb-6 rounded-2xl bg-more/15 px-4 py-3 text-[15px] leading-relaxed ring-1 ring-more/50">
                    This address is not https, so the browser will not keep your login. Open Dooit over https, or on the machine it runs on.
                </p>
                <slot />
            </div>
        </main>
        <Toaster position="bottom-center" :toast-options="{ classes: { toast: 'font-sans! text-base! rounded-2xl!' } }" />
    </div>
</template>
