import { Category } from './types'

let categories: Category[] = [
  {
    id: 1,
    name: 'AI技术',
    slug: 'ai-tech',
    description: '人工智能、机器学习、深度学习相关技术文章',
    cover: 'https://picsum.photos/800/400?random=1',
    gradient: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
    tags: ['AI', '机器学习', '深度学习'],
    views: 12580,
    articleCount: 28,
    created_at: '2024-01-15T08:00:00Z',
    updated_at: '2024-03-10T14:30:00Z'
  },
  {
    id: 2,
    name: '前端开发',
    slug: 'frontend',
    description: 'Vue、React、Webpack等前端技术栈相关文章',
    cover: 'https://picsum.photos/800/400?random=2',
    gradient: 'linear-gradient(135deg, #f093fb 0%, #f5576c 100%)',
    tags: ['Vue', 'React', 'TypeScript'],
    views: 8432,
    articleCount: 45,
    created_at: '2024-02-01T09:00:00Z',
    updated_at: '2024-03-15T10:20:00Z'
  },
  {
    id: 3,
    name: '后端开发',
    slug: 'backend',
    description: 'Node.js、Python、Go等后端技术文章',
    cover: 'https://picsum.photos/800/400?random=3',
    gradient: 'linear-gradient(135deg, #4facfe 0%, #00f2fe 100%)',
    tags: ['Node.js', 'Python', 'Go'],
    views: 9876,
    articleCount: 32,
    created_at: '2024-02-10T10:00:00Z',
    updated_at: '2024-03-12T16:45:00Z'
  },
  {
    id: 4,
    name: 'DevOps实践',
    slug: 'devops',
    description: 'Docker、Kubernetes、CI/CD等技术实践',
    cover: 'https://picsum.photos/800/400?random=4',
    gradient: 'linear-gradient(135deg, #43e97b 0%, #38f9d7 100%)',
    tags: ['Docker', 'Kubernetes', 'CI/CD'],
    views: 6543,
    articleCount: 18,
    created_at: '2024-02-20T11:00:00Z',
    updated_at: '2024-03-08T09:15:00Z'
  },
  {
    id: 5,
    name: '产品设计',
    slug: 'product-design',
    description: 'UI/UX设计、产品思维相关讨论',
    cover: 'https://picsum.photos/800/400?random=5',
    gradient: 'linear-gradient(135deg, #fa709a 0%, #fee140 100%)',
    tags: ['UI', 'UX', '产品思维'],
    views: 4321,
    articleCount: 15,
    created_at: '2024-03-01T12:00:00Z',
    updated_at: '2024-03-05T14:00:00Z'
  }
]

let nextId = 6

export function getCategories(): Category[] {
  return categories
}

export function getCategoryById(id: number): Category | undefined {
  return categories.find(c => c.id === id)
}

export function getCategoryBySlug(slug: string): Category | undefined {
  return categories.find(c => c.slug === slug)
}

export function createCategory(data: Omit<Category, 'id' | 'created_at' | 'updated_at'>): Category {
  const now = new Date().toISOString()
  const newCategory: Category = {
    ...data,
    id: nextId++,
    created_at: now,
    updated_at: now
  }
  categories.push(newCategory)
  return newCategory
}

export function updateCategory(id: number, data: Partial<Category>): Category | undefined {
  const index = categories.findIndex(c => c.id === id)
  if (index === -1) return undefined
  
  categories[index] = {
    ...categories[index],
    ...data,
    id,
    updated_at: new Date().toISOString()
  }
  return categories[index]
}

export function deleteCategory(id: number): boolean {
  const index = categories.findIndex(c => c.id === id)
  if (index === -1) return false
  
  categories.splice(index, 1)
  return true
}
