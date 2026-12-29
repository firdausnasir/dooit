<script setup lang="ts">
// Every window of the app. lib/dialogs.ts says which one is open.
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
import AddPasskey from '@/components/windows/AddPasskey.vue';
import ChangeAmount from '@/components/windows/ChangeAmount.vue';
import ChangePassword from '@/components/windows/ChangePassword.vue';
import CorrectBalance from '@/components/windows/CorrectBalance.vue';
import CorrectPayment from '@/components/windows/CorrectPayment.vue';
import CycleDay from '@/components/windows/CycleDay.vue';
import MarkMany from '@/components/windows/MarkMany.vue';
import MarkOne from '@/components/windows/MarkOne.vue';
import PutMoney from '@/components/windows/PutMoney.vue';
import { dialog, isOpen, turn } from '@/lib/dialogs';
import type { CatchUp } from '@/types';

const isOne = (groups: CatchUp['groups']) => groups.length === 1 && groups[0].dates.length === 1;
</script>

<template>
    <template v-if="dialog?.kind === 'mark'">
        <MarkOne v-if="isOne(dialog.groups)" :key="turn" v-model:open="isOpen" :title="dialog.title" :group="dialog.groups[0]" />
        <MarkMany v-else :key="turn" v-model:open="isOpen" :title="dialog.title" :groups="dialog.groups" />
    </template>
    <CorrectPayment v-else-if="dialog?.kind === 'payment'" :key="turn" v-model:open="isOpen" :name="dialog.name" :payment="dialog.payment" />
    <PutMoney v-else-if="dialog?.kind === 'put'" :key="turn" v-model:open="isOpen" :pool="dialog.pool" />
    <CorrectBalance v-else-if="dialog?.kind === 'balance'" :key="turn" v-model:open="isOpen" :pool="dialog.pool" />
    <ChangeAmount v-else-if="dialog?.kind === 'amount'" :key="turn" v-model:open="isOpen" :pool="dialog.pool" :url="dialog.url" :amount="dialog.amount" :day="dialog.day" />
    <CycleDay v-else-if="dialog?.kind === 'cycle'" :key="turn" v-model:open="isOpen" />
    <ChangePassword v-else-if="dialog?.kind === 'password'" :key="turn" v-model:open="isOpen" />
    <AddPasskey v-else-if="dialog?.kind === 'passkey'" :key="turn" v-model:open="isOpen" />
    <AlertDialog v-else-if="dialog?.kind === 'delete'" :key="turn" v-model:open="isOpen">
        <AlertDialogContent class="rounded-[2rem] border-0 bg-card ring-1 ring-border/70">
            <AlertDialogHeader>
                <AlertDialogTitle class="text-2xl font-extrabold">Delete for good?</AlertDialogTitle>
                <AlertDialogDescription class="text-base wrap-anywhere">{{ dialog.what }} will be gone.</AlertDialogDescription>
            </AlertDialogHeader>
            <AlertDialogFooter>
                <AlertDialogCancel :class="buttonVariants({ variant: 'secondary', size: 'lg' })">Keep</AlertDialogCancel>
                <AlertDialogAction :class="buttonVariants({ variant: 'destructive', size: 'lg' })" @click="dialog.onYes()">Delete</AlertDialogAction>
            </AlertDialogFooter>
        </AlertDialogContent>
    </AlertDialog>
</template>
