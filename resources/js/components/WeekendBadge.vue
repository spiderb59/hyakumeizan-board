<script setup lang="ts">
import { computed, ref } from 'vue';
import type { ScoreDTO } from '@/lib/boardFilter';

const props = defineProps<{
    score?: ScoreDTO;
}>();

const open = ref(false);

const label = computed(() => {
    switch (props.score?.badge) {
        case 'good':
            return 'Good';
        case 'mixed':
            return 'Mixed';
        case 'poor':
            return 'Poor';
        case 'closed_winter':
            return 'Closed';
        case 'restricted':
            return 'Restricted';
        default:
            return 'Pending';
    }
});

const badgeClasses = computed(() => {
    switch (props.score?.badge) {
        case 'good':
            return 'border-pine/30 bg-pine/10 text-pine';
        case 'mixed':
            return 'border-ink/25 bg-sand/70 text-ink';
        case 'poor':
        case 'restricted':
            return 'border-vermillion/40 bg-vermillion/10 text-vermillion';
        case 'closed_winter':
            return 'border-sand bg-paper text-ink/70';
        default:
            return 'border-sand bg-paper text-ink/50';
    }
});
</script>

<template>
    <div class="relative inline-block" @mouseenter="open = true" @mouseleave="open = false">
        <button
            type="button"
            class="inline-flex items-center gap-1.5 rounded border px-2 py-0.5 font-mono text-xs font-medium transition-colors focus:outline-2 focus:outline-pine"
            :class="badgeClasses"
            :aria-expanded="open"
            @click="open = !open"
            @focus="open = true"
            @blur="open = false"
        >
            <span>{{ label }}</span>
            <span v-if="score" class="opacity-70">{{ score.score }}</span>
        </button>

        <div
            v-if="open && score"
            role="tooltip"
            class="absolute right-0 z-20 mt-1 w-64 rounded border border-sand bg-paper p-2.5 text-left text-xs text-ink shadow-sm"
        >
            <p class="font-medium text-pine">Weekend score: {{ score.score }}/100</p>
            <ul v-if="score.reasons.length" class="mt-1 list-disc space-y-0.5 pl-4 text-ink/80">
                <li v-for="(reason, idx) in score.reasons" :key="idx">{{ reason }}</li>
            </ul>
            <p v-else class="mt-1 text-moss">Clear daylight window; no penalties.</p>
        </div>
    </div>
</template>
