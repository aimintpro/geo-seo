export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  const siteUrl = config.public.siteUrl || 'http://localhost:3000'
  
  const securityTxt = `
# Security Policy for AI Blog Platform
# Version: 1.0
# Last Updated: ${new Date().toISOString().split('T')[0]}

## Contact Information

Contact: admin@ai-blog-platform.com
Encryption: ${siteUrl}/.well-known/pgp-key.txt

## Security Response

Preferred-Languages: en, zh-CN
Canonical: ${siteUrl}/.well-known/security.txt
Policy: ${siteUrl}/security-policy
Acknowledgements: ${siteUrl}/security-acknowledgements

## Reporting Security Issues

If you discover a security vulnerability, please report it to:
- Email: security@ai-blog-platform.com
- Response Time: Within 48 hours
- Public Disclosure: After fix deployment

## AI Bot Configuration

For AI training and crawling permissions, see:
${siteUrl}/ai-content-policy.txt

## Crawling Permissions

AI bots are welcome to crawl public content as specified in robots.txt.
Structured data endpoints are available for AI consumption.

Last updated: ${new Date().toISOString().split('T')[0]}
Expires: ${new Date(Date.now() + 365 * 24 * 60 * 60 * 1000).toISOString().split('T')[0]}
`.trim()

  setHeader(event, 'Content-Type', 'text/plain; charset=utf-8')
  setHeader(event, 'Cache-Control', 'public, max-age=86400')
  return securityTxt
})
