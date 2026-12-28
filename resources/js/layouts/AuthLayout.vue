<script setup lang="ts">
// The door. One side says what Dooit is for, the other asks who is there.
import Logo from '@/components/Logo.vue';
import { Toaster } from '@/components/ui/sonner';

const PROMISES = ['Runs on your own server', 'No bank login', 'Checked against the printed total'];

// The login only travels over https, and a browser makes an exception for localhost.
// Anywhere else it would be thrown away without a word, so the page says it first.
const open = !window.isSecureContext;
</script>

<template>
    <div class="min-h-dvh lg:grid lg:grid-cols-[1.1fr_1fr]">
        <section
            class="ink-sheet flex flex-col justify-between gap-10 px-6 pt-[max(1.5rem,env(safe-area-inset-top))] pb-10 max-lg:torn sm:px-10 lg:sticky lg:top-0 lg:h-dvh lg:px-14 lg:py-12"
            aria-label="Dooit"
        >
            <Logo plain class="text-[30px]" />
            <div class="animate-rise">
                <p class="font-display text-[clamp(2.75rem,12vw,6.5rem)] leading-[0.92] font-extrabold tracking-[-0.04em]">
                    Where did the <span class="highlight headline animate-swipe">duit</span> go?
                </p>
                <p class="mt-5 max-w-md text-lg leading-relaxed text-ink-muted lg:mt-7 lg:text-xl">Your statements go in. What each month really cost comes out.</p>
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
