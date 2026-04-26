import axios from 'axios';

const api = axios.create({
  baseURL: '/api/v1',
  timeout: 10000,
});

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

export const apiClient = {
  get: <T>(url: string, params?: any) => 
    api.get<T>(url, { params }).then(res => res.data),
  
  post: <T>(url: string, data?: any) => 
    api.post<T>(url, data).then(res => res.data),
  
  put: <T>(url: string, data?: any) => 
    api.put<T>(url, data).then(res => res.data),
  
  delete: <T>(url: string) => 
    api.delete<T>(url).then(res => res.data),
};

export const navApi = {
  getAll: () => apiClient.get('/admin/nav'),
  create: (data: any) => apiClient.post('/admin/nav', data),
  update: (id: number, data: any) => apiClient.put(`/admin/nav/${id}`, data),
  delete: (id: number) => apiClient.delete(`/admin/nav/${id}`),
  reorder: (items: any[]) => apiClient.put('/admin/nav/reorder', { items }),
};

export const footerApi = {
  get: () => apiClient.get('/admin/footer'),
  update: (data: any) => apiClient.put('/admin/footer', data),
  getColumns: () => apiClient.get('/admin/footer/columns'),
  createColumn: (data: any) => apiClient.post('/admin/footer/columns', data),
  updateColumn: (id: number, data: any) => apiClient.put(`/admin/footer/columns/${id}`, data),
  deleteColumn: (id: number) => apiClient.delete(`/admin/footer/columns/${id}`),
};

export const articleApi = {
  getAll: (params?: any) => apiClient.get('/admin/articles', params),
  getById: (id: number) => apiClient.get(`/admin/articles/${id}`),
  create: (data: any) => apiClient.post('/admin/articles', data),
  update: (id: number, data: any) => apiClient.put(`/admin/articles/${id}`, data),
  delete: (id: number) => apiClient.delete(`/admin/articles/${id}`),
  publish: (id: number) => apiClient.post(`/admin/articles/${id}/publish`, {}),
  unpublish: (id: number) => apiClient.post(`/admin/articles/${id}/unpublish`, {}),
};

export const categoryApi = {
  getAll: () => apiClient.get('/admin/categories'),
  create: (data: any) => apiClient.post('/admin/categories', data),
  update: (id: number, data: any) => apiClient.put(`/admin/categories/${id}`, data),
  delete: (id: number) => apiClient.delete(`/admin/categories/${id}`),
};

export const tagApi = {
  getAll: () => apiClient.get('/admin/tags'),
  create: (data: any) => apiClient.post('/admin/tags', data),
  update: (id: number, data: any) => apiClient.put(`/admin/tags/${id}`, data),
  delete: (id: number) => apiClient.delete(`/admin/tags/${id}`),
};

export const userApi = {
  getAll: () => apiClient.get('/admin/users'),
  create: (data: any) => apiClient.post('/admin/users', data),
  update: (id: number, data: any) => apiClient.put(`/admin/users/${id}`, data),
  delete: (id: number) => apiClient.delete(`/admin/users/${id}`),
};

export default apiClient;
