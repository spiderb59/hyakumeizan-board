<script setup lang="ts">
import { weatherLabel, type MountainDTO } from '@/lib/boardFilter';
import StatusChip from '@/components/StatusChip.vue';
import WeekendBadge from '@/components/WeekendBadge.vue';

defineProps<{
    mountains: MountainDTO[];
}>();
</script>

<template>
    <div class="space-y-3 md:hidden">
        <article v-for="m in mountains" :key="m.id" class="rounded border border-sand bg-white p-3.5">
            <div class="flex items-start justify-between gap-2">
                <div>
                    <div class="flex items-center gap-1.5 font-mono text-xs text-ink/50">
                        <span>#{{ m.id }} · {{ m.region }}</span>
                        <span
                            v-if="m.climb"
                            class="rounded border border-pine/30 bg-pine/10 px-1.5 py-0.5 text-[10px] font-medium text-pine"
                        >
                            Climbed
                        </span>
                    </div>
                    <h2 class="font-medium text-ink">{{ m.name_en }}</h2>
                    <p class="text-xs text-ink/60">{{ m.name_ja }} ({{ m.reading }})</p>
                </div>
                <WeekendBadge :score="m.weekend_score" />
            </div>

            <div class="mt-2.5 flex flex-wrap items-center gap-2">
                <StatusChip :status="m.season_status" />
                <span class="font-mono text-xs text-ink/80 tabular-nums">{{ m.elevation_m }} m</span>
                <span class="text-xs text-ink/60">{{ m.prefecture }}</span>
            </div>

            <dl class="mt-3 grid grid-cols-3 gap-2 border-t border-sand/70 pt-2.5 text-xs">
                <div>
                    <dt class="text-ink/50">Summit</dt>
                    <dd class="font-mono text-ink tabular-nums">
                        {{ m.latest_snapshot ? `${m.latest_snapshot.temp_c.toFixed(1)}°C` : '—' }}
                    </dd>
                </div>
                <div>
                    <dt class="text-ink/50">Wind</dt>
                    <dd class="font-mono text-ink tabular-nums">
                        {{ m.latest_snapshot ? `${m.latest_snapshot.wind_speed_ms.toFixed(1)} m/s` : '—' }}
                    </dd>
                </div>
                <div>
                    <dt class="text-ink/50">Freezing</dt>
                    <dd class="font-mono text-ink tabular-nums">
                        {{
                            m.latest_snapshot
                                ? `${m.latest_snapshot.freezing_level_m} m · ${weatherLabel(m.latest_snapshot.weather_code)}`
                                : '—'
                        }}
                    </dd>
                </div>
            </dl>
        </article>

        <p
            v-if="mountains.length === 0"
            class="rounded border border-sand bg-white px-4 py-8 text-center text-sm text-ink/60"
        >
            No mountains match the current filters.
        </p>
    </div>
</template>
