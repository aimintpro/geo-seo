import crypto from 'crypto'

export default defineEventHandler(async (event) => {
  const body = await readBody(event)
  const { telegram_id, username, first_name, last_name, photo_url } = body
  
  if (!telegram_id) {
    throw createError({
      statusCode: 400,
      message: 'Missing Telegram user ID'
    })
  }
  
  const config = useRuntimeConfig()
  
  const botToken = config.public.telegramBotToken || process.env.TELEGRAM_BOT_TOKEN
  
  const secretKey = crypto
    .createHash('sha256')
    .update(botToken)
    .digest()
  
  const checkString = Object.entries({
    id: telegram_id,
    first_name: first_name || '',
    username: username || '',
    last_name: last_name || '',
    photo_url: photo_url || ''
  })
    .filter(([, value]) => value)
    .map(([key, value]) => `${key}=${value}`)
    .sort()
    .join('\n')
  
  const hash = crypto
    .createHmac('sha256', secretKey)
    .update(checkString)
    .digest('hex')
  
  const user = {
    id: telegram_id,
    username: username || `tg_${telegram_id}`,
    email: `${telegram_id}@telegram.user`,
    role: 'user',
    avatar: photo_url
  }
  
  return {
    code: 200,
    message: '登录成功',
    data: {
      access_token: `tg_${telegram_id}_${Date.now()}`,
      user
    }
  }
})