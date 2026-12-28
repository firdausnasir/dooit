<script setup lang="ts">
// What needs you comes first. Then one row for each card, however many files it had.
import { router } from '@inertiajs/vue3';
import { CircleCheck, CreditCard, TriangleAlert } from '@lucide/vue';
import { computed } from 'vue';
import FileQuestion from '@/components/FileQuestion.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import { files, needsAnswer } from '@/lib/files';
import { plural } from '@/lib/text';

const emit = defineEmits<{ leave: [] }>();

const questions = computed(() => files.filter(needsAnswer));
const failed = computed(() => files.filter((f) => f.status === 'failed'));
const same = computed(() => files.filter((f) => f.status === 'same').length);
const cards = computed(() => {
    const found = new Map<number, { id: number; name: string; line: string; new: boolean; files: number; text: string }>();
    for (const f of files) {
        for (const c of f.cards) {
            const row = found.get(c.id);
            found.set(c.id, { ...c, files: (row?.files ?? 0) + 1, text: row?.text ?? f.text, new: row?.new || c.new });
        }
    }
    return [...found.values()].sort((a, b) => Number(b.new) - Number(a.new));
});

function openCard(id: number) {
    emit('leave');
    router.visit(`/cards/${id}`);
}
</script>

<template>
    <Rows v-if="questions.length || failed.length" class="[&>ul]:bg-muted [&>ul]:shadow-none [&>ul]:ring-0">
        <FileQuestion v-for="f in questions" :key="f.id" :file="f" />
        <Row v-for="f in failed" :key="f.id" :icon="TriangleAlert" look :title="f.name" :small="f.text" />
    </Rows>
    <Rows v-if="cards.length || same" class="[&>ul]:bg-muted [&>ul]:shadow-none [&>ul]:ring-0">
        <template v-for="c in cards" :key="c.id">
            <Row
                v-if="c.new"
                :icon="CreditCard"
                :title="c.name"
                tag="New card"
                :small="`${c.line}. ${c.files > 1 ? plural(c.files, 'statement') : c.text}`"
                chevron
                @press="openCard(c.id)"
            />
            <Row v-else :icon="CreditCard" :title="c.name" :small="`${c.line}. ${c.files > 1 ? plural(c.files, 'statement') : c.text}`" />
        </template>
        <Row v-if="same" :icon="CircleCheck" :title="plural(same, 'file')" small="Already added before" />
    </Rows>
</template>
