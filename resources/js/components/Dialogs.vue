<script setup lang="ts">
import AddDialog from '@/components/AddDialog.vue';
import EditCard from '@/components/EditCard.vue';
import Modal from '@/components/Modal.vue';
import Options from '@/components/Options.vue';
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import { buttonVariants } from '@/components/ui/button';
import { close, dialog, isOpen, turn } from '@/lib/dialogs';

function pick(value: string) {
    const now = dialog.value;
    close();
    if (now?.kind === 'choose' && value !== now.value) now.onPick(value);
}
</script>

<template>
    <AddDialog v-if="dialog?.kind === 'add'" :key="turn" v-model:open="isOpen" />
    <EditCard v-else-if="dialog?.kind === 'card'" :key="turn" v-model:open="isOpen" :card="dialog.card" />
    <Modal v-else-if="dialog?.kind === 'choose'" :key="turn" v-model:open="isOpen" :title="dialog.title" :text="dialog.text">
        <Options :options="dialog.options" :value="dialog.value" @pick="pick" />
    </Modal>
    <AlertDialog v-else-if="dialog?.kind === 'confirm'" :key="turn" v-model:open="isOpen">
        <AlertDialogContent class="rounded-[2rem] border-0 bg-card ring-1 ring-border/70">
            <AlertDialogHeader>
                <AlertDialogTitle class="font-display text-2xl font-extrabold tracking-tight">{{ dialog.title }}</AlertDialogTitle>
                <AlertDialogDescription class="text-base">{{ dialog.text }}</AlertDialogDescription>
            </AlertDialogHeader>
            <AlertDialogFooter>
                <AlertDialogCancel :class="buttonVariants({ variant: 'secondary', size: 'lg' })">Keep</AlertDialogCancel>
                <AlertDialogAction :class="buttonVariants({ variant: 'destructive', size: 'lg' })" @click="dialog.onYes()">{{ dialog.yes }}</AlertDialogAction>
            </AlertDialogFooter>
        </AlertDialogContent>
    </AlertDialog>
</template>
