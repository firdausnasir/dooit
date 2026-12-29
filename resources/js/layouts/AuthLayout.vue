<script setup lang="ts">
// The door. One side is the stage, with the eyes on it: they watch whoever comes, and
// shut while the password is typed. The other side asks who is there.
import Alert from '@/components/Alert.vue';
import Aurora from '@/components/Aurora.vue';
import Eyes from '@/components/Eyes.vue';
import Logo from '@/components/Logo.vue';
import Messages from '@/components/Messages.vue';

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
            <Aurora />
            <Logo plain class="text-[30px]" />
            <div class="animate-rise">
                <Eyes class="text-[4.5rem] lg:text-[9rem]" />
                <p class="mt-6 text-[2.75rem] leading-[1.02] font-extrabold lg:mt-10 lg:text-[clamp(3.5rem,5.8vw,5.25rem)]">What is left to <span class="text-neon">pay?</span></p>
            </div>
            <span class="hidden lg:block" />
        </section>
        <main class="grid place-items-center px-6 pt-10 pb-[max(2.5rem,env(safe-area-inset-bottom))] sm:px-10 lg:px-14">
            <div class="w-full max-w-sm animate-rise">
                <Alert
                    v-if="open"
                    class="mb-6"
                    strong="This address is not https."
                    text="The browser will not keep your login. Open Dooit over https, or on the computer that runs it."
                />
                <slot />
            </div>
        </main>
        <Messages :low="32" />
    </div>
</template>
