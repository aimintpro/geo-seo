export default defineEventHandler(async (event) => {
  return {
    code: 0,
    message: 'ok',
    data: getMockNav()
  }
})

interface NavItem {
  id: number
  label: string
  to: string
  icon?: string
  children?: NavItem[]
  order: number
  status: 'active' | 'inactive'
}

function getMockNav(): NavItem[] {
  return [
    { id: 1, label: '首页', to: '/', order: 1, status: 'active' },
    { 
      id: 2, 
      label: 'X导航', 
      to: '/nav', 
      order: 2, 
      status: 'active',
      children: [
        { id: 21, label: '运营工具', to: '/nav?cat=operation', order: 1, status: 'active' },
        { id: 22, label: 'AI黑科技', to: '/nav?cat=ai', order: 2, status: 'active' },
        { id: 23, label: '高手都在用', to: '/nav?cat=master', order: 3, status: 'active' },
        { id: 24, label: '选品分析', to: '/nav?cat=select', order: 4, status: 'active' },
        { id: 25, label: '广告优化', to: '/nav?cat=ad', order: 5, status: 'active' }
      ]
    },
    { id: 3, label: 'X站源码', to: '/category/source', order: 3, status: 'active' },
    { id: 4, label: 'X站教程', to: '/category/tutorial', order: 4, status: 'active' },
    { id: 5, label: 'X站运营', to: '/category/operation', order: 5, status: 'active' },
    { id: 6, label: '专题列表', to: '/topic', order: 6, status: 'active' },
    { id: 7, label: '关于我们', to: '/about', order: 7, status: 'active' }
  ]
}
