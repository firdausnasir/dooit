<script setup lang="ts">
import { CreditCard } from '@lucide/vue';
import { computed } from 'vue';
import Band from '@/components/Band.vue';
import PageHeader from '@/components/PageHeader.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import Split from '@/components/Split.vue';
import { show } from '@/lib/dialogs';
import { Ask } from '@/lib/icons';
import { monthPath, pathOf } from '@/lib/text';
import type { Month } from '@/types';

const props = defineProps<{ month: Month }>();
const gone = computed(() => props.month.statements.filter((s) => s.missing).length);
const full = computed(() => props.month.status === 'full');
</script>

<template>
    <PageHeader title="Statements" :small="month.name" :back="monthPath(month.ref)" />
    <Split>
        <template #aside>
            <Band :label="month.span" :mood="full ? 'less' : gone ? 'more' : undefined">
                <template v-if="full">{{ month.short }} is <span class="text-mood">all in</span>.</template>
                <template v-else-if="gone"><span class="text-mood">{{ gone }} missing</span> of {{ month.statements.length }}.</template>
                <template v-else>{{ month.short }} is <span class="text-mood">still open</span>.</template>
                <template #below>
                    <!-- One bar for each statement this month needs. Only a missing one has the colour, so the eye lands on it. An open month has no bars, because every statement of it is part way. -->
                    <div v-if="full || gone" class="flex gap-1.5" aria-hidden="true">
                        <i v-for="s in month.statements" :key="s.id" class="h-2.5 flex-1 rounded-full" :class="s.missing || full ? 'bg-mood' : 'bg-ink-foreground/35'" />
                    </div>
                    <p v-if="!full" :class="{ 'mt-4': gone }">{{ month.title }}. {{ month.note }}</p>
                </template>
            </Band>
        </template>
        <Rows>
            <Row
                v-for="s in month.statements"
                :key="s.id"
                :to="pathOf('cards', s.id)"
                :icon="CreditCard"
                :title="s.name"
                :tag="s.missing ? 'Missing' : null"
                :small="`${s.line}. ${s.text}`"
            />
            <Row v-if="month.payment" :icon="Ask" look chevron title="A card that is not here" :small="month.payment.text" @press="show({ kind: 'add' })" />
        </Rows>
    </Split>
</template>
