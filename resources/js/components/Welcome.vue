<script setup lang="ts">
// The first screen, before any statement. It says what Dooit does in one question, and
// shows the three things that happen to a PDF.
import { FileUp, Plus, ReceiptText, ScanSearch } from '@lucide/vue';
import { chooseFiles } from '@/lib/files';

defineProps<{ name?: string }>();

const STEPS = [
    { icon: FileUp, title: 'Drop in the PDFs', text: 'Card and bank statements, straight from your bank. Locked ones too.' },
    { icon: ScanSearch, title: 'Dooit reads every line', text: 'Then checks its sum against the total your bank printed.' },
    { icon: ReceiptText, title: 'One number a month', text: 'What the month really cost, with refunds and your own transfers left out.' },
];
</script>

<template>
    <div class="grid items-stretch gap-4 lg:grid-cols-12 lg:gap-5">
        <section class="ink-sheet torn animate-rise rounded-t-[1.75rem] pb-2 lg:col-span-7">
            <div class="px-6 pt-8 pb-9 sm:px-10 sm:pt-12 sm:pb-12">
                <p class="eyebrow text-ink-muted"><template v-if="name">Hi {{ name }}. </template>Nothing added yet</p>
                <h2 class="mt-5 font-display text-[clamp(2.75rem,11vw,5rem)] leading-[0.95] font-extrabold tracking-[-0.035em]">
                    Where did the <span class="highlight headline animate-swipe">duit</span> go?
                </h2>
                <p class="mt-6 max-w-md text-lg leading-relaxed text-ink-muted">
                    Add your statements and Dooit tells you what each month cost. Nothing leaves this server, and no bank login is needed.
                </p>
                <button
                    type="button"
                    class="press mt-8 inline-flex h-13 items-center gap-2 rounded-full bg-neon px-6 text-base font-semibold text-neon-foreground outline-none focus-visible:ring-3 focus-visible:ring-neon/60"
                    @click="chooseFiles()"
                >
                    <Plus class="size-5" aria-hidden="true" />Add your first statement
                </button>
                <p class="mt-3 text-sm text-ink-muted">Or drop the PDFs anywhere on this page.</p>
            </div>
        </section>
        <ol class="grid gap-4 lg:col-span-5 lg:gap-5">
            <li
                v-for="(s, i) in STEPS"
                :key="s.title"
                class="flex animate-rise items-start gap-4 rounded-3xl bg-card p-5 ring-1 ring-border/70"
                :style="{ animationDelay: `${90 + i * 60}ms` }"
            >
                <span class="grid size-11 shrink-0 place-items-center rounded-2xl bg-muted"><component :is="s.icon" class="size-5" aria-hidden="true" /></span>
                <div>
                    <p class="eyebrow">Step {{ i + 1 }}</p>
                    <h3 class="mt-1 font-display text-xl leading-tight font-bold tracking-tight">{{ s.title }}</h3>
                    <p class="mt-1 text-[15px] text-muted-foreground">{{ s.text }}</p>
                </div>
            </li>
        </ol>
    </div>
</template>
