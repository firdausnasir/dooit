<script setup lang="ts">
// The name of something that opens. The arrow stays with the last word, unless that word
// is so long that it has to break itself.
import { ChevronRight } from '@lucide/vue';
import { computed } from 'vue';

const props = defineProps<{ name: string }>();
const at = computed(() => props.name.lastIndexOf(' ') + 1);
const last = computed(() => props.name.slice(at.value));
</script>

<template>
    <span class="wrap-anywhere"
        >{{ name.slice(0, at)
        }}<span :class="{ 'whitespace-nowrap': last.length < 18 }">{{ last }}<ChevronRight class="ml-0.5 inline size-4 align-[-0.15em] text-quiet" aria-hidden="true" /></span
    ></span>
</template>
