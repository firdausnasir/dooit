<script setup lang="ts">
// One message, with the one thing that can be done about it and a cross. It has no tick in
// it: a tick means paid, and "is skipped" is not. lib/act.ts shows it.
import { TriangleAlert, X } from '@lucide/vue';
import { Button } from '@/components/ui/button';
import type { Toast } from '@/types';

defineProps<{ message: Omit<Toast, 'undo'>; bad?: boolean; action?: string }>();
defineEmits<{ press: []; gone: [] }>();
</script>

<template>
    <div class="flex min-h-14 w-full items-center gap-2 rounded-2xl border bg-popover py-2 pr-1.5 pl-4 font-sans text-[15px] text-popover-foreground shadow-lg">
        <TriangleAlert v-if="bad" class="mr-1 size-5 shrink-0" aria-hidden="true" />
        <span class="min-w-0 flex-1 leading-snug wrap-anywhere">
            <b>{{ message.strong }}</b> {{ message.text }}
            <span v-if="message.small" class="block text-[13px] text-muted-foreground">{{ message.small }}</span>
        </span>
        <Button v-if="action" size="pill" @click="$emit('press')">{{ action }}</Button>
        <Button variant="ghost" size="icon-lg" class="rounded-full text-muted-foreground" aria-label="Close this message" @click="$emit('gone')">
            <X class="size-4.5" aria-hidden="true" />
        </Button>
    </div>
</template>
