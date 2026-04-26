<script setup lang="ts">
import { useSeoMeta, useRoute, watch } from '#imports'

useSeoMeta({
  title: 'X导航 - 精选工具导航',
  description: '精选优质工具导航，帮助跨境卖家高效运营'
})

const route = useRoute()
const router = useRouter()

type NavCategory = {
  id: string
  name: string
  icon: string
  description: string
  tools: Array<{
    name: string
    description: string
    url: string
    badge?: string
    color: string
  }>
}

const categories: NavCategory[] = [
  {
    id: 'operation',
    name: '运营工具',
    icon: '🛠️',
    description: '综合运营、店铺管理、ERP系统',
    tools: [
      { name: '领星ERP', description: '市占率第一，运营/财务/广告全覆盖，免费用', url: '#', badge: '推荐', color: '#f35334' },
      { name: '赛狐ERP', description: '免费即用，用户增速行业第一，全场景/多平台', url: '#', badge: '免费', color: '#10b981' },
      { name: '万里牛ERP', description: '一站式对接全球电商平台，助力商家"一盘货，通全球"', url: '#', color: '#8b5cf6' },
      { name: '积加ERP', description: '跨境精品卖家优选，96%卖家用了都说好', url: '#', color: '#06b6d4' },
      { name: '客优云ERP', description: '30万卖家的信赖，全流程、模块化管理ERP', url: '#', color: '#f59e0b' },
      { name: '蓝鲸ERP', description: '亚马逊必备数据决策ERP，销售/广告/库存分析', url: '#', color: '#ec4899' },
      { name: 'SellerLegend', description: '综合运营工具，看到有挺多大卖在默默推荐', url: '#', badge: '热门', color: '#f35334' }
    ]
  },
  {
    id: 'ai',
    name: 'AI黑科技',
    icon: '🤖',
    description: '人工智能工具、自动化运营、智能选品',
    tools: [
      { name: '蓝鲸小智', description: '智能运营机器人，领先的AI广告优化师，免费使用！', url: '#', badge: 'AI', color: '#f59e0b' },
      { name: 'SeakerAI选品', description: 'AI选品&运营，每日推荐爆款，AI市场/竞品透析', url: '#', badge: 'AI', color: '#8b5cf6' },
      { name: 'Shulex VOC', description: '免费ChatGPT亚马逊工具:评论分析/listing优化/QA分析', url: '#', color: '#06b6d4' },
      { name: '睿观AI查侵权', description: 'AI查侵权免费体验！商标/专利/版权/禁限售…通通能查！', url: '#', badge: '免费', color: '#10b981' },
      { name: '亚马逊AI广告', description: '无押金0套路，ACoS轻松降，AI广告一键托管！', url: '#', badge: '推荐', color: '#f35334' },
      { name: '数字酋长', description: '选品永久免费，ERP免费试用，AI极速铺货', url: '#', badge: '免费', color: '#10b981' }
    ]
  },
  {
    id: 'master',
    name: '高手都在用',
    icon: '💎',
    description: '资深卖家必备、高效运营利器',
    tools: [
      { name: '紫鸟浏览器', description: '跨境卖家必备，777w卖家都在用，助你安全高效运营店铺', url: '#', badge: '必备', color: '#8b5cf6' },
      { name: 'Helium 10', description: '综合运营工具，数据分析调研，近期大火的一款软件', url: '#', badge: '热门', color: '#f35334' },
      { name: '卖家精灵', description: '大数据选品&运营，市场分析&竞品调研，口碑极好', url: '#', badge: '热门', color: '#ec4899' },
      { name: 'Viral Launch', description: '专业的综合运营工具，为卖家提供SEO关键词优化', url: '#', color: '#06b6d4' },
      { name: '极目数据', description: '聚焦盈利的选品&运营，产品挖掘/点击转化率/竞品分析', url: '#', color: '#10b981' },
      { name: '跨境BI', description: '自定义销售/广告/库存数据报表，自动利润核算', url: '#', color: '#f59e0b' }
    ]
  },
  {
    id: 'select',
    name: '选品分析',
    icon: '📊',
    description: '大数据选品、市场分析、竞品调研',
    tools: [
      { name: '卖家精灵', description: '大数据选品&运营，市场分析&竞品调研，口碑极好', url: '#', badge: '热门', color: '#ec4899' },
      { name: '数字酋长', description: '选品永久免费，ERP免费试用，AI极速铺货', url: '#', badge: '免费', color: '#10b981' },
      { name: '极目数据', description: '聚焦盈利的选品&运营，产品挖掘/点击转化率/竞品分析', url: '#', color: '#06b6d4' },
      { name: '飞鱼数据参谋', description: '亚马逊ABA数据分析，新市场/蓝海市场挖掘', url: '#', badge: '新', color: '#8b5cf6' },
      { name: '数派', description: 'ABA热搜词选品/BSR前1万产品/销量预估/流量分析', url: '#', color: '#f59e0b' },
      { name: '西柚找词', description: '精准查关键词/小时排名/广告架构/销量/促销', url: '#', color: '#ec4899' },
      { name: 'Shulex VOC', description: '免费ChatGPT亚马逊工具:评论分析/listing优化/QA分析', url: '#', color: '#06b6d4' }
    ]
  },
  {
    id: 'ad',
    name: '广告优化',
    icon: '📢',
    description: 'PPC广告优化、关键词管理、投放分析',
    tools: [
      { name: 'PPCScope', description: 'PPC广告优化管理工具', url: '#', color: '#f35334' },
      { name: 'Helium 10', description: '综合运营工具，数据分析调研，近期大火的一款软件', url: '#', badge: '热门', color: '#8b5cf6' },
      { name: 'SellerApp', description: '卖家产品开发及优化工具，也可以帮助优化PPC的广告', url: '#', color: '#06b6d4' },
      { name: 'Viral Launch', description: '专业的综合运营工具，为卖家提供SEO关键词优化', url: '#', color: '#10b981' },
      { name: 'Ignite', description: 'PPC广告优化管理工具', url: '#', color: '#f59e0b' },
      { name: 'Prestozon', description: 'PPC广告优化管理工具', url: '#', color: '#ec4899' },
      { name: 'PPC Entourage', description: 'PPC广告优化管理工具', url: '#', color: '#06b6d4' }
    ]
  },
  {
    id: 'traffic',
    name: '站外引流',
    icon: '🌐',
    description: '红人营销、社交引流、流量获取',
    tools: [
      { name: '紫鸟浏览器', description: '跨境卖家必备，777w卖家都在用，助你安全高效运营店铺', url: '#', badge: '必备', color: '#8b5cf6' },
      { name: 'AMZ红人引流', description: '站外流量直通车，1.3亿海外红人资源智能建联神器', url: '#', color: '#f35334' },
      { name: '蜗牛海拍', description: '亚马逊影响者视频、海外买家秀视频 / 29.9美金全场一口价', url: '#', color: '#06b6d4' },
      { name: 'SeakerAI选品', description: 'AI选品&运营，每日推荐爆款，AI市场/竞品透析', url: '#', badge: 'AI', color: '#f59e0b' }
    ]
  },
  {
    id: 'data',
    name: '数据服务',
    icon: '📈',
    description: '数据报告、利润计算、财务分析',
    tools: [
      { name: '跨境BI', description: '自定义销售/广告/库存数据报表，自动利润核算', url: '#', color: '#06b6d4' },
      { name: 'HelloProfit', description: '数据报表软件，直观展现进销存数据，数据图形化', url: '#', color: '#10b981' },
      { name: 'Quantify', description: '全面的利润和库存报告，一目了然地看到您的利润率', url: '#', color: '#8b5cf6' },
      { name: 'Fetcher', description: '卖家利润计算软件，图表显示你的销售/成本/利润', url: '#', color: '#ec4899' },
      { name: 'Cashcowpro', description: 'AMZTRACKER 旗下店铺管理软件，店铺财务数据，广告分析', url: '#', color: '#f59e0b' }
    ]
  },
  {
    id: 'intellectual',
    name: '侵权风险',
    icon: '⚖️',
    description: '商标专利、版权查询、风险检测',
    tools: [
      { name: '睿观AI查侵权', description: 'AI查侵权免费体验！商标/专利/版权/禁限售…通通能查！', url: '#', badge: '免费', color: '#10b981' },
      { name: '卓境', description: '专注查专利，一键检索全球IP风险，独家AI洞察+专家复核结果', url: '#', color: '#06b6d4' }
    ]
  },
  {
    id: 'other',
    name: '其他工具',
    icon: '🔧',
    description: '防关联、跟卖监控、效率插件',
    tools: [
      { name: '宝莲云', description: '防关联VPS，纯净IP，系统级别的防护，360°保卫卖家的账号安全！', url: '#', color: '#ec4899' },
      { name: '沃尔玛ERP-酋长', description: '免费选品,采集搬家,铺货刊登,抢购物车,打单,WFS,广告分析', url: '#', color: '#06b6d4' },
      { name: 'BQool', description: '比酷尔自动邀评/信息管理/防跟卖/选爆款', url: '#', color: '#8b5cf6' },
      { name: '蓝鲸小智', description: '智能运营机器人，领先的AI广告优化师，免费使用！', url: '#', badge: 'AI', color: '#f59e0b' },
      { name: 'tool4seller', description: '超6年经典运营工具，有免费版，APP，AI功能好用', url: '#', color: '#ec4899' }
    ]
  }
]

const activeCategory = ref(route.query.cat as string || 'operation')

const searchQuery = ref('')

watch(activeCategory, (newCat) => {
  router.replace({ query: { cat: newCat } })
})

watch(() => route.query.cat, (newCat) => {
  if (newCat && categories.some(c => c.id === newCat)) {
    activeCategory.value = newCat as string
  }
})

const filteredCategories = computed(() => {
  if (!searchQuery.value.trim()) {
    return categories
  }
  const query = searchQuery.value.toLowerCase()
  return categories.map(cat => ({
    ...cat,
    tools: cat.tools.filter(tool =>
      tool.name.toLowerCase().includes(query) ||
      tool.description.toLowerCase().includes(query)
    )
  })).filter(cat => cat.tools.length > 0)
})
</script>

<template>
  <div class="nav-page">
    <section class="nav-hero">
      <div class="hero-content">
        <h1>X导航</h1>
        <p>精选优质工具导航，助力高效运营</p>
        <div class="search-box">
          <span class="search-icon">🔍</span>
          <input v-model="searchQuery" type="text" placeholder="搜索工具..." />
        </div>
      </div>
    </section>

    <div class="nav-content">
      <aside class="nav-sidebar">
        <nav class="category-nav">
          <button
            v-for="cat in filteredCategories"
            :key="cat.id"
            class="category-btn"
            :class="{ active: activeCategory === cat.id }"
            @click="activeCategory = cat.id"
          >
            <span class="cat-icon">{{ cat.icon }}</span>
            <span class="cat-name">{{ cat.name }}</span>
          </button>
        </nav>
      </aside>

      <main class="nav-main">
        <div
          v-for="cat in filteredCategories"
          :key="cat.id"
          class="category-section"
          :class="{ active: activeCategory === cat.id }"
        >
          <div class="section-header">
            <span class="section-icon">{{ cat.icon }}</span>
            <div class="section-title">
              <h2>{{ cat.name }}</h2>
              <p>{{ cat.description }}</p>
            </div>
          </div>

          <div class="tools-grid">
            <a
              v-for="(tool, index) in cat.tools"
              :key="index"
              :href="tool.url"
              class="tool-card"
              target="_blank"
              rel="noopener noreferrer"
            >
              <div class="tool-header">
                <div class="tool-logo" :style="{ background: tool.color }">
                  {{ tool.name.charAt(0) }}
                </div>
                <div class="tool-info">
                  <h3>{{ tool.name }}</h3>
                  <span v-if="tool.badge" class="tool-badge" :class="tool.badge">
                    {{ tool.badge }}
                  </span>
                </div>
              </div>
              <p class="tool-desc">{{ tool.description }}</p>
              <div class="tool-action">
                <span class="visit-btn">访问</span>
                <span class="arrow">→</span>
              </div>
            </a>
          </div>
        </div>
      </main>
    </div>
  </div>
</template>

<style scoped>
.nav-page {
  min-height: 100vh;
  background: linear-gradient(180deg, #fbfbfd 0%, #f5f7fb 100%);
}

.nav-hero {
  padding: 60px 24px;
  text-align: center;
  background: linear-gradient(135deg, #ff7a18 0%, #f35334 100%);
  color: white;
  box-shadow: 0 12px 40px rgba(255, 122, 24, 0.15);
}

.hero-content h1 {
  font-size: 48px;
  color: white;
  margin: 0 0 12px;
}

.hero-content p {
  font-size: 20px;
  color: rgba(255, 255, 255, 0.9);
  margin: 0 0 32px;
}

.search-box {
  max-width: 500px;
  margin: 0 auto;
  display: flex;
  align-items: center;
  background: white;
  border-radius: 50px;
  padding: 12px 24px;
  box-shadow: 0 8px 32px rgba(15, 23, 42, 0.1);
}

.search-icon {
  margin-right: 12px;
  font-size: 20px;
}

.search-box input {
  flex: 1;
  border: none;
  outline: none;
  font-size: 16px;
  background: transparent;
}

.nav-content {
  display: flex;
  max-width: 1400px;
  margin: 0 auto;
  padding: 32px 24px;
  gap: 32px;
}

.nav-sidebar {
  width: 240px;
  flex-shrink: 0;
}

.category-nav {
  position: sticky;
  top: 32px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.category-btn {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 14px 20px;
  border: 1px solid rgba(229, 231, 235, 0.8);
  background: white;
  border-radius: 12px;
  color: #4b5563;
  cursor: pointer;
  transition: all 0.2s ease;
  font-size: 15px;
  box-shadow: 0 2px 8px rgba(15, 23, 42, 0.06);
}

.category-btn:hover {
  background: #fff8ef;
  border-color: #fed7aa;
  color: #f35334;
}

.category-btn.active {
  background: linear-gradient(135deg, #ff7a18 0%, #f35334 100%);
  color: white;
  font-weight: 600;
  box-shadow: 0 4px 16px rgba(255, 122, 24, 0.3);
  border-color: transparent;
}

.cat-icon {
  font-size: 20px;
}

.nav-main {
  flex: 1;
}

.category-section {
  display: none;
  animation: fadeIn 0.3s ease;
}

.category-section.active {
  display: block;
}

@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.section-header {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 24px;
  padding: 24px;
  background: white;
  border-radius: 24px;
  box-shadow: 0 12px 40px rgba(15, 23, 42, 0.06);
  border: 1px solid rgba(229, 231, 235, 0.9);
}

.section-icon {
  font-size: 40px;
}

.section-title h2 {
  margin: 0 0 4px;
  font-size: 24px;
  color: #1f2937;
}

.section-title p {
  margin: 0;
  color: #6b7280;
  font-size: 14px;
}

.tools-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 20px;
}

.tool-card {
  background: white;
  border-radius: 24px;
  padding: 20px;
  text-decoration: none;
  color: inherit;
  transition: all 0.2s ease;
  box-shadow: 0 12px 40px rgba(15, 23, 42, 0.06);
  border: 1px solid rgba(229, 231, 235, 0.9);
}

.tool-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 20px 50px rgba(15, 23, 42, 0.1);
  border-color: #fed7aa;
}

.tool-header {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-bottom: 12px;
}

.tool-logo {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  font-size: 20px;
  font-weight: 700;
}

.tool-info {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 8px;
}

.tool-info h3 {
  margin: 0;
  font-size: 17px;
  color: #1f2937;
}

.tool-badge {
  padding: 3px 10px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 700;
  color: white;
}

.tool-badge.热门 {
  background: linear-gradient(135deg, #FF6B6B 0%, #ee5a5a 100%);
}

.tool-badge.推荐 {
  background: linear-gradient(135deg, #ff7a18 0%, #f35334 100%);
}

.tool-badge.免费 {
  background: linear-gradient(135deg, #10b981 0%, #059669 100%);
}

.tool-badge.新 {
  background: linear-gradient(135deg, #8b5cf6 0%, #7c3aed 100%);
}

.tool-badge.必备 {
  background: linear-gradient(135deg, #06b6d4 0%, #0891b2 100%);
}

.tool-badge.AI {
  background: linear-gradient(135deg, #f59e0b 0%, #d97706 100%);
}

.tool-desc {
  margin: 0 0 16px;
  font-size: 14px;
  color: #6b7280;
  line-height: 1.5;
}

.tool-action {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.visit-btn {
  padding: 8px 20px;
  background: linear-gradient(135deg, #ff7a18 0%, #f35334 100%);
  color: white;
  border-radius: 12px;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.2s ease;
}

.tool-card:hover .visit-btn {
  transform: scale(1.05);
  box-shadow: 0 4px 12px rgba(255, 122, 24, 0.3);
}

.arrow {
  color: #f35334;
  font-size: 18px;
  transition: transform 0.3s;
}

.tool-card:hover .arrow {
  transform: translateX(4px);
}

@media (max-width: 900px) {
  .nav-content {
    flex-direction: column;
  }

  .nav-sidebar {
    width: 100%;
  }

  .category-nav {
    position: static;
    flex-direction: row;
    flex-wrap: wrap;
    gap: 8px;
  }

  .category-btn {
    flex: 1;
    min-width: 120px;
    justify-content: center;
  }
}

@media (max-width: 600px) {
  .hero-content h1 {
    font-size: 36px;
  }

  .tools-grid {
    grid-template-columns: 1fr;
  }
}
</style>