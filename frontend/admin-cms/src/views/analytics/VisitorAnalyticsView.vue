<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { api } from '../../api/client'
import AppLayout from '../../components/layout/AppLayout.vue'
import BladeIcon from '../../components/common/BladeIcon.vue'

type PeriodKey = 'realtime' | 'daily' | 'monthly' | 'yearly'

interface TrafficPoint {
  label: string
  full_date: string
  views: number
  visitors: number
}

interface BreakdownItem {
  name: string
  count: number
  percentage: number
}

interface TopPageStat {
  path: string
  locale: string
  views: number
  visitors: number
}

interface TopArticle {
  id: number
  title_id: string
  slug_id: string
  views: number
}

interface RecentHit {
  path: string
  locale: string
  device_type: string
  referrer: string
  created_at: string
}

interface VisitorAnalyticsSummary {
  active_visitors_now: number
  views_today: number
  visitors_today: number
  views_this_month: number
  visitors_this_month: number
  views_this_year: number
  visitors_this_year: number
  views_all_time: number
}

interface VisitorAnalyticsReport {
  period: PeriodKey
  period_views: number
  period_visitors: number
  summary: VisitorAnalyticsSummary
  series: TrafficPoint[]
  devices: BreakdownItem[]
  locales: BreakdownItem[]
  referrers: BreakdownItem[]
  top_pages: TopPageStat[]
  top_articles: TopArticle[]
  recent_hits: RecentHit[]
  generated_at: string
}

const periods: { key: PeriodKey; label: string; subtitle: string }[] = [
  { key: 'realtime', label: 'Real-Time', subtitle: '60 Menit Terakhir (per 5 menit)' },
  { key: 'daily', label: 'Harian', subtitle: '30 Hari Terakhir' },
  { key: 'monthly', label: 'Bulanan', subtitle: '12 Bulan Terakhir' },
  { key: 'yearly', label: 'Tahunan', subtitle: '5 Tahun Terakhir' },
]

const selectedPeriod = ref<PeriodKey>('realtime')
const report = ref<VisitorAnalyticsReport | null>(null)
const isLoading = ref(true)
const isRefreshing = ref(false)
const errorMessage = ref('')
const autoRefreshEnabled = ref(true)
const hoveredIndex = ref<number | null>(null)

let refreshTimer: number | null = null

const activePeriodMeta = computed(() => {
  return periods.find((p) => p.key === selectedPeriod.value) ?? {
    key: 'realtime' as PeriodKey,
    label: 'Real-Time',
    subtitle: '60 Menit Terakhir (per 5 menit)',
  }
})

const maxSeriesValue = computed(() => {
  const series = report.value?.series ?? []
  let maxVal = 1
  for (const pt of series) {
    if (pt.views > maxVal) maxVal = pt.views
    if (pt.visitors > maxVal) maxVal = pt.visitors
  }
  return maxVal
})

const averageViewsPerBucket = computed(() => {
  const series = report.value?.series ?? []
  if (!series.length) return 0
  const total = series.reduce((acc, item) => acc + item.views, 0)
  return Math.round(total / series.length)
})

const peakBucket = computed((): TrafficPoint | null => {
  const series = report.value?.series ?? []
  const first = series[0]
  if (!first) return null
  return series.reduce((best, curr) => (curr.views > best.views ? curr : best), first)
})

async function fetchReport(silent = false) {
  if (silent) {
    isRefreshing.value = true
  } else {
    isLoading.value = true
  }
  errorMessage.value = ''

  try {
    const res = await api.get<any>(`/api/v1/admin/analytics/visitors?period=${selectedPeriod.value}`)
    const payload = res?.data ?? res
    report.value = payload as VisitorAnalyticsReport
  } catch (err: any) {
    errorMessage.value = err?.detail || err?.message || 'Gagal memuat data statistik pengunjung.'
  } finally {
    isLoading.value = false
    isRefreshing.value = false
  }
}

function scheduleAutoRefresh() {
  if (refreshTimer !== null) {
    window.clearInterval(refreshTimer)
    refreshTimer = null
  }
  if (!autoRefreshEnabled.value) return
  const intervalMs = selectedPeriod.value === 'realtime' ? 10000 : 30000
  refreshTimer = window.setInterval(() => {
    fetchReport(true)
  }, intervalMs)
}

function selectPeriod(period: PeriodKey) {
  if (selectedPeriod.value === period) return
  selectedPeriod.value = period
}

function formatNumber(val: number | undefined | null): string {
  return new Intl.NumberFormat('id-ID').format(val ?? 0)
}

function barHeightPct(val: number): string {
  if (val <= 0) return '4%'
  const pct = Math.max(6, Math.round((val / maxSeriesValue.value) * 100))
  return `${pct}%`
}

function formatTimeWIB(iso: string | undefined): string {
  if (!iso) return '-'
  try {
    return new Intl.DateTimeFormat('id-ID', {
      timeZone: 'Asia/Jakarta',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    }).format(new Date(iso))
  } catch {
    return iso
  }
}

function formatDateTimeWIB(iso: string | undefined): string {
  if (!iso) return '-'
  try {
    return new Intl.DateTimeFormat('id-ID', {
      timeZone: 'Asia/Jakarta',
      day: '2-digit',
      month: 'short',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    }).format(new Date(iso))
  } catch {
    return iso
  }
}

function formatDeviceName(name: string): string {
  const lower = (name || '').toLowerCase()
  if (lower === 'mobile') return 'Mobile / Ponsel'
  if (lower === 'desktop') return 'Desktop / Laptop'
  if (lower === 'tablet') return 'Tablet'
  if (lower === 'bot') return 'Bot / Crawler'
  return name || 'Lainnya'
}

function formatLocaleName(name: string): string {
  const lower = (name || '').toLowerCase()
  if (lower === 'id') return 'Bahasa Indonesia (ID)'
  if (lower === 'en') return 'English (EN)'
  return name ? name.toUpperCase() : 'Default'
}

watch(selectedPeriod, () => {
  fetchReport(false)
  scheduleAutoRefresh()
})

watch(autoRefreshEnabled, () => {
  scheduleAutoRefresh()
})

onMounted(() => {
  fetchReport(false)
  scheduleAutoRefresh()
})

onUnmounted(() => {
  if (refreshTimer !== null) {
    window.clearInterval(refreshTimer)
    refreshTimer = null
  }
})
</script>

<template>
  <AppLayout>
    <div class="analytics-page">
      <!-- Header -->
      <header class="page-header">
        <div class="header-left">
          <div class="live-badge" :class="{ paused: !autoRefreshEnabled }">
            <span class="live-dot"></span>
            <span>{{ autoRefreshEnabled ? 'LIVE' : 'PAUSED' }}</span>
          </div>
          <div>
            <h1 class="page-title">Statistik Pengunjung &amp; Analitik Real-Time</h1>
            <p class="page-subtitle">
              Pemantauan trafik real-time, harian, bulanan, dan tahunan langsung dari database kunjungan publik (WIB).
            </p>
          </div>
        </div>

        <div class="header-actions">
          <span v-if="report?.generated_at" class="last-sync">
            Pembaruan: {{ formatTimeWIB(report.generated_at) }} WIB
          </span>
          <button
            type="button"
            class="btn-toggle"
            :class="{ active: autoRefreshEnabled }"
            @click="autoRefreshEnabled = !autoRefreshEnabled"
          >
            <BladeIcon name="clock" size="16" />
            <span>{{ autoRefreshEnabled ? (selectedPeriod === 'realtime' ? 'Auto 10d' : 'Auto 30d') : 'Auto Off' }}</span>
          </button>
          <button type="button" class="btn-refresh" :disabled="isRefreshing || isLoading" @click="fetchReport(true)">
            <BladeIcon name="arrow-path" size="16" :class="{ spin: isRefreshing }" />
            <span>Segarkan</span>
          </button>
        </div>
      </header>

      <div v-if="errorMessage" class="alert-error">
        {{ errorMessage }}
      </div>

      <!-- Summary KPI Cards (Always Real-Time + Hari + Bulan + Tahun) -->
      <section class="kpi-grid">
        <div class="kpi-card kpi-live">
          <div class="kpi-top">
            <span class="kpi-label">Pengunjung Aktif Sekarang</span>
            <span class="kpi-icon kpi-icon-live"><BladeIcon name="bolt" size="18" /></span>
          </div>
          <div class="kpi-value">{{ formatNumber(report?.summary.active_visitors_now) }}</div>
          <div class="kpi-foot">Aktif dalam 5 menit terakhir</div>
        </div>

        <div class="kpi-card">
          <div class="kpi-top">
            <span class="kpi-label">Hari Ini (Harian)</span>
            <span class="kpi-icon"><BladeIcon name="eye" size="18" /></span>
          </div>
          <div class="kpi-value">{{ formatNumber(report?.summary.views_today) }}</div>
          <div class="kpi-foot">{{ formatNumber(report?.summary.visitors_today) }} pengunjung unik</div>
        </div>

        <div class="kpi-card">
          <div class="kpi-top">
            <span class="kpi-label">Bulan Ini (Bulanan)</span>
            <span class="kpi-icon"><BladeIcon name="users" size="18" /></span>
          </div>
          <div class="kpi-value">{{ formatNumber(report?.summary.views_this_month) }}</div>
          <div class="kpi-foot">{{ formatNumber(report?.summary.visitors_this_month) }} pengunjung unik</div>
        </div>

        <div class="kpi-card">
          <div class="kpi-top">
            <span class="kpi-label">Tahun Ini (Tahunan)</span>
            <span class="kpi-icon"><BladeIcon name="presentation-chart-line" size="18" /></span>
          </div>
          <div class="kpi-value">{{ formatNumber(report?.summary.views_this_year) }}</div>
          <div class="kpi-foot">
            {{ formatNumber(report?.summary.visitors_this_year) }} unik &bull; Total: {{ formatNumber(report?.summary.views_all_time) }}
          </div>
        </div>
      </section>

      <!-- Period Tabs & Main Chart Card -->
      <section class="chart-panel card">
        <div class="chart-header">
          <div>
            <h2 class="section-title">Grafik Trafik Pengunjung — {{ activePeriodMeta.label }}</h2>
            <p class="section-subtitle">{{ activePeriodMeta.subtitle }}</p>
          </div>

          <div class="period-tabs" role="tablist" aria-label="Pilih periode statistik">
            <button
              v-for="p in periods"
              :key="p.key"
              type="button"
              role="tab"
              :aria-selected="selectedPeriod === p.key"
              class="period-tab"
              :class="{ active: selectedPeriod === p.key }"
              @click="selectPeriod(p.key)"
            >
              {{ p.label }}
            </button>
          </div>
        </div>

        <div class="period-stats-bar">
          <div class="stat-pill">
            <span class="stat-pill-label">Total Tayangan Periode</span>
            <strong class="stat-pill-val">{{ formatNumber(report?.period_views) }}</strong>
          </div>
          <div class="stat-pill">
            <span class="stat-pill-label">Pengunjung Unik Periode</span>
            <strong class="stat-pill-val">{{ formatNumber(report?.period_visitors) }}</strong>
          </div>
          <div class="stat-pill">
            <span class="stat-pill-label">Rata-rata / Interval</span>
            <strong class="stat-pill-val">{{ formatNumber(averageViewsPerBucket) }}</strong>
          </div>
          <div v-if="peakBucket" class="stat-pill">
            <span class="stat-pill-label">Puncak Trafik</span>
            <strong class="stat-pill-val">{{ peakBucket.label }} ({{ formatNumber(peakBucket.views) }})</strong>
          </div>
          <div class="chart-legend">
            <span class="legend-item"><span class="legend-swatch swatch-views"></span> Tayangan (Views)</span>
            <span class="legend-item"><span class="legend-swatch swatch-visitors"></span> Pengunjung Unik</span>
          </div>
        </div>

        <div v-if="isLoading && !report" class="loading-box">Memuat grafik statistik...</div>

        <div v-else-if="report && report.series.length" class="chart-scroll">
          <div class="bar-chart" :class="{ compact: report.series.length > 14 }">
            <div
              v-for="(pt, idx) in report.series"
              :key="`${pt.full_date}-${idx}`"
              class="bar-group"
              @mouseenter="hoveredIndex = idx"
              @mouseleave="hoveredIndex = null"
            >
              <div v-if="hoveredIndex === idx" class="bar-tooltip">
                <div class="tooltip-title">{{ pt.full_date }}</div>
                <div>Tayangan: <strong>{{ formatNumber(pt.views) }}</strong></div>
                <div>Unik: <strong>{{ formatNumber(pt.visitors) }}</strong></div>
              </div>

              <div class="bars-pair">
                <div class="bar-col">
                  <span v-if="pt.views > 0 && report.series.length <= 15" class="bar-num">{{ pt.views }}</span>
                  <div class="bar bar-views" :style="{ height: barHeightPct(pt.views) }"></div>
                </div>
                <div class="bar-col">
                  <span v-if="pt.visitors > 0 && report.series.length <= 15" class="bar-num">{{ pt.visitors }}</span>
                  <div class="bar bar-visitors" :style="{ height: barHeightPct(pt.visitors) }"></div>
                </div>
              </div>
              <div class="bar-label" :title="pt.full_date">{{ pt.label }}</div>
            </div>
          </div>
        </div>

        <div v-else class="empty-box">Belum ada data kunjungan pada periode ini.</div>
      </section>

      <!-- Breakdown Grid: Devices, Locales, Referrers -->
      <section class="breakdown-grid">
        <div class="card">
          <div class="card-head">
            <BladeIcon name="device-phone-mobile" size="18" />
            <h3>Perangkat Pengunjung</h3>
          </div>
          <div v-if="report?.devices?.length" class="breakdown-list">
            <div v-for="item in report.devices" :key="item.name" class="breakdown-row">
              <div class="breakdown-meta">
                <span>{{ formatDeviceName(item.name) }}</span>
                <span>{{ formatNumber(item.count) }} ({{ item.percentage }}%)</span>
              </div>
              <div class="progress-track">
                <div class="progress-fill fill-green" :style="{ width: `${Math.min(100, item.percentage)}%` }"></div>
              </div>
            </div>
          </div>
          <div v-else class="empty-mini">Belum ada data perangkat.</div>
        </div>

        <div class="card">
          <div class="card-head">
            <BladeIcon name="globe-alt" size="18" />
            <h3>Bahasa / Locale</h3>
          </div>
          <div v-if="report?.locales?.length" class="breakdown-list">
            <div v-for="item in report.locales" :key="item.name" class="breakdown-row">
              <div class="breakdown-meta">
                <span>{{ formatLocaleName(item.name) }}</span>
                <span>{{ formatNumber(item.count) }} ({{ item.percentage }}%)</span>
              </div>
              <div class="progress-track">
                <div class="progress-fill fill-blue" :style="{ width: `${Math.min(100, item.percentage)}%` }"></div>
              </div>
            </div>
          </div>
          <div v-else class="empty-mini">Belum ada data bahasa.</div>
        </div>

        <div class="card">
          <div class="card-head">
            <BladeIcon name="chart-bar" size="18" />
            <h3>Sumber Rujukan (Referrer)</h3>
          </div>
          <div v-if="report?.referrers?.length" class="breakdown-list">
            <div v-for="item in report.referrers" :key="item.name" class="breakdown-row">
              <div class="breakdown-meta">
                <span class="truncate">{{ item.name }}</span>
                <span>{{ formatNumber(item.count) }} ({{ item.percentage }}%)</span>
              </div>
              <div class="progress-track">
                <div class="progress-fill fill-amber" :style="{ width: `${Math.min(100, item.percentage)}%` }"></div>
              </div>
            </div>
          </div>
          <div v-else class="empty-mini">Belum ada data rujukan.</div>
        </div>
      </section>

      <!-- Top Pages & Top Articles -->
      <section class="tables-grid">
        <div class="card">
          <div class="card-head">
            <BladeIcon name="document-text" size="18" />
            <h3>Halaman Paling Banyak Dikunjungi ({{ activePeriodMeta.label }})</h3>
          </div>
          <div class="table-wrap" v-if="report?.top_pages?.length">
            <table class="data-table">
              <thead>
                <tr>
                  <th>Path URL</th>
                  <th>Locale</th>
                  <th class="num">Tayangan</th>
                  <th class="num">Unik</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="pg in report.top_pages" :key="`${pg.path}-${pg.locale}`">
                  <td class="mono path-cell" :title="pg.path">{{ pg.path }}</td>
                  <td><span class="badge">{{ pg.locale || 'id' }}</span></td>
                  <td class="num"><strong>{{ formatNumber(pg.views) }}</strong></td>
                  <td class="num">{{ formatNumber(pg.visitors) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          <div v-else class="empty-mini">Belum ada data halaman pada periode ini.</div>
        </div>

        <div class="card">
          <div class="card-head">
            <BladeIcon name="newspaper" size="18" />
            <h3>Artikel Terpopuler ({{ activePeriodMeta.label }})</h3>
          </div>
          <div class="table-wrap" v-if="report?.top_articles?.length">
            <table class="data-table">
              <thead>
                <tr>
                  <th>Judul Artikel</th>
                  <th class="num">Tayangan</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="art in report.top_articles" :key="art.id">
                  <td>
                    <div class="article-title">{{ art.title_id || art.slug_id }}</div>
                    <div class="article-slug">/{{ art.slug_id }}</div>
                  </td>
                  <td class="num"><strong>{{ formatNumber(art.views) }}</strong></td>
                </tr>
              </tbody>
            </table>
          </div>
          <div v-else class="empty-mini">Belum ada artikel yang dikunjungi pada periode ini.</div>
        </div>
      </section>

      <!-- Live Recent Hits -->
      <section class="card">
        <div class="card-head">
          <BladeIcon name="bolt" size="18" />
          <h3>Log Kunjungan Terbaru (Real-Time Feed)</h3>
        </div>
        <div class="table-wrap" v-if="report?.recent_hits?.length">
          <table class="data-table">
            <thead>
              <tr>
                <th>Waktu (WIB)</th>
                <th>Halaman</th>
                <th>Locale</th>
                <th>Perangkat</th>
                <th>Referrer</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(hit, i) in report.recent_hits" :key="`${hit.created_at}-${i}`">
                <td class="nowrap">{{ formatDateTimeWIB(hit.created_at) }}</td>
                <td class="mono path-cell" :title="hit.path">{{ hit.path }}</td>
                <td><span class="badge">{{ hit.locale || 'id' }}</span></td>
                <td>{{ formatDeviceName(hit.device_type) }}</td>
                <td class="mono ref-cell" :title="hit.referrer || 'Direct'">{{ hit.referrer || 'Direct' }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else class="empty-mini">Belum ada kunjungan tercatat.</div>
      </section>
    </div>
  </AppLayout>
</template>

<style scoped>
.analytics-page {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.page-header {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 16px;
  background: #ffffff;
  border: 1px solid #e2e8f0;
  border-radius: 14px;
  padding: 20px 24px;
}

.header-left {
  display: flex;
  align-items: flex-start;
  gap: 14px;
}

.live-badge {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 10px;
  border-radius: 999px;
  background: #ecfdf5;
  color: #047857;
  border: 1px solid #a7f3d0;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.05em;
  margin-top: 4px;
}

.live-badge.paused {
  background: #f1f5f9;
  color: #475569;
  border-color: #cbd5e1;
}

.live-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #10b981;
  animation: pulse 1.6s infinite;
}

.live-badge.paused .live-dot {
  background: #94a3b8;
  animation: none;
}

@keyframes pulse {
  0%, 100% { opacity: 1; transform: scale(1); }
  50% { opacity: 0.45; transform: scale(1.25); }
}

.page-title {
  margin: 0;
  font-size: 20px;
  font-weight: 700;
  color: #0f172a;
}

.page-subtitle {
  margin: 4px 0 0;
  font-size: 13px;
  color: #64748b;
}

.header-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
}

.last-sync {
  font-size: 12px;
  color: #64748b;
}

.btn-toggle,
.btn-refresh {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 8px 14px;
  border-radius: 8px;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  border: 1px solid #cbd5e1;
  background: #ffffff;
  color: #334155;
  transition: all 0.15s ease;
}

.btn-toggle.active {
  background: #ecfdf5;
  color: #047857;
  border-color: #6ee7b7;
}

.btn-refresh {
  background: #059669;
  color: #ffffff;
  border-color: #059669;
}

.btn-refresh:hover:not(:disabled) {
  background: #047857;
}

.btn-refresh:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.spin {
  animation: spin 0.9s linear infinite;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.alert-error {
  padding: 12px 16px;
  border-radius: 10px;
  background: #fef2f2;
  border: 1px solid #fecaca;
  color: #b91c1c;
  font-size: 13px;
}

.kpi-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 16px;
}

.kpi-card {
  background: #ffffff;
  border: 1px solid #e2e8f0;
  border-radius: 14px;
  padding: 18px 20px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.kpi-card.kpi-live {
  background: linear-gradient(135deg, #ecfdf5 0%, #ffffff 100%);
  border-color: #a7f3d0;
}

.kpi-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.kpi-label {
  font-size: 13px;
  font-weight: 600;
  color: #475569;
}

.kpi-icon {
  width: 34px;
  height: 34px;
  border-radius: 10px;
  background: #f1f5f9;
  color: #334155;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.kpi-icon-live {
  background: #d1fae5;
  color: #047857;
}

.kpi-value {
  font-size: 28px;
  font-weight: 800;
  color: #0f172a;
  line-height: 1.1;
}

.kpi-foot {
  font-size: 12px;
  color: #64748b;
}

.card {
  background: #ffffff;
  border: 1px solid #e2e8f0;
  border-radius: 14px;
  padding: 20px 24px;
}

.chart-panel {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.chart-header {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 14px;
}

.section-title {
  margin: 0;
  font-size: 16px;
  font-weight: 700;
  color: #0f172a;
}

.section-subtitle {
  margin: 3px 0 0;
  font-size: 13px;
  color: #64748b;
}

.period-tabs {
  display: inline-flex;
  background: #f1f5f9;
  padding: 4px;
  border-radius: 10px;
  gap: 4px;
}

.period-tab {
  border: none;
  background: transparent;
  padding: 8px 14px;
  border-radius: 8px;
  font-size: 13px;
  font-weight: 600;
  color: #475569;
  cursor: pointer;
  transition: all 0.15s ease;
}

.period-tab.active {
  background: #059669;
  color: #ffffff;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.12);
}

.period-stats-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 16px;
  padding: 12px 16px;
  border-radius: 10px;
  background: #f8fafc;
  border: 1px solid #e2e8f0;
}

.stat-pill {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding-right: 16px;
  border-right: 1px solid #e2e8f0;
}

.stat-pill-label {
  font-size: 11px;
  color: #64748b;
}

.stat-pill-val {
  font-size: 15px;
  color: #0f172a;
}

.chart-legend {
  margin-left: auto;
  display: flex;
  align-items: center;
  gap: 14px;
  font-size: 12px;
  color: #475569;
}

.legend-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.legend-swatch {
  width: 12px;
  height: 12px;
  border-radius: 3px;
}

.swatch-views {
  background: #059669;
}

.swatch-visitors {
  background: #0284c7;
}

.chart-scroll {
  overflow-x: auto;
  padding-bottom: 6px;
}

.bar-chart {
  display: flex;
  align-items: flex-end;
  gap: 10px;
  height: 250px;
  padding-top: 34px;
  min-width: 100%;
}

.bar-chart.compact {
  gap: 6px;
  min-width: 780px;
}

.bar-group {
  flex: 1;
  min-width: 24px;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-end;
  position: relative;
}

.bar-tooltip {
  position: absolute;
  top: -8px;
  left: 50%;
  transform: translateX(-50%);
  background: #0f172a;
  color: #ffffff;
  padding: 6px 10px;
  border-radius: 8px;
  font-size: 11px;
  white-space: nowrap;
  z-index: 10;
  pointer-events: none;
  box-shadow: 0 4px 12px rgba(15, 23, 42, 0.25);
}

.tooltip-title {
  font-weight: 700;
  margin-bottom: 2px;
  color: #a7f3d0;
}

.bars-pair {
  display: flex;
  align-items: flex-end;
  justify-content: center;
  gap: 3px;
  width: 100%;
  height: 185px;
  border-bottom: 1px solid #e2e8f0;
  padding: 0 2px;
}

.bar-col {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-end;
  height: 100%;
  width: 44%;
  max-width: 18px;
}

.bar-num {
  font-size: 10px;
  color: #475569;
  margin-bottom: 3px;
}

.bar {
  width: 100%;
  border-radius: 4px 4px 0 0;
  transition: height 0.25s ease, opacity 0.15s ease;
}

.bar-group:hover .bar {
  opacity: 0.85;
}

.bar-views {
  background: #059669;
}

.bar-visitors {
  background: #0284c7;
}

.bar-label {
  margin-top: 8px;
  font-size: 11px;
  color: #64748b;
  white-space: nowrap;
}

.breakdown-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
  gap: 16px;
}

.card-head {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #0f172a;
  margin-bottom: 14px;
}

.card-head h3 {
  margin: 0;
  font-size: 15px;
  font-weight: 700;
}

.breakdown-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.breakdown-meta {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  font-size: 13px;
  color: #334155;
  margin-bottom: 5px;
}

.truncate {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 180px;
}

.progress-track {
  height: 8px;
  border-radius: 999px;
  background: #f1f5f9;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  border-radius: 999px;
}

.fill-green { background: #10b981; }
.fill-blue { background: #0ea5e9; }
.fill-amber { background: #f59e0b; }

.tables-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(360px, 1fr));
  gap: 16px;
}

.table-wrap {
  overflow-x: auto;
}

.data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
}

.data-table th {
  text-align: left;
  padding: 10px 10px;
  border-bottom: 1px solid #e2e8f0;
  color: #64748b;
  font-weight: 600;
  font-size: 12px;
}

.data-table td {
  padding: 10px 10px;
  border-bottom: 1px solid #f1f5f9;
  color: #1e293b;
}

.data-table th.num,
.data-table td.num {
  text-align: right;
}

.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
}

.path-cell {
  max-width: 260px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ref-cell {
  max-width: 200px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: #64748b;
}

.nowrap {
  white-space: nowrap;
}

.badge {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
  background: #f1f5f9;
  color: #334155;
}

.article-title {
  font-weight: 600;
  color: #0f172a;
}

.article-slug {
  font-size: 11px;
  color: #64748b;
}

.loading-box,
.empty-box,
.empty-mini {
  padding: 24px;
  text-align: center;
  color: #64748b;
  font-size: 13px;
}
</style>
