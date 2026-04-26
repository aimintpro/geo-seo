<script setup lang="ts">
import { ref, onMounted } from 'vue'
import * as echarts from 'echarts'
import { TrendCharts, Document, View, Search } from '@element-plus/icons-vue'

const loading = ref(true)
const statsData = ref({
  totalArticles: 128,
  publishedArticles: 98,
  draftArticles: 30,
  totalViews: 25640,
  totalCategories: 4,
  totalTags: 6,
  aiSummaryRate: 87
})

const topArticles = ref([
  { title: 'Nuxt 3 完全指南：从入门到精通', views: 2341 },
  { title: 'SEO 优化清单：2024 最新版', views: 1892 },
  { title: 'Vue 3 Composition API 最佳实践', views: 1567 },
  { title: 'Docker 容器化部署完全指南', views: 1234 },
  { title: 'Go Web 开发实战', views: 987 }
])

const chartRef = ref<HTMLDivElement>()
const sourceChartRef = ref<HTMLDivElement>()

onMounted(async () => {
  initCharts()
})

const fetchStats = async () => {
  console.log('Using mock dashboard data')
}

const initCharts = () => {
  if (chartRef.value) {
    const chart = echarts.init(chartRef.value)
    const option = {
      tooltip: { trigger: 'axis' },
      legend: { data: ['访问量', '文章数'] },
      grid: { left: '3%', right: '4%', bottom: '3%', containLabel: true },
      xAxis: {
        type: 'category',
        data: ['周一', '周二', '周三', '周四', '周五', '周六', '周日']
      },
      yAxis: [{ type: 'value' }, { type: 'value', splitLine: { show: false } }],
      series: [
        {
          name: '访问量',
          type: 'line',
          smooth: true,
          data: [820, 932, 901, 1234, 1290, 1330, 1520],
          areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(59, 130, 246, 0.3)' },
            { offset: 1, color: 'rgba(59, 130, 246, 0.05)' }
          ]) },
          lineStyle: { color: '#3b82f6', width: 2 },
          itemStyle: { color: '#3b82f6' }
        },
        {
          name: '文章数',
          type: 'bar',
          yAxisIndex: 1,
          data: [2, 3, 1, 4, 2, 1, 3],
          itemStyle: { color: '#10b981', borderRadius: [4, 4, 0, 0] }
        }
      ]
    }
    chart.setOption(option)
  }

  if (sourceChartRef.value) {
    const chart = echarts.init(sourceChartRef.value)
    const option = {
      tooltip: { trigger: 'item' },
      legend: { orient: 'vertical', left: 'left' },
      series: [{
        name: '访问来源',
        type: 'pie',
        radius: ['40%', '70%'],
        avoidLabelOverlap: false,
        itemStyle: { borderRadius: 8, borderColor: '#fff', borderWidth: 2 },
        label: { show: false },
        emphasis: { label: { show: true, fontSize: 14, fontWeight: 'bold' } },
        data: [
          { value: 45, name: '搜索引擎', itemStyle: { color: '#3b82f6' } },
          { value: 28, name: '直接访问', itemStyle: { color: '#10b981' } },
          { value: 18, name: '外链引用', itemStyle: { color: '#f59e0b' } },
          { value: 9, name: '社交媒体', itemStyle: { color: '#ec4899' } }
        ]
      }]
    }
    chart.setOption(option)
  }
}
</script>

<template>
  <div class="page-stack">
    <section class="metric-grid">
      <article class="metric-card">
        <div class="metric-icon" style="background: rgba(59, 130, 246, 0.1)">
          <el-icon :size="24" color="#3b82f6"><Document /></el-icon>
        </div>
        <div class="metric-content">
          <span class="metric-label">文章总数</span>
          <strong class="metric-value">{{ statsData.totalArticles }}</strong>
          <span class="metric-sub">已发布 {{ statsData.publishedArticles }} / 草稿 {{ statsData.draftArticles }}</span>
        </div>
      </article>

      <article class="metric-card">
        <div class="metric-icon" style="background: rgba(16, 185, 129, 0.1)">
          <el-icon :size="24" color="#10b981"><View /></el-icon>
        </div>
        <div class="metric-content">
          <span class="metric-label">总访问量</span>
          <strong class="metric-value">{{ statsData.totalViews.toLocaleString() }}</strong>
          <span class="metric-sub metric-trend positive">较上周 +18%</span>
        </div>
      </article>

      <article class="metric-card">
        <div class="metric-icon" style="background: rgba(245, 158, 11, 0.1)">
          <el-icon :size="24" color="#f59e0b"><TrendCharts /></el-icon>
        </div>
        <div class="metric-content">
          <span class="metric-label">收录页面</span>
          <strong class="metric-value">{{ statsData.totalCategories * 50 + statsData.totalTags * 20 }}</strong>
          <span class="metric-sub">分类 {{ statsData.totalCategories }} / 标签 {{ statsData.totalTags }}</span>
        </div>
      </article>

      <article class="metric-card">
        <div class="metric-icon" style="background: rgba(139, 92, 246, 0.1)">
          <el-icon :size="24" color="#8b5cf6"><Search /></el-icon>
        </div>
        <div class="metric-content">
          <span class="metric-label">AI 摘要</span>
          <strong class="metric-value">{{ statsData.aiSummaryRate }}%</strong>
          <span class="metric-sub metric-trend positive">覆盖率</span>
        </div>
      </article>
    </section>

    <section class="charts-grid">
      <article class="panel-card chart-card">
        <h2>访问趋势</h2>
        <div ref="chartRef" class="chart-container"></div>
      </article>

      <article class="panel-card chart-card source-chart">
        <h2>访问来源</h2>
        <div ref="sourceChartRef" class="chart-container"></div>
      </article>
    </section>

    <section class="panel-card">
      <div class="panel-head">
        <h2>热门文章</h2>
        <el-button text type="primary">查看全部</el-button>
      </div>
      <el-table :data="topArticles" stripe>
        <el-table-column prop="title" label="文章标题" min-width="300" />
        <el-table-column prop="views" label="浏览量" width="140" align="center">
          <template #default="{ row }">
            <span class="views-badge">{{ row.views.toLocaleString() }}</span>
          </template>
        </el-table-column>
      </el-table>
    </section>
  </div>
</template>

<style scoped>
.metric-card {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 24px;
}

.metric-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 56px;
  height: 56px;
  border-radius: 16px;
  flex-shrink: 0;
}

.metric-content {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.metric-sub {
  font-size: 13px;
  color: #6b7280;
}

.metric-trend.positive {
  color: #10b981;
}

.views-badge {
  padding: 4px 12px;
  background: #f0fdf4;
  color: #10b981;
  border-radius: 20px;
  font-size: 13px;
  font-weight: 500;
}

.charts-grid {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 20px;
}

.chart-card {
  min-height: 360px;
}

.chart-container {
  width: 100%;
  height: 280px;
  margin-top: 16px;
}

.panel-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.panel-head h2 {
  margin: 0;
  font-size: 16px;
}
</style>