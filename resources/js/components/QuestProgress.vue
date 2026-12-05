<script setup lang="ts">
import { computed } from 'vue';

const props = defineProps<{
    completed: number;
    total?: number;
}>();

const target = computed(() => props.total ?? 100);
const pct = computed(() => Math.min(100, Math.round((props.completed / target.value) * 100)));
</script>

<template>
    <div class="flex items-center gap-3 rounded border border-sand bg-paper px-3.5 py-2">
        <span class="text-xs font-medium tracking-wide text-pine uppercase">Quest</span>
        <div class="h-2 w-28 overflow-hidden rounded-sm bg-sand">
            <div class="h-full bg-pine transition-all" :style="{ width: `${pct}%` }" />
        </div>
        <span class="font-mono text-xs font-medium text-ink tabular-nums"> {{ completed }} / {{ target }} </span>
    </div>
</template>
