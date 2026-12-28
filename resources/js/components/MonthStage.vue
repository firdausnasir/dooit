<script setup lang="ts">
// The one thing Dooit is for: what a month cost. The month stands on a stage, with its
// number as large as the screen allows, and the light in the room is the verdict: lime
// when the month cost less than the one before it, coral when it cost more.
//
// Every part has a place and a height of its own. Another month changes what the parts
// say and never where they are, so a button is still under the finger for the next press.
import { Link } from '@inertiajs/vue3';
import { ArrowDownRight, ArrowRight, ArrowUpRight, BadgeCheck, ChevronLeft, ChevronRight, Equal, FileText, Minus, TriangleAlert } from '@lucide/vue';
import { computed } from 'vue';
import Amount from '@/components/Amount.vue';
import Logo from '@/components/Logo.vue';
import MonthReel from '@/components/MonthReel.vue';
import { monthPath, STAY } from '@/lib/text';
import type { Month, MonthRow, Usual, Year } from '@/types';

const props = defineProps<{ month: Month; months: MonthRow[]; year: Year | null; usual: Usual | null; greeting?: string }>();
const to = (...parts: string[]) => monthPath(props.month.ref, ...parts);

const full = computed(() => props.month.status === 'full');
const missing = computed(() => props.month.status === 'missing');
const verdict = computed(() => {
    const c = props.month.compare;
    if (!c) return { mood: 'calm', icon: Minus, mark: 'Nothing before it', rest: 'to compare with', to: undefined };
    const same = c.diff === 'Same';
    const less = c.diff.endsWith('less');
    return {
        mood: same ? 'calm' : less ? 'less' : 'more',
        icon: same ? Equal : less ? ArrowDownRight : ArrowUpRight,
        mark: same ? 'The same' : c.diff,
        rest: `${same ? 'as' : 'than'} ${c.with}${c.whole ? '' : ', same days'}`,
        to: to('compare'),
    };
});
const steps = computed(() => [
    { ref: props.month.before, name: 'Month before', icon: ChevronLeft },
    { ref: props.month.after, name: 'Month after', icon: ChevronRight },
]);
// The number is set for the longest total of all months, so it is as large on one month
// as on the next.
const room = computed(() => Math.max(props.month.total.length, ...props.months.map((m) => m.total.length)));

const STEP = 'frost press grid size-11 place-items-center rounded-full outline-none focus-visible:ring-3 focus-visible:ring-neon/60';
const FACT = 'frost flex h-12 items-center gap-2.5 rounded-2xl pr-3.5 pl-2 text-[15px] outline-none focus-visible:ring-3 focus-visible:ring-neon/60';
</script>

<template>
    <article class="stage -mx-4 rounded-b-[2.25rem] sm:mx-0 sm:rounded-[2.25rem]" :data-mood="verdict.mood" :aria-label="month.name" :style="{ viewTransitionName: 'stage' }">
        <div class="aurora" aria-hidden="true"><i /><i /></div>
        <div class="grid gap-7 px-5 pt-[max(1rem,env(safe-area-inset-top))] pb-6 sm:p-8 lg:grid-cols-[minmax(0,1fr)_minmax(0,25rem)] lg:gap-12 lg:p-10 xl:p-12">
            <div class="@container min-w-0">
                <div class="flex h-11 items-center justify-between gap-3">
                    <Logo class="lg:hidden" />
                    <p class="eyebrow truncate text-ink-muted"><span v-if="greeting" class="max-lg:hidden">{{ greeting }} · </span>{{ month.span }}</p>
                </div>

                <div class="mt-4 flex h-14 items-center justify-between gap-3 lg:mt-6">
                    <h1 tabindex="-1" class="min-w-0 truncate py-1 font-display text-[clamp(1.2rem,5.6cqw,1.875rem)] font-semibold tracking-tight text-ink-muted outline-none">
                        <span class="voice mr-1 pr-0.5 text-[1.6em] leading-none text-ink-foreground">{{ month.short }}</span> {{ full ? 'cost you' : 'so far' }}
                    </h1>
                    <div class="flex shrink-0 gap-1.5">
                        <template v-for="step in steps" :key="step.name">
                            <Link v-if="step.ref" :href="monthPath(step.ref)" prefetch v-bind="STAY" :class="STEP" :aria-label="step.name">
                                <component :is="step.icon" class="size-5" aria-hidden="true" />
                            </Link>
                            <span v-else :class="STEP" class="opacity-35" aria-hidden="true"><component :is="step.icon" class="size-5" /></span>
                        </template>
                    </div>
                </div>
                <Amount hero class="mt-2" :value="month.total" :room="room" />

                <!-- Two facts, always two: how the month stands next to the one before it, and which statements it has. -->
                <ul class="mt-5 space-y-2">
                    <li>
                        <component
                            :is="verdict.to ? Link : 'div'"
                            v-bind="verdict.to ? { href: verdict.to, prefetch: true, viewTransition: true } : {}"
                            :class="[FACT, { 'press group': verdict.to }]"
                        >
                            <span class="grid size-8 shrink-0 place-items-center rounded-full bg-mood text-ink transition-colors duration-700">
                                <component :is="verdict.icon" class="size-4.5" stroke-width="2.5" aria-hidden="true" />
                            </span>
                            <span class="min-w-0 flex-1 truncate text-ink-muted">
                                <span class="font-semibold text-mood transition-colors duration-700">{{ verdict.mark }}</span> {{ verdict.rest }}
                            </span>
                            <ArrowRight
                                v-if="verdict.to"
                                class="size-4 shrink-0 text-ink-muted transition-transform duration-200 ease-(--ease-out) group-hover:translate-x-0.5"
                                aria-hidden="true"
                            />
                        </component>
                    </li>
                    <li>
                        <Link :href="to('statements')" prefetch view-transition :class="FACT" class="press group">
                            <span class="grid size-8 shrink-0 place-items-center rounded-full" :class="missing ? 'bg-more text-ink' : 'bg-white/10 text-ink-foreground'">
                                <component :is="full ? BadgeCheck : missing ? TriangleAlert : FileText" class="size-4.5" aria-hidden="true" />
                            </span>
                            <span class="min-w-0 flex-1 truncate text-ink-muted">
                                <span class="font-semibold text-ink-foreground">{{ month.title }}</span>
                                <template v-if="month.note"> · {{ month.note }}</template>
                            </span>
                            <ArrowRight class="size-4 shrink-0 text-ink-muted transition-transform duration-200 ease-(--ease-out) group-hover:translate-x-0.5" aria-hidden="true" />
                        </Link>
                    </li>
                </ul>

                <!-- The one button of the stage. It is white, because lime is for adding statements. -->
                <Link
                    :href="to('all')"
                    prefetch
                    view-transition
                    class="press mt-6 inline-flex h-12 w-full items-center justify-center gap-2 rounded-full bg-ink-foreground px-6 text-[15px] font-semibold text-ink outline-none focus-visible:ring-3 focus-visible:ring-neon/60 sm:w-auto lg:mt-8"
                >
                    All transactions<ArrowRight class="size-4" aria-hidden="true" />
                </Link>
            </div>
            <MonthReel :months="months" :current="month.ref" :year="year" :usual="usual" />
        </div>
    </article>
</template>
