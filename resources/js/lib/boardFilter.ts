export interface SnapshotDTO {
    fetched_at: string;
    temp_c: number;
    apparent_temp_c: number;
    wind_speed_ms: number;
    wind_gust_ms: number;
    precip_mm: number;
    snow_depth_cm: number;
    freezing_level_m: number;
    weather_code: number;
}

export interface ScoreDTO {
    score: number;
    badge: string;
    reasons: string[];
}

export interface ClimbDTO {
    climbed_at: string;
    spot_guide_url?: string;
    video_url?: string;
    notes?: string;
}

export interface MountainDTO {
    id: number;
    name_en: string;
    name_ja: string;
    reading: string;
    elevation_m: number;
    prefecture: string;
    range: string;
    region: string;
    season_status: string;
    latest_snapshot?: SnapshotDTO;
    weekend_score?: ScoreDTO;
    climb?: ClimbDTO;
}

export interface BoardFiltersState {
    search: string;
    region: string;
    status: string;
    badge: string;
    snowOnly: boolean;
    sortBy: 'id' | 'elevation_desc' | 'score_desc';
}

export function filterAndSortMountains(mountains: MountainDTO[], filters: BoardFiltersState): MountainDTO[] {
    const query = filters.search.trim().toLowerCase();

    const filtered = mountains.filter((m) => {
        if (filters.region && m.region !== filters.region) {
            return false;
        }
        if (filters.status && m.season_status !== filters.status) {
            return false;
        }
        if (filters.badge && m.weekend_score?.badge !== filters.badge) {
            return false;
        }
        if (filters.snowOnly && (m.latest_snapshot?.snow_depth_cm ?? 0) <= 0) {
            return false;
        }
        if (query) {
            const hay = `${m.name_en} ${m.name_ja} ${m.reading} ${m.prefecture}`.toLowerCase();
            if (!hay.includes(query)) {
                return false;
            }
        }
        return true;
    });

    const sorted = [...filtered];
    if (filters.sortBy === 'elevation_desc') {
        sorted.sort((a, b) => b.elevation_m - a.elevation_m || a.id - b.id);
    } else if (filters.sortBy === 'score_desc') {
        sorted.sort((a, b) => (b.weekend_score?.score ?? -1) - (a.weekend_score?.score ?? -1) || a.id - b.id);
    } else {
        sorted.sort((a, b) => a.id - b.id);
    }
    return sorted;
}

export function weatherLabel(code: number): string {
    if (code === 0) return 'Clear';
    if (code <= 3) return 'Partly cloudy';
    if (code === 45 || code === 48) return 'Fog';
    if (code >= 51 && code <= 67) return 'Rain';
    if (code >= 71 && code <= 77) return 'Snow';
    if (code >= 80 && code <= 82) return 'Showers';
    if (code >= 85 && code <= 86) return 'Snow showers';
    if (code >= 95) return 'Thunderstorm';
    return `WMO ${code}`;
}
