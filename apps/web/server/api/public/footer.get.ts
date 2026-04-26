export default defineEventHandler(async (event) => {
  return {
    code: 0,
    message: 'ok',
    data: getMockFooter()
  }
})

interface FooterLink {
  label: string
  to: string
}

interface FooterColumn {
  title: string
  links: FooterLink[]
}

interface SocialLinks {
  telegram?: string
  email?: string
  github?: string
  twitter?: string
}

interface FooterConfig {
  brandName: string
  brandDescription: string
  columns: FooterColumn[]
  socialLinks: SocialLinks
  copyright: string
  icpNumber: string
  policeNumber?: string
}

function getMockFooter(): FooterConfig {
  return {
    brandName: 'X导航',
    brandDescription: '面向SEO/GEO的内容平台脚手架\n精选优质工具导航，助力高效运营',
    columns: [
      { 
        title: 'X站源码', 
        links: [
          { label: '建站模板', to: '/category/source?type=template' },
          { label: 'CMS源码', to: '/category/source?type=cms' },
          { label: '采集程序', to: '/category/source?type=crawler' }
        ]
      },
      { 
        title: 'X站教程', 
        links: [
          { label: 'SEO教程', to: '/category/tutorial?topic=seo' },
          { label: '运营教程', to: '/category/tutorial?topic=ops' },
          { label: 'AI教程', to: '/category/tutorial?topic=ai' }
        ]
      },
      { 
        title: 'X站运营', 
        links: [
          { label: 'X导航', to: '/nav' },
          { label: '运营工具', to: '/category/operation' },
          { label: '专题列表', to: '/topic' }
        ]
      },
      { 
        title: '关于我们', 
        links: [
          { label: '关于我们', to: '/about' },
          { label: '联系方式', to: '/about' },
          { label: '隐私政策', to: '/about' }
        ]
      }
    ],
    socialLinks: {
      telegram: 'https://t.me/your_channel',
      email: 'contact@example.com'
    },
    copyright: '© 2026 AI Blog Platform. All rights reserved.',
    icpNumber: 'XXX-XXXXX'
  }
}
