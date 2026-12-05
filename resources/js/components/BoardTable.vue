<script setup lang="ts">
import { weatherLabel, type MountainDTO } from '@/lib/boardFilter';
import StatusChip from '@/components/StatusChip.vue';
import WeekendBadge from '@/components/WeekendBadge.vue';

defineProps<{
    mountains: MountainDTO[];
}>();
</script>

<template>
    <div class="hidden overflow-x-auto rounded border border-sand bg-white md:block">
        <table class="w-full text-left text-sm">
            <thead class="border-b border-sand bg-paper text-xs font-medium tracking-wider text-ink/70 uppercase">
                <tr>
                    <th class="px-3.5 py-2.5 font-mono">#</th>
                    <th class="px-3.5 py-2.5">Peak</th>
                    <th class="px-3.5 py-2.5">Prefecture</th>
                    <th class="px-3.5 py-2.5 text-right">Elevation</th>
                    <th class="px-3.5 py-2.5">Season</th>
                    <th class="px-3.5 py-2.5 text-right">Temp</th>
                    <th class="px-3.5 py-2.5 text-right">Wind / Gust</th>
                    <th class="px-3.5 py-2.5 text-right">Freezing</th>
                    <th class="px-3.5 py-2.5">Sky</th>
                    <th class="px-3.5 py-2.5 text-right">Weekend</th>
                </tr>
            </thead>
            <tbody class="divide-y divide-sand/70">
                <tr v-for="m in mountains" :key="m.id" class="hover:bg-paper/60">
                    <td class="px-3.5 py-2.5 font-mono text-xs text-ink/50 tabular-nums">{{ m.id }}</td>
                    <td class="px-3.5 py-2.5">
                        <div class="flex items-center gap-1.5">
                            <span class="font-medium text-ink">{{ m.name_en }}</span>
                            <span
                                v-if="m.climb"
                                class="inline-flex items-center rounded border border-pine/30 bg-pine/10 px-1.5 py-0.5 font-mono text-[10px] font-medium text-pine"
                                :title="`Climbed ${m.climb.climbed_at}`"
                            >
                                Climbed
                            </span>
                        </div>
                        <div class="text-xs text-ink/60">
                            {{ m.name_ja }} · {{ m.reading }}
                            <template v-if="m.climb">
                                <a
                                    v-if="m.climb.spot_guide_url"
                                    :href="m.climb.spot_guide_url"
                                    target="_blank"
                                    rel="noopener noreferrer"
                                    class="ml-1.5 text-pine underline decoration-sand underline-offset-2 hover:text-vermillion"
                                >
                                    Guide
                                </a>
                                <a
                                    v-if="m.climb.video_url"
                                    :href="m.climb.video_url"
                                    target="_blank"
                                    rel="noopener noreferrer"
                                    class="ml-1.5 text-pine underline decoration-sand underline-offset-2 hover:text-vermillion"
                                >
                                    Video
                                </a>
                            </template>
                        </div>
                    </td>
                    <td class="px-3.5 py-2.5 text-xs text-ink/80">
                        <div>{{ m.prefecture }}</div>
                        <div class="text-ink/50">{{ m.region }}</div>
                    </td>
                    <td class="px-3.5 py-2.5 text-right font-mono text-xs text-ink tabular-nums">
                        {{ m.elevation_m }} m
                    </td>
                    <td class="px-3.5 py-2.5">
                        <StatusChip :status="m.season_status" />
                    </td>
                    <td class="px-3.5 py-2.5 text-right font-mono text-xs text-ink tabular-nums">
                        {{ m.latest_snapshot ? `${m.latest_snapshot.temp_c.toFixed(1)}°C` : '—' }}
                    </td>
                    <td class="px-3.5 py-2.5 text-right font-mono text-xs text-ink tabular-nums">
                        <template v-if="m.latest_snapshot">
                            {{ m.latest_snapshot.wind_speed_ms.toFixed(1) }} /
                            {{ m.latest_snapshot.wind_gust_ms.toFixed(1) }} m/s
                        </template>
                        <template v-else>—</template>
                    </td>
                    <td class="px-3.5 py-2.5 text-right font-mono text-xs text-ink tabular-nums">
                        {{ m.latest_snapshot ? `${m.latest_snapshot.freezing_level_m} m` : '—' }}
                    </td>
                    <td class="px-3.5 py-2.5 text-xs text-ink/80">
                        {{ m.latest_snapshot ? weatherLabel(m.latest_snapshot.weather_code) : '—' }}
                    </td>
                    <td class="px-3.5 py-2.5 text-right">
                        <WeekendBadge :score="m.weekend_score" />
                    </td>
                </tr>
                <tr v-if="mountains.length === 0">
                    <td colspan="10" class="px-4 py-10 text-center text-sm text-ink/60">
                        No mountains match the current filters.
                    </td>
                </tr>
            </tbody>
        </table>
    </div>
</template>
