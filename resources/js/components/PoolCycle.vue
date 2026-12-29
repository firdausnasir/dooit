<script setup lang="ts">
// One cycle of a pool: its balance and what was put in. Behind a tap, each amount with its
// day. An amount that he can still change opens a window.
import { ChevronDown } from '@lucide/vue';
import { ref } from 'vue';
import Money from '@/components/Money.vue';
import { Button } from '@/components/ui/button';
import { act } from '@/lib/act';
import { show } from '@/lib/dialogs';
import { useOff } from '@/lib/offline';
import type { PoolCycle, PoolRow } from '@/types';

const props = defineProps<{ cycle: PoolCycle; pool: PoolRow; open?: boolean }>();
const off = useOff();
const opened = ref(props.open);
</script>

<template>
    <li>
        <button
            type="button"
            :aria-expanded="opened"
            class="flex min-h-16 w-full items-center gap-3 px-4 py-2.5 text-left outline-none focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:ring-inset enabled:hover:bg-accent"
            :disabled="!cycle.entries.length"
            @click="opened = !opened"
        >
            <span class="min-w-0 flex-1">
                <span class="block text-base leading-snug">{{ cycle.span }}</span>
                <span class="block text-[13px] leading-snug text-muted-foreground">{{ cycle.text }}</span>
            </span>
            <Money :value="cycle.balance" />
            <ChevronDown
                class="size-4 shrink-0 text-quiet transition-transform duration-200 ease-(--ease-out)"
                :class="{ 'rotate-180': opened && cycle.entries.length, invisible: !cycle.entries.length }"
                aria-hidden="true"
            />
        </button>
        <ul v-if="opened && cycle.entries.length" class="px-4 pb-2">
            <li v-for="entry in cycle.entries" :key="`${entry.kind}-${entry.id}`" class="flex min-h-13 items-center gap-3 border-t border-border/70 py-1 text-[15px]">
                <p class="min-w-0 flex-1 tabular-nums">
                    <Button
                        v-if="entry.change"
                        variant="quiet"
                        size="text"
                        class="text-[15px]"
                        :disabled="off"
                        :aria-label="`Change ${entry.text}, ${entry.day}`"
                        @click="show({ kind: 'amount', pool, url: entry.change.url, amount: entry.change.amount, day: entry.day })"
                        >{{ entry.text }}</Button
                    >
                    <template v-else>{{ entry.text }}</template>
                    {{ ' ' }}<span class="text-muted-foreground">{{ entry.day }}</span>
                </p>
                <Button
                    v-if="entry.remove"
                    variant="secondary"
                    size="pill"
                    :disabled="off"
                    :aria-label="`${entry.kind === 'skip' ? 'Undo' : 'Remove'}: ${entry.text}, ${entry.day}`"
                    @click="act(entry.remove, `${pool.name} is as it was`)"
                    >{{ entry.kind === 'skip' ? 'Undo' : 'Remove' }}</Button
                >
            </li>
        </ul>
    </li>
</template>
