<script setup lang="ts">
import type { BoardFiltersState } from '@/lib/boardFilter';

const filters = defineModel<BoardFiltersState>({ required: true });

defineProps<{
    regions: string[];
    showing: number;
    total: number;
}>();
</script>

<template>
    <section
        aria-label="Board filters"
        class="mb-5 flex flex-wrap items-end gap-3 rounded border border-sand bg-paper p-3.5"
    >
        <div class="min-w-48 flex-1">
            <label for="board-search" class="block text-xs font-medium text-ink/70">Search peak</label>
            <input
                id="board-search"
                v-model="filters.search"
                type="search"
                placeholder="Fuji, 富士山, odaigahara..."
                class="mt-1 w-full rounded border border-sand bg-white px-2.5 py-1.5 text-sm text-ink placeholder:text-ink/40 focus:border-pine focus:outline-none"
            />
        </div>

        <div>
            <label for="board-region" class="block text-xs font-medium text-ink/70">Region</label>
            <select
                id="board-region"
                v-model="filters.region"
                class="mt-1 rounded border border-sand bg-white px-2.5 py-1.5 text-sm text-ink focus:border-pine focus:outline-none"
            >
                <option value="">All regions</option>
                <option v-for="r in regions" :key="r" :value="r">{{ r }}</option>
            </select>
        </div>

        <div>
            <label for="board-status" class="block text-xs font-medium text-ink/70">Season</label>
            <select
                id="board-status"
                v-model="filters.status"
                class="mt-1 rounded border border-sand bg-white px-2.5 py-1.5 text-sm text-ink focus:border-pine focus:outline-none"
            >
                <option value="">All statuses</option>
                <option value="in_season">In season</option>
                <option value="shoulder">Shoulder</option>
                <option value="closed_winter">Closed (winter)</option>
                <option value="restricted">Restricted</option>
            </select>
        </div>

        <div>
            <label for="board-badge" class="block text-xs font-medium text-ink/70">Weekend</label>
            <select
                id="board-badge"
                v-model="filters.badge"
                class="mt-1 rounded border border-sand bg-white px-2.5 py-1.5 text-sm text-ink focus:border-pine focus:outline-none"
            >
                <option value="">All signals</option>
                <option value="good">Good</option>
                <option value="mixed">Mixed</option>
                <option value="poor">Poor</option>
                <option value="closed_winter">Closed</option>
                <option value="restricted">Restricted</option>
            </select>
        </div>

        <div>
            <label for="board-sort" class="block text-xs font-medium text-ink/70">Sort</label>
            <select
                id="board-sort"
                v-model="filters.sortBy"
                class="mt-1 rounded border border-sand bg-white px-2.5 py-1.5 text-sm text-ink focus:border-pine focus:outline-none"
            >
                <option value="id"># Default</option>
                <option value="elevation_desc">Elevation (high-low)</option>
                <option value="score_desc">Weekend score</option>
            </select>
        </div>

        <label class="flex cursor-pointer items-center gap-2 pb-1.5 text-sm text-ink">
            <input v-model="filters.snowOnly" type="checkbox" class="h-4 w-4 accent-pine" />
            <span>Snow peaks only</span>
        </label>

        <span class="ml-auto pb-1.5 font-mono text-xs text-ink/70 tabular-nums"> {{ showing }} / {{ total }} </span>
    </section>
</template>
