export default defineNuxtRouteMiddleware((to) => {
  const token = process.client ? localStorage.getItem('access_token') : null
  
  if (!token && process.client) {
    return navigateTo('/login')
  }
})