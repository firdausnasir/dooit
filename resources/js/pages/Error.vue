<script setup lang="ts">
import { Head } from '@inertiajs/vue3';
import { computed } from 'vue';
import LinkButton from '@/components/LinkButton.vue';
import Nothing from '@/components/Nothing.vue';

const props = defineProps<{ error: { status: number; message?: string } }>();

const text = computed(() => {
    const { status, message } = props.error;
    if (status === 404) return { title: 'Not here', more: 'It may have been deleted.' };
    // From public/sw.js. The page opens by itself once Dooit answers again.
    if (status === 503) return { title: 'Not on this device', more: 'Dooit is not answering, and this page was not saved here.' };
    return { title: 'Something went wrong', more: status < 500 && message ? message : 'See the server log for the reason.' };
});
</script>

<template>
    <Head :title="text.title" />
    <div class="pt-6 lg:pt-0">
        <Nothing :title="text.title" :text="text.more" heading><LinkButton href="/" size="lg">Go to your bills</LinkButton></Nothing>
    </div>
</template>
