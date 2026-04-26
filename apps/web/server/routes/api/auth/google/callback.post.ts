export default defineEventHandler(async (event) => {
  const body = await readBody(event)
  const { code, state } = body
  
  if (!code) {
    throw createError({
      statusCode: 400,
      message: 'Missing authorization code'
    })
  }
  
  const config = useRuntimeConfig()
  const redirectUri = `${config.public.siteUrl}/login?provider=google`
  
  try {
    const tokenResponse = await $fetch<{
      access_token: string
      id_token: string
      expires_in: number
      token_type: string
      refresh_token?: string
    }>('https://oauth2.googleapis.com/token', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/x-www-form-urlencoded'
      },
      body: new URLSearchParams({
        code,
        client_id: config.public.googleClientId,
        client_secret: config.public.googleClientSecret,
        redirect_uri: redirectUri,
        grant_type: 'authorization_code'
      })
    })
    
    const userInfoResponse = await $fetch<{
      sub: string
      email: string
      name: string
      picture?: string
    }>('https://www.googleapis.com/oauth2/v2/userinfo', {
      headers: {
        Authorization: `Bearer ${tokenResponse.access_token}`
      }
    })
    
    const user = {
      id: parseInt(userInfoResponse.sub),
      username: userInfoResponse.email.split('@')[0],
      email: userInfoResponse.email,
      role: 'user',
      avatar: userInfoResponse.picture
    }
    
    return {
      code: 200,
      message: '登录成功',
      data: {
        access_token: tokenResponse.access_token,
        refresh_token: tokenResponse.refresh_token,
        user
      }
    }
  } catch (error: any) {
    throw createError({
      statusCode: 401,
      message: error.message || 'Google OAuth 登录失败'
    })
  }
})