<script setup lang="ts">
import { computed } from 'vue';

const props = defineProps<{
    updatedAt: string;
    stale: boolean;
}>();

const formatted = computed(() => {
    const d = new Date(props.updatedAt);
    if (Number.isNaN(d.getTime())) {
        return props.updatedAt;
    }
    return d.toLocaleString('en-JP', {
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
        hour12: false,
    });
});
</script>

<template>
    <div class="flex flex-wrap items-center gap-2 font-mono text-xs">
        <span class="text-ink/70">Updated {{ formatted }}</span>
        <span
            v-if="stale"
            class="rounded border border-vermillion/40 bg-vermillion/10 px-1.5 py-0.5 font-medium text-vermillion"
        >
            Stale (&gt; 3h)
        </span>
    </div>
</template>
