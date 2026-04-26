export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  
  const botUsername = config.public.telegramBotUsername || 'YourTelegramBot'
  
  const returnUrl = `${config.public.siteUrl}/login?provider=telegram`
  
  const telegramAuthUrl = `https://t.me/${botUsername}?start=${Buffer.from(`auth_${Date.now()}`).toString('base64url')}`
  
  return sendRedirect(event, telegramAuthUrl)
})