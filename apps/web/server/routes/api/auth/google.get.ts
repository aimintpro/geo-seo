export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  
  const state = Buffer.from(JSON.stringify({
    timestamp: Date.now(),
    type: 'google'
  })).toString('base64')
  
  const redirectUri = `${config.public.siteUrl}/login?provider=google`
  
  const googleAuthUrl = new URL('https://accounts.google.com/o/oauth2/v2/auth')
  googleAuthUrl.searchParams.set('client_id', config.public.googleClientId)
  googleAuthUrl.searchParams.set('redirect_uri', redirectUri)
  googleAuthUrl.searchParams.set('response_type', 'code')
  googleAuthUrl.searchParams.set('scope', 'openid email profile')
  googleAuthUrl.searchParams.set('state', state)
  googleAuthUrl.searchParams.set('access_type', 'online')
  googleAuthUrl.searchParams.set('prompt', 'select_account')
  
  return sendRedirect(event, googleAuthUrl.toString())
})