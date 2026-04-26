const API_BASE_URL = import.meta.env.PUBLIC_API_URL || 'http://localhost:8080/api/v1';

interface ApiResponse<T> {
  code: number;
  message: string;
  data?: T;
  meta?: {
    page: number;
    page_size: number;
    total: number;
    total_pages: number;
  };
}

async function fetchApi<T>(
  endpoint: string,
  options: RequestInit = {}
): Promise<T> {
  const url = `${API_BASE_URL}${endpoint}`;
  
  const headers: HeadersInit = {
    'Content-Type': 'application/json',
    ...options.headers,
  };
  
  const token = typeof window !== 'undefined' 
    ? localStorage.getItem('token') 
    : null;
  
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }
  
  try {
    const response = await fetch(url, {
      ...options,
      headers,
    });
    
    if (!response.ok) {
      throw new Error(`API Error: ${response.status}`);
    }
    
    const data: ApiResponse<T> = await response.json();
    
    if (data.code !== 200 && data.code !== 201) {
      throw new Error(data.message || 'API Error');
    }
    
    return data.data as T;
  } catch (error) {
    console.error('API Error:', error);
    throw error;
  }
}

export const api = {
  get: <T>(endpoint: string) => fetchApi<T>(endpoint),
  
  post: <T>(endpoint: string, body: any) => 
    fetchApi<T>(endpoint, { method: 'POST', body: JSON.stringify(body) }),
  
  put: <T>(endpoint: string, body: any) => 
    fetchApi<T>(endpoint, { method: 'PUT', body: JSON.stringify(body) }),
  
  delete: <T>(endpoint: string) => 
    fetchApi<T>(endpoint, { method: 'DELETE' }),
};

export const publicApi = {
  getNav: () => api.get('/public/nav'),
  getFooter: () => api.get('/public/footer'),
  getArticles: (params?: { page?: number; page_size?: number; category_id?: number; tag_id?: number; keyword?: string }) => {
    const searchParams = new URLSearchParams();
    if (params?.page) searchParams.set('page', params.page.toString());
    if (params?.page_size) searchParams.set('page_size', params.page_size.toString());
    if (params?.category_id) searchParams.set('category_id', params.category_id.toString());
    if (params?.tag_id) searchParams.set('tag_id', params.tag_id.toString());
    if (params?.keyword) searchParams.set('keyword', params.keyword);
    
    const query = searchParams.toString();
    return api.get(`/public/articles${query ? `?${query}` : ''}`);
  },
  getArticle: (slug: string) => api.get(`/public/articles/${slug}`),
  getCategories: () => api.get('/public/categories'),
  getCategory: (slug: string) => api.get(`/public/categories/${slug}`),
  getTags: () => api.get('/public/tags'),
  getTag: (slug: string) => api.get(`/public/tags/${slug}`),
  getNavTypes: () => api.get('/public/nav-types'),
};

export const authApi = {
  login: (username: string, password: string) => 
    api.post('/auth/login', { username, password }),
  logout: () => api.post('/auth/logout', {}),
};

export const adminApi = {
  getArticles: (params?: any) => {
    const searchParams = new URLSearchParams();
    if (params?.page) searchParams.set('page', params.page.toString());
    if (params?.page_size) searchParams.set('page_size', params.page_size.toString());
    if (params?.status) searchParams.set('status', params.status);
    
    const query = searchParams.toString();
    return api.get(`/admin/articles${query ? `?${query}` : ''}`);
  },
  createArticle: (data: any) => api.post('/admin/articles', data),
  updateArticle: (id: number, data: any) => api.put(`/admin/articles/${id}`, data),
  deleteArticle: (id: number) => api.delete(`/admin/articles/${id}`),
  publishArticle: (id: number) => api.post(`/admin/articles/${id}/publish`, {}),
  unpublishArticle: (id: number) => api.post(`/admin/articles/${id}/unpublish`, {}),
  
  getCategories: () => api.get('/admin/categories'),
  createCategory: (data: any) => api.post('/admin/categories', data),
  updateCategory: (id: number, data: any) => api.put(`/admin/categories/${id}`, data),
  deleteCategory: (id: number) => api.delete(`/admin/categories/${id}`),
  
  getNav: () => api.get('/admin/nav'),
  createNav: (data: any) => api.post('/admin/nav', data),
  updateNav: (id: number, data: any) => api.put(`/admin/nav/${id}`, data),
  deleteNav: (id: number) => api.delete(`/admin/nav/${id}`),
  reorderNav: (items: any[]) => api.put('/admin/nav/reorder', { items }),
  
  getFooter: () => api.get('/admin/footer'),
  updateFooter: (data: any) => api.put('/admin/footer', data),
  
  getUsers: () => api.get('/admin/users'),
  createUser: (data: any) => api.post('/admin/users', data),
  updateUser: (id: number, data: any) => api.put(`/admin/users/${id}`, data),
  deleteUser: (id: number) => api.delete(`/admin/users/${id}`),
};
