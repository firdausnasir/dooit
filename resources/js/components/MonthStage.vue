<script setup lang="ts">
// The one thing Dooit is for: what a month cost. The month stands on a stage, alone,
// with its number as large as the screen allows. The light in the room is the verdict:
// lime when the month cost less than the one before it, coral when it cost more.
import { Link } from '@inertiajs/vue3';
import { ArrowDownRight, ArrowRight, ArrowUpRight, BadgeCheck, ChevronLeft, ChevronRight, Equal, FileText, TriangleAlert } from '@lucide/vue';
import { computed } from 'vue';
import Amount from '@/components/Amount.vue';
import Logo from '@/components/Logo.vue';
import MonthReel from '@/components/MonthReel.vue';
import { monthPath } from '@/lib/text';
import type { Month, MonthRow } from '@/types';

const props = defineProps<{ month: Month; months: MonthRow[]; home?: boolean; name?: string }>();
const to = (...parts: string[]) => monthPath(props.month.ref, ...parts);

const full = computed(() => props.month.status === 'full');
const compared = computed(() => {
    const c = props.month.compare;
    if (!c) return null;
    const same = c.diff === 'Same';
    const less = c.diff.endsWith('less');
    return {
        mood: same ? 'calm' : less ? 'less' : 'more',
        icon: same ? Equal : less ? ArrowDownRight : ArrowUpRight,
        mark: same ? 'The same' : c.diff,
        rest: `${same ? 'as' : 'than'} ${c.with}${c.whole ? '' : ', same days'}`,
    };
});
const steps = computed(() => [
    { ref: props.month.before, name: 'Month before', icon: ChevronLeft },
    { ref: props.month.after, name: 'Month after', icon: ChevronRight },
]);
const STEP = 'frost press grid size-10 place-items-center rounded-full outline-none focus-visible:ring-3 focus-visible:ring-neon/60';
</script>

<template>
    <article
        class="stage -mx-4 rounded-b-[2.25rem] sm:mx-0 sm:rounded-[2.25rem]"
        :data-mood="compared?.mood ?? 'calm'"
        :aria-label="month.name"
        :style="{ viewTransitionName: 'stage' }"
    >
        <div class="aurora" aria-hidden="true"><i /><i /><i /></div>
        <div class="grid gap-7 px-5 pt-[max(1rem,env(safe-area-inset-top))] pb-6 sm:p-8 lg:grid-cols-[minmax(0,1fr)_minmax(0,25rem)] lg:gap-12 lg:p-10 xl:p-12">
            <div class="@container min-w-0">
                <div class="flex min-h-11 items-center justify-between gap-3">
                    <Logo class="lg:hidden" />
                    <p class="eyebrow text-ink-muted max-lg:hidden">{{ month.span }}</p>
                    <p
                        v-if="full"
                        class="frost eyebrow flex h-8 items-center gap-1.5 rounded-full pr-3 pl-2 text-ink-foreground"
                        title="Statements cover every day, for every card in use"
                    >
                        <BadgeCheck class="size-4 text-neon" aria-hidden="true" />Complete
                    </p>
                    <p
                        v-else
                        class="eyebrow flex h-8 items-center rounded-full px-3 font-bold"
                        :class="month.status === 'missing' ? 'bg-more text-ink' : 'frost text-ink-foreground'"
                    >
                        {{ month.label }}
                    </p>
                </div>

                <p class="eyebrow mt-7 text-ink-muted lg:hidden"><template v-if="home && name">Hi {{ name }} · </template>{{ month.span }}</p>
                <div class="mt-1 flex items-end justify-between gap-3 lg:mt-10 lg:justify-start lg:gap-6">
                    <component :is="home ? 'h2' : 'h1'" tabindex="-1" class="min-w-0 font-display text-2xl font-semibold tracking-tight text-ink-muted outline-none sm:text-3xl">
                        <span class="voice mr-1 text-[1.6em] leading-none text-ink-foreground">{{ month.short }}</span> {{ full ? 'cost you' : 'so far' }}
                    </component>
                    <div class="flex shrink-0 gap-1.5 pb-0.5">
                        <template v-for="step in steps" :key="step.name">
                            <Link
                                v-if="step.ref"
                                :href="monthPath(step.ref)"
                                prefetch
                                :replace="!home"
                                :preserve-state="!home"
                                :preserve-scroll="!home"
                                :view-transition="home"
                                :class="STEP"
                                :aria-label="step.name"
                            >
                                <component :is="step.icon" class="size-5" aria-hidden="true" />
                            </Link>
                            <span v-else :class="STEP" class="opacity-35" aria-hidden="true"><component :is="step.icon" class="size-5" /></span>
                        </template>
                    </div>
                </div>
                <Amount hero class="mt-3" :value="month.total" />

                <Link
                    v-if="compared"
                    :href="to('compare')"
                    prefetch
                    view-transition
                    class="frost press group mt-5 inline-flex min-h-11 max-w-full items-center gap-2.5 rounded-[1.6rem] py-1.5 pr-4 pl-1.5 text-[15px] outline-none focus-visible:ring-3 focus-visible:ring-neon/60"
                >
                    <span class="grid size-8 shrink-0 place-items-center rounded-full bg-mood text-ink transition-colors duration-700"
                        ><component :is="compared.icon" class="size-4.5" stroke-width="2.5" aria-hidden="true"
                    /></span>
                    <span class="min-w-0 text-ink-muted"><span class="font-semibold text-mood transition-colors duration-700">{{ compared.mark }}</span> {{ compared.rest }}</span>
                    <ArrowRight class="size-4 shrink-0 text-ink-muted transition-transform duration-200 ease-(--ease-out) group-hover:translate-x-0.5" aria-hidden="true" />
                </Link>

                <Link
                    v-if="!full"
                    :href="to('statements')"
                    prefetch
                    view-transition
                    class="frost press mt-3 flex items-center gap-3 rounded-2xl px-3.5 py-3 outline-none focus-visible:ring-3 focus-visible:ring-neon/60"
                >
                    <span class="grid size-9 shrink-0 place-items-center rounded-xl" :class="month.status === 'missing' ? 'bg-more text-ink' : 'bg-white/10 text-ink-foreground'">
                        <component :is="month.status === 'missing' ? TriangleAlert : FileText" class="size-4.5" aria-hidden="true" />
                    </span>
                    <span class="min-w-0 flex-1">
                        <span class="block text-[15px] font-medium">{{ month.title }}</span>
                        <span v-if="month.note" class="block text-[13px] text-ink-muted">{{ month.note }}</span>
                    </span>
                    <ArrowRight class="size-4 text-ink-muted" aria-hidden="true" />
                </Link>

                <nav class="mt-7 flex flex-wrap gap-2 lg:mt-10" :aria-label="`More about ${month.name}`">
                    <Link
                        :href="to('all')"
                        prefetch
                        view-transition
                        class="press inline-flex h-12 items-center gap-2 rounded-full bg-neon px-6 text-[15px] font-semibold text-neon-foreground outline-none focus-visible:ring-3 focus-visible:ring-neon/60"
                    >
                        All transactions<ArrowRight class="size-4" aria-hidden="true" />
                    </Link>
                    <Link
                        v-if="month.compare"
                        :href="to('compare')"
                        prefetch
                        view-transition
                        class="frost press inline-flex h-12 items-center rounded-full px-6 text-[15px] font-semibold outline-none focus-visible:ring-3 focus-visible:ring-neon/60"
                    >
                        Compare
                    </Link>
                </nav>
            </div>
            <MonthReel v-if="months.length > 1" :months="months" :current="month.ref" :stay="!home" />
        </div>
    </article>
</template>
