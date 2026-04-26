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
  contactEmail?: string
  foundingDate?: string
}>()

const config = useRuntimeConfig()
const siteUrl = config.public.siteUrl || 'http://localhost:3000'
const siteName = props.name || config.public.siteName || 'AI Blog Platform'
const siteDescription = props.description || config.public.siteDescription || 'A SEO/GEO friendly blog platform'
const siteLogo = props.logo || `${siteUrl}/logo.png`

const organizationSchema = computed(() => ({
  '@context': 'https://schema.org',
  '@type': 'Organization',
  '@id': `${siteUrl}/#organization`,
  name: siteName,
  url: siteUrl,
  logo: {
    '@type': 'ImageObject',
    url: siteLogo,
    width: 200,
    height: 60
  },
  description: siteDescription,
  ...(props.contactEmail && {
    contactPoint: {
      '@type': 'ContactPoint',
      email: props.contactEmail,
      contactType: 'customer service',
      availableLanguage: ['Chinese', 'English']
    }
  }),
  ...(props.foundingDate && {
    foundingDate: props.foundingDate
  }),
  ...(props.socialLinks?.length && {
    sameAs: props.socialLinks.map(link => link.url)
  }),
  publisher: {
    '@id': `${siteUrl}/#organization`
  }
}))
</script>

<template>
  <Head>
    <Script type="application/ld+json" :children="JSON.stringify(organizationSchema)" />
  </Head>
</template>
