<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3';
import { computed } from 'vue';
import Empty from '@/components/Empty.vue';
import { Button } from '@/components/ui/button';

const props = defineProps<{ error: { status: number; message?: string } }>();

const text = computed(() => {
    const { status, message } = props.error;
    if (status === 404) return { title: 'Not here', more: 'There is no such page. It may have been deleted.' };
    // From public/sw.js. The page opens by itself once Dooit answers again.
    if (status === 503) return { title: 'Not on this device', more: 'Dooit is not answering, and this page was not kept for offline use.' };
    return { title: 'Something went wrong', more: status < 500 && message ? message : 'See the server log for the reason.' };
});
</script>

<template>
    <Head :title="text.title" />
    <div class="grid min-h-[70dvh] place-items-center">
        <Empty :title="text.title" :text="text.more" heading>
            <Button as-child size="lg" class="mt-2"><Link href="/" view-transition>Go to Home</Link></Button>
        </Empty>
    </div>
</template>
