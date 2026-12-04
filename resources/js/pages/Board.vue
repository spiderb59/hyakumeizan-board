<script setup lang="ts">
import { Head } from '@inertiajs/vue3';

interface ForecastSnapshot {
    id: number;
    fetched_at: string;
    temp_c: number;
    wind_speed_ms: number;
    freezing_level_m: number;
    weather_code: number;
}

interface Mountain {
    id: number;
    name_en: string;
    name_ja: string;
    reading: string;
    elevation_m: number;
    prefecture: string;
    range: string;
    region: string;
    latest_snapshot?: ForecastSnapshot;
}

defineProps<{
    title: string;
    mountains: Mountain[];
}>();
</script>

<template>
    <Head :title="title" />
    <main class="mx-auto min-h-screen max-w-5xl px-6 py-10">
        <header class="mb-8 border-b border-pine/15 pb-6">
            <p class="text-xs font-medium tracking-widest text-vermillion uppercase">Nihon Hyaku-meizan</p>
            <h1 class="mt-1 font-serif text-3xl font-semibold tracking-tight text-pine">
                {{ title }}
            </h1>
            <p class="mt-2 text-sm text-pine/70">
                Unit 0 walking skeleton — live summit snapshot via Laravel for Go + Vue 3 + Inertia.
            </p>
        </header>

        <section aria-label="Mountains conditions table">
            <div class="overflow-x-auto rounded-lg border border-pine/15 bg-white shadow-xs">
                <table class="w-full text-left text-sm">
                    <thead class="border-b border-pine/10 bg-pine/5 text-xs uppercase tracking-wider text-pine/70">
                        <tr>
                            <th class="px-4 py-3">Peak</th>
                            <th class="px-4 py-3">Prefecture</th>
                            <th class="px-4 py-3 text-right">Elevation</th>
                            <th class="px-4 py-3 text-right">Summit Temp</th>
                            <th class="px-4 py-3 text-right">Wind</th>
                            <th class="px-4 py-3 text-right">Freezing Level</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-pine/10">
                        <tr v-for="mountain in mountains" :key="mountain.id" class="hover:bg-paper/60">
                            <td class="px-4 py-3">
                                <div class="font-medium text-pine">{{ mountain.name_en }}</div>
                                <div class="text-xs text-pine/60">{{ mountain.name_ja }}</div>
                            </td>
                            <td class="px-4 py-3 text-pine/80">{{ mountain.prefecture }}</td>
                            <td class="px-4 py-3 text-right tabular-nums text-pine">{{ mountain.elevation_m }} m</td>
                            <td class="px-4 py-3 text-right tabular-nums text-pine">
                                {{
                                    mountain.latest_snapshot ? `${mountain.latest_snapshot.temp_c.toFixed(1)} °C` : '—'
                                }}
                            </td>
                            <td class="px-4 py-3 text-right tabular-nums text-pine">
                                {{
                                    mountain.latest_snapshot
                                        ? `${mountain.latest_snapshot.wind_speed_ms.toFixed(1)} m/s`
                                        : '—'
                                }}
                            </td>
                            <td class="px-4 py-3 text-right tabular-nums text-pine">
                                {{ mountain.latest_snapshot ? `${mountain.latest_snapshot.freezing_level_m} m` : '—' }}
                            </td>
                        </tr>
                    </tbody>
                </table>
            </div>
        </section>
    </main>
</template>
