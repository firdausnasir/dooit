<script setup lang="ts">
// Home before the first statement. With a statement, Home is the newest month, which is
// pages/Months/Show.vue.
import { Head, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';
import Welcome from '@/components/Welcome.vue';

const page = usePage();
const name = computed(() => page.props.auth?.user?.name.split(' ')[0]);
</script>

<template>
    <Head title="Home" />
    <h1 tabindex="-1" class="sr-only outline-none">Home</h1>
    <Welcome :name="name" />
</template>
