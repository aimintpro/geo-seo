<script setup lang="ts">
interface SocialLink {
  name: string
  url: string
}

const props = defineProps<{
  name?: string
  description?: string
  logo?: string
  socialLinks?: SocialLink[]
}>()

const config = useRuntimeConfig()
const siteUrl = config.public.siteUrl || 'http://localhost:3000'
const siteName = props.name || config.public.siteName || 'AI Blog Platform'
const siteDescription = props.description || config.public.siteDescription || 'A SEO/GEO friendly blog platform'
const siteLogo = props.logo || `${siteUrl}/logo.png`

const websiteSchema = computed(() => ({
  '@context': 'https://schema.org',
  '@type': 'WebSite',
  '@id': `${siteUrl}/#website`,
  name: siteName,
  url: siteUrl,
  description: siteDescription,
  inLanguage: 'zh-CN',
  potentialAction: {
    '@type': 'SearchAction',
    target: {
      '@type': 'EntryPoint',
      urlTemplate: `${siteUrl}/search?q={search_term_string}`
    },
    'query-input': 'required name=search_term_string'
  },
  publisher: {
    '@id': `${siteUrl}/#organization`
  },
  ...(props.socialLinks?.length && {
    sameAs: props.socialLinks.map(link => link.url)
  })
}))
</script>

<template>
  <Head>
    <Script type="application/ld+json" :children="JSON.stringify(websiteSchema)" />
  </Head>
</template>
