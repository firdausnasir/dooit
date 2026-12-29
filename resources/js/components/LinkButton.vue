<script setup lang="ts">
// A link that looks like a button. off: it stands there, and cannot be pressed.
import { Link } from '@inertiajs/vue3';
import { Button } from '@/components/ui/button';
import type { ButtonVariants } from '@/components/ui/button';

defineProps<{ href: string; variant?: ButtonVariants['variant']; size?: ButtonVariants['size']; off?: boolean }>();
</script>

<template>
    <Button v-if="off" :variant="variant" :size="size" disabled><slot /></Button>
    <Button v-else as-child :variant="variant" :size="size">
        <Link :href="href" view-transition><slot /></Link>
    </Button>
</template>
