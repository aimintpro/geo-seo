import { MockMethod } from 'vite-plugin-mock'
import type { SiteConfig, UpdateSiteConfigRequest } from '../types/config'
import type { Notice, CreateNoticeRequest } from '../types/notice'

const siteConfig: SiteConfig = {
  siteName: 'AI博客',
  siteDescription: '分享AI技术、机器学习、深度学习等前沿科技的博客平台',
  footerText: '© 2024 AI博客 · 用技术改变世界',
  icpNumber: '京ICP备XXXXXXXX号-1',
  socialLinks: {
    github: 'https://github.com/ai-blog',
    twitter: 'https://twitter.com/aiblog',
    weibo: 'https://weibo.com/aiblog',
    email: 'contact@aiblog.com'
  },
  created_at: '2024-01-01T00:00:00Z',
  updated_at: '2024-01-15T10:30:00Z'
}

const notices: Notice[] = [
  {
    id: 1,
    title: '网站全新改版上线',
    content: '我们已完成网站的全新改版，引入了更现代化的界面设计和更好的用户体验。',
    type: 'success',
    status: 'active',
    published_at: '2024-01-15T08:00:00Z',
    created_at: '2024-01-15T08:00:00Z',
    updated_at: '2024-01-15T08:00:00Z'
  },
  {
    id: 2,
    title: '关于AI内容创作的说明',
    content: '本站部分内容由AI辅助生成，我们致力于为读者提供高质量的技术内容。',
    type: 'info',
    status: 'active',
    published_at: '2024-01-10T10:00:00Z',
    created_at: '2024-01-10T10:00:00Z',
    updated_at: '2024-01-10T10:00:00Z'
  },
  {
    id: 3,
    title: '系统维护通知',
    content: '将于本周日凌晨2点至6点进行系统维护，届时网站可能暂时无法访问。',
    type: 'warning',
    status: 'inactive',
    published_at: '2024-01-08T12:00:00Z',
    created_at: '2024-01-08T12:00:00Z',
    updated_at: '2024-01-08T12:00:00Z'
  }
]

let noticeIdCounter = 4

export default [
  {
    url: '/api/v1/config',
    method: 'get',
    response: () => {
      return {
        code: 200,
        message: '获取站点配置成功',
        data: siteConfig
      }
    }
  },
  {
    url: '/api/v1/config',
    method: 'put',
    response: ({ body }: { body: UpdateSiteConfigRequest }) => {
      Object.assign(siteConfig, body, {
        updated_at: new Date().toISOString()
      })
      return {
        code: 200,
        message: '更新站点配置成功',
        data: siteConfig
      }
    }
  },
  {
    url: '/api/v1/notices',
    method: 'get',
    response: ({ query }: { query: { page?: string; page_size?: string; status?: string } }) => {
      const page = parseInt(query.page || '1')
      const pageSize = parseInt(query.page_size || '10')
      const status = query.status

      let filteredNotices = notices
      if (status) {
        filteredNotices = notices.filter(n => n.status === status)
      }

      const start = (page - 1) * pageSize
      const end = start + pageSize
      const items = filteredNotices.slice(start, end)

      return {
        code: 200,
        message: '获取公告列表成功',
        data: {
          items,
          total: filteredNotices.length,
          page,
          page_size: pageSize,
          total_pages: Math.ceil(filteredNotices.length / pageSize)
        }
      }
    }
  },
  {
    url: '/api/v1/notices',
    method: 'post',
    response: ({ body }: { body: CreateNoticeRequest }) => {
      const newNotice: Notice = {
        id: noticeIdCounter++,
        title: body.title,
        content: body.content,
        type: body.type || 'info',
        status: body.status || 'active',
        published_at: body.published_at || new Date().toISOString(),
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString()
      }
      notices.unshift(newNotice)

      return {
        code: 201,
        message: '创建公告成功',
        data: newNotice
      }
    }
  },
  {
    url: '/api/v1/notices/:id',
    method: 'delete',
    response: ({ params }: { params: { id: string } }) => {
      const id = parseInt(params.id)
      const index = notices.findIndex(n => n.id === id)

      if (index === -1) {
        return {
          code: 404,
          message: '公告不存在',
          data: null
        }
      }

      notices.splice(index, 1)
      return {
        code: 200,
        message: '删除公告成功',
        data: null
      }
    }
  }
] as MockMethod[]
