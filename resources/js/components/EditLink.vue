<script setup lang="ts">
import { Pencil } from '@lucide/vue';
import LinkButton from '@/components/LinkButton.vue';
import { useOff } from '@/lib/offline';

defineProps<{ to: string }>();
const off = useOff();
</script>

<template>
    <LinkButton :href="to" variant="secondary" size="pill" :off="off"><Pencil class="size-4" aria-hidden="true" />Edit</LinkButton>
</template>
