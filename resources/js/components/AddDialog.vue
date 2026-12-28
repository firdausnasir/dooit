<script setup lang="ts">
// One dialog for the whole flow, so going from files to questions never closes it.
import { usePage } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';
import Eyes from '@/components/Eyes.vue';
import FileResults from '@/components/FileResults.vue';
import Modal from '@/components/Modal.vue';
import Options from '@/components/Options.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import Scan from '@/components/Scan.vue';
import { Button } from '@/components/ui/button';
import { say, send } from '@/lib/act';
import { files, isAdded, needsAnswer, reading, summary, tidy } from '@/lib/files';
import { ANSWERS, plural } from '@/lib/text';
import type { Question } from '@/types';

const open = defineModel<boolean>('open', { required: true });
const page = usePage();

const done = computed(() => files.filter((f) => f.status !== 'queued' && f.status !== 'reading').length);
const left = computed(() => page.props.questions.length);

// The list is fixed once it starts, so an answered question can be opened again.
const list = ref<Question[] | null>(files.length ? null : page.props.questions);
const at = ref(0);
const given = ref<Record<number, string>>({});
const busy = ref(false);
const question = computed(() => list.value?.[at.value]);

function start() {
    list.value = page.props.questions;
    at.value = 0;
    given.value = {};
}

const ask = computed(() => {
    const q = question.value;
    if (!q) return null;
    if (q.kind === 'use') {
        return {
            title: `Still using ${q.label}?`,
            options: [
                { value: 'yes', title: 'Yes', small: 'Dooit keeps expecting its statements' },
                { value: 'no', title: 'No', small: 'What you spent on it stays' },
            ],
        };
    }
    if (q.kind === 'card') {
        return {
            title: 'You paid a card that is not here',
            options: [
                { value: 'add', title: 'I will add its statements', small: 'The month stays incomplete until then' },
                { value: 'count', title: 'Count it as spent', small: `Adds ${q.amount}` },
            ],
        };
    }
    return { title: 'What was this transfer?', options: ANSWERS };
});

const title = computed(() => {
    if (list.value) {
        if (!question.value) return 'Nothing to answer';
        return list.value.length > 1 ? `Question ${at.value + 1} of ${list.value.length}` : 'One question';
    }
    if (reading.value) return `Reading ${Math.min(done.value + 1, files.length)} of ${files.length}`;
    return files.every(needsAnswer) ? `${plural(files.length, 'file')} to open` : summary();
});

function next() {
    if (list.value && at.value + 1 < list.value.length) at.value++;
    else open.value = false;
}

async function answer(value: string) {
    const q = question.value;
    if (!q || busy.value) return;
    const before = given.value[at.value];
    const save = (data: string) => send({ method: 'put', url: '/settings/transfers', data: { id: q.id, answer: data } });
    let problem: string | null = null;
    busy.value = true;
    if (q.kind === 'use') ({ problem } = await send({ method: 'patch', url: `/cards/${q.card}`, data: value === 'yes' ? { keep: true, inUse: true } : { inUse: false } }));
    else if (value !== 'add') ({ problem } = await save(value));
    else if (before) ({ problem } = await save('')); // takes back the answer from before
    busy.value = false;
    if (problem) return say(problem);
    given.value = { ...given.value, [at.value]: value };
    next();
}

watch(open, (now) => {
    if (now) return;
    const changed = Object.keys(given.value).length > 0 || (!reading.value && files.some(isAdded));
    tidy();
    if (changed) say(page.props.newTotal);
});
</script>

<template>
    <Modal v-model:open="open" :title="title">
        <template v-if="list">
            <p v-if="!question || !ask" class="px-1">Everything is answered.</p>
            <div v-else :key="at" class="space-y-4">
                <h3 class="flex items-center gap-3 px-1 font-display text-xl leading-tight font-bold tracking-tight"><Eyes class="shrink-0 text-2xl" />{{ ask.title }}</h3>
                <Rows class="[&>ul]:bg-muted [&>ul]:shadow-none [&>ul]:ring-0">
                    <Row
                        :title="question.kind === 'card' ? 'Card payment' : question.label"
                        :small="[question.line, question.text].filter(Boolean).join('. ')"
                        :value="question.amount"
                    />
                </Rows>
                <Options :options="ask.options" :value="given[at]" :disabled="busy" @pick="answer" />
            </div>
        </template>
        <template v-else>
            <Scan v-if="reading" :done="done" :of="files.length" :name="files.find((f) => f.status === 'reading')?.name" />
            <FileResults @leave="open = false" />
        </template>
        <template v-if="!reading" #footer>
            <template v-if="question">
                <Button variant="secondary" size="lg" :disabled="!at" @click="at--">Back</Button>
                <Button variant="secondary" size="lg" @click="next">Skip</Button>
            </template>
            <Button v-else-if="list" size="lg" @click="open = false">Done</Button>
            <!-- While a file waits for an answer, its own button is the only main one. -->
            <Button v-else-if="files.some(needsAnswer)" variant="secondary" size="lg" @click="open = false">Later</Button>
            <template v-else-if="left">
                <Button variant="secondary" size="lg" @click="open = false">Later</Button>
                <Button size="lg" @click="start">Next: {{ plural(left, 'question') }}</Button>
            </template>
            <Button v-else size="lg" @click="open = false">Done</Button>
        </template>
    </Modal>
</template>
