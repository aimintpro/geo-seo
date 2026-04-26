import { MockMethod } from 'vite-plugin-mock'
import {
  getCategories,
  getCategoryById,
  getCategoryBySlug,
  createCategory,
  updateCategory,
  deleteCategory
} from './data'
import type { CreateCategoryRequest, UpdateCategoryRequest, ApiResponse } from './types'

export default [
  {
    url: '/api/v1/categories',
    method: 'get',
    response: (): ApiResponse => {
      const categories = getCategories()
      return {
        code: 200,
        message: '获取专题列表成功',
        data: categories
      }
    }
  },
  {
    url: '/api/v1/categories/:id',
    method: 'get',
    response: (options): ApiResponse => {
      const id = Number(options.query?.id || options.params?.id)
      const category = getCategoryById(id)
      
      if (!category) {
        return {
          code: 404,
          message: '专题不存在'
        }
      }
      
      return {
        code: 200,
        message: '获取专题详情成功',
        data: category
      }
    }
  },
  {
    url: '/api/v1/categories',
    method: 'post',
    response: (options): ApiResponse => {
      const body = options.body as CreateCategoryRequest
      
      if (!body.name || !body.slug) {
        return {
          code: 400,
          message: '专题名称和slug不能为空'
        }
      }
      
      const existingCategory = getCategoryBySlug(body.slug)
      if (existingCategory) {
        return {
          code: 409,
          message: '该slug已存在'
        }
      }
      
      const category = createCategory({
        name: body.name,
        slug: body.slug,
        description: body.description || '',
        cover: body.cover || '',
        gradient: body.gradient || '',
        tags: body.tags || [],
        views: 0,
        articleCount: 0
      })
      
      return {
        code: 201,
        message: '创建专题成功',
        data: category
      }
    }
  },
  {
    url: '/api/v1/categories/:id',
    method: 'put',
    response: (options): ApiResponse => {
      const id = Number(options.query?.id || options.params?.id || (options.body as any)?.id)
      const body = options.body as UpdateCategoryRequest
      
      if (!id) {
        return {
          code: 400,
          message: '专题ID不能为空'
        }
      }
      
      const existingCategory = getCategoryById(id)
      if (!existingCategory) {
        return {
          code: 404,
          message: '专题不存在'
        }
      }
      
      if (body.slug && body.slug !== existingCategory.slug) {
        const slugExists = getCategoryBySlug(body.slug)
        if (slugExists) {
          return {
            code: 409,
            message: '该slug已存在'
          }
        }
      }
      
      const updated = updateCategory(id, body)
      
      return {
        code: 200,
        message: '更新专题成功',
        data: updated
      }
    }
  },
  {
    url: '/api/v1/categories/:id',
    method: 'delete',
    response: (options): ApiResponse => {
      const id = Number(options.query?.id || options.params?.id)
      
      if (!id) {
        return {
          code: 400,
          message: '专题ID不能为空'
        }
      }
      
      const success = deleteCategory(id)
      
      if (!success) {
        return {
          code: 404,
          message: '专题不存在'
        }
      }
      
      return {
        code: 200,
        message: '删除专题成功'
      }
    }
  }
] as MockMethod[]
