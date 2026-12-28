<script setup lang="ts">
import Band from '@/components/Band.vue';
import PageHeader from '@/components/PageHeader.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import Split from '@/components/Split.vue';
import { act } from '@/lib/act';
import { choose } from '@/lib/dialogs';
import { ANSWERS } from '@/lib/text';
import type { Question } from '@/types';

defineProps<{ answers: Question[] }>();
const url = '/settings/transfers';
const optionsOf = (q: Question) => [...(q.kind === 'card' ? [{ value: 'count', title: 'Counted as spent' }] : ANSWERS), { value: '', title: 'Ask me again' }];
const pick = (q: Question) =>
    choose({
        title: 'What was this transfer?',
        text: `${q.label}, ${q.amount}`,
        value: q.answer,
        options: optionsOf(q),
        onPick: (answer) => act({ method: 'put', url, data: { id: q.id, answer } }, { method: 'put', url, data: { id: q.id, answer: q.answer } }),
    });
</script>

<template>
    <PageHeader title="Transfers" back="/settings" />
    <Split>
        <template #aside>
            <Band label="Your answers">
                Transfers <span class="text-mood">you</span> explained.
                <template #below>
                    <template v-if="answers.length">Press one to change what it was.</template>
                    <template v-else>None yet. When a statement has a transfer Dooit cannot place, it asks you once, and the answer is kept here.</template>
                </template>
            </Band>
        </template>
        <Rows v-if="answers.length">
            <Row
                v-for="q in answers"
                :key="q.id"
                chevron
                :title="q.label"
                :small="`${q.amount}, ${q.text}`"
                :value="optionsOf(q).find((o) => o.value === q.answer)?.title ?? q.answer"
                @press="pick(q)"
            />
        </Rows>
    </Split>
</template>
