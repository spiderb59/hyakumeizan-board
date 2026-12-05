<script setup lang="ts">
import { computed } from 'vue';

const props = defineProps<{
    status: string;
}>();

const label = computed(() => {
    switch (props.status) {
        case 'in_season':
            return 'In season';
        case 'shoulder':
            return 'Shoulder';
        case 'closed_winter':
            return 'Closed (winter)';
        case 'restricted':
            return 'Restricted';
        default:
            return props.status;
    }
});

const classes = computed(() => {
    switch (props.status) {
        case 'in_season':
            return 'border-moss/40 bg-moss/15 text-pine';
        case 'shoulder':
            return 'border-sand bg-sand/60 text-ink';
        case 'closed_winter':
            return 'border-sand bg-paper text-ink/70';
        case 'restricted':
            return 'border-vermillion/40 bg-vermillion/10 text-vermillion';
        default:
            return 'border-sand bg-paper text-ink/70';
    }
});
</script>

<template>
    <span class="inline-block rounded border px-2 py-0.5 text-xs font-medium whitespace-nowrap" :class="classes">
        {{ label }}
    </span>
</template>
