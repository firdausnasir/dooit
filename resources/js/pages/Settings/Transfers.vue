<script setup lang="ts">
import Empty from '@/components/Empty.vue';
import PageHeader from '@/components/PageHeader.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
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
    <Empty v-if="!answers.length" text="Nothing here." />
    <Rows v-else class="mx-auto max-w-2xl">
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
</template>
