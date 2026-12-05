<script setup lang="ts">
import { Head } from '@inertiajs/vue3';
import { computed, ref } from 'vue';

import BoardCards from '@/components/BoardCards.vue';
import BoardFilters from '@/components/BoardFilters.vue';
import BoardTable from '@/components/BoardTable.vue';
import QuestProgress from '@/components/QuestProgress.vue';
import UpdatedAt from '@/components/UpdatedAt.vue';
import { filterAndSortMountains, type BoardFiltersState, type MountainDTO } from '@/lib/boardFilter';

const props = defineProps<{
    title: string;
    updated_at: string;
    stale: boolean;
    quest_completed: number;
    mountains: MountainDTO[];
}>();

const filters = ref<BoardFiltersState>({
    search: '',
    region: '',
    status: '',
    badge: '',
    snowOnly: false,
    sortBy: 'id',
});

const regions = computed(() => {
    const set = new Set<string>();
    for (const m of props.mountains) {
        if (m.region) set.add(m.region);
    }
    return [...set];
});

const visibleMountains = computed(() => filterAndSortMountains(props.mountains, filters.value));
</script>

<template>
    <Head :title="title" />
    <div class="min-h-screen bg-paper text-ink">
        <main class="mx-auto max-w-6xl px-4 py-8 sm:px-6">
            <header
                class="mb-6 flex flex-col gap-4 border-b border-sand pb-6 sm:flex-row sm:items-end sm:justify-between"
            >
                <div class="flex items-start gap-3">
                    <svg
                        aria-hidden="true"
                        viewBox="0 0 36 24"
                        class="mt-1 h-7 w-10 shrink-0 text-pine"
                        fill="none"
                        stroke="currentColor"
                        stroke-width="1.6"
                        stroke-linecap="round"
                        stroke-linejoin="round"
                    >
                        <path d="M2 22 L13 6 L16 8 L20 8 L23 6 L34 22 Z" />
                        <path d="M12.5 10.5 L15.5 12 L18 10.5 L20.5 12 L23.5 10.5" class="text-vermillion" />
                    </svg>
                    <div>
                        <p class="font-mono text-xs font-medium tracking-widest text-vermillion uppercase">
                            Nihon Hyaku-meizan
                        </p>
                        <h1 class="mt-0.5 font-serif text-3xl font-semibold tracking-tight text-pine">
                            {{ title }}
                        </h1>
                        <p class="mt-1 text-sm text-ink/70">
                            Summit weather, transparent weekend signal, and curated season status across all 100 peaks.
                        </p>
                    </div>
                </div>

                <div class="flex flex-col items-start gap-2 sm:items-end">
                    <QuestProgress :completed="quest_completed" />
                    <UpdatedAt :updated-at="updated_at" :stale="stale" />
                </div>
            </header>

            <BoardFilters
                v-model="filters"
                :regions="regions"
                :showing="visibleMountains.length"
                :total="mountains.length"
            />

            <section aria-label="100 Famous Mountains conditions">
                <BoardTable :mountains="visibleMountains" />
                <BoardCards :mountains="visibleMountains" />
            </section>

            <footer
                class="mt-10 flex flex-wrap items-center justify-between gap-3 border-t border-sand pt-5 text-xs text-ink/60"
            >
                <p>
                    Weather data by
                    <a
                        href="https://open-meteo.com/"
                        target="_blank"
                        rel="noopener noreferrer"
                        class="underline decoration-sand underline-offset-2 hover:text-pine"
                    >
                        Open-Meteo.com
                    </a>
                    (<span class="font-mono">jma_seamless</span>, CC BY 4.0).
                </p>
                <p class="font-mono">Public API: /api/mountains</p>
            </footer>
        </main>
    </div>
</template>
