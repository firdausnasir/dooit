<script setup lang="ts">
// The first screen, before any statement. The eyes are waiting, the stage asks the one
// question Dooit answers, and three tiles show what happens to a PDF.
import { FileUp, Plus, ReceiptText, ScanSearch } from '@lucide/vue';
import Eyes from '@/components/Eyes.vue';
import Logo from '@/components/Logo.vue';
import { chooseFiles } from '@/lib/files';

defineProps<{ name?: string }>();

const STEPS = [
    { icon: FileUp, group: 'Travel', title: 'Drop in the PDFs', text: 'Card and bank statements, straight from your bank. Locked ones too.' },
    { icon: ScanSearch, group: 'Food and groceries', title: 'Dooit reads every line', text: 'Then checks its sum against the total your bank printed.' },
    { icon: ReceiptText, group: 'Shopping', title: 'One number a month', text: 'What the month really cost, with refunds and your own transfers left out.' },
];
</script>

<template>
    <div class="space-y-4 lg:space-y-6">
        <section class="stage -mx-4 animate-rise rounded-b-[2.25rem] sm:mx-0 sm:rounded-[2.25rem]" data-mood="less">
            <div class="aurora" aria-hidden="true"><i /><i /><i /></div>
            <div class="px-5 pt-[max(1rem,env(safe-area-inset-top))] pb-9 sm:p-10 lg:p-14">
                <Logo class="lg:hidden" />
                <div class="mt-10 lg:mt-0"><Eyes class="text-[clamp(4.5rem,20vw,8rem)]" /></div>
                <p class="eyebrow mt-8 text-ink-muted"><template v-if="name">Hi {{ name }} · </template>Nothing added yet</p>
                <h2 class="mt-3 font-display text-[clamp(2.75rem,12vw,6rem)] leading-[0.95] font-extrabold tracking-[-0.04em]">
                    Where did the <span class="voice pr-1 font-normal text-neon">duit</span> go?
                </h2>
                <p class="mt-5 max-w-md text-lg leading-relaxed text-ink-muted">
                    Add your statements and Dooit tells you what each month cost. Nothing leaves this server, and no bank login is needed.
                </p>
                <button
                    type="button"
                    class="press mt-8 inline-flex h-14 items-center gap-2 rounded-full bg-neon px-7 text-base font-semibold text-neon-foreground outline-none focus-visible:ring-3 focus-visible:ring-neon/60"
                    @click="chooseFiles()"
                >
                    <Plus class="size-5" stroke-width="2.5" aria-hidden="true" />Add your first statement
                </button>
                <p class="mt-3 text-sm text-ink-muted max-lg:hidden">Or drop the PDFs anywhere on this page.</p>
            </div>
        </section>
        <ol class="grid gap-4 lg:grid-cols-3 lg:gap-6">
            <li
                v-for="(s, i) in STEPS"
                :key="s.title"
                class="cat flex animate-rise flex-col gap-8 rounded-[1.75rem] p-5 sm:p-6"
                :data-cat="s.group"
                :style="{ animationDelay: `${120 + i * 70}ms` }"
            >
                <span class="flex items-center justify-between">
                    <span class="grid size-11 place-items-center rounded-2xl bg-black/10"><component :is="s.icon" class="size-5" aria-hidden="true" /></span>
                    <span class="voice text-4xl leading-none opacity-60">{{ i + 1 }}</span>
                </span>
                <div>
                    <h3 class="font-display text-2xl leading-tight font-extrabold tracking-tight">{{ s.title }}</h3>
                    <p class="mt-1.5 text-[15px] opacity-80">{{ s.text }}</p>
                </div>
            </li>
        </ol>
    </div>
</template>
