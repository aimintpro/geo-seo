<script setup lang="ts">
interface Entity {
  name: string
  type: string
}

const props = defineProps<{
  title: string
  description: string
  author: string
  authorUrl?: string
  publishedAt: string
  updatedAt: string
  slug: string
  category: string
  categoryUrl?: string
  tags: string[]
  coverImage?: string
  content?: string
  wordCount?: number
  readingTime?: number
  entities?: Entity[]
  keyTakeaways?: string[]
}>()

const config = useRuntimeConfig()
const siteUrl = config.public.siteUrl || 'http://localhost:3000'
const siteName = config.public.siteName || 'AI Blog Platform'
const siteLogo = `${siteUrl}/logo.png`
const articleUrl = `${siteUrl}/article/${props.slug}`

const calculateWordCount = (text: string): number => {
  return text.split(/\s+/).filter(word => word.length > 0).length
}

const articleSchema = computed(() => {
  const schema = {
    '@context': 'https://schema.org',
    '@type': 'Article',
    '@id': articleUrl,
    headline: props.title,
    description: props.description,
    image: props.coverImage || `${siteUrl}/og-image.png`,
    url: articleUrl,
    datePublished: props.publishedAt,
    dateModified: props.updatedAt,
    author: {
      '@type': 'Person',
      '@id': props.authorUrl || `${siteUrl}/author/${encodeURIComponent(props.author)}`,
      name: props.author,
      url: props.authorUrl || siteUrl
    },
    publisher: {
      '@type': 'Organization',
      '@id': `${siteUrl}/#organization`,
      name: siteName,
      logo: {
        '@type': 'ImageObject',
        url: siteLogo
      }
    },
    mainEntityOfPage: {
      '@type': 'WebPage',
      '@id': articleUrl
    },
    articleSection: props.category,
    keywords: props.tags.join(', '),
    wordCount: props.wordCount || calculateWordCount(props.content || props.description),
    timeRequired: props.readingTime ? `PT${props.readingTime}M` : undefined,
    ...(props.keyTakeaways?.length && {
      headline: props.title,
      alternativeHeadline: props.keyTakeaways[0]
    })
  }

  if (props.entities?.length) {
    (schema as any).about = props.entities.map(entity => ({
      '@type': entity.type === '技术' ? 'Thing' : entity.type === '工具' ? 'SoftwareApplication' : 'Thing',
      name: entity.name,
      description: entity.type
    }))
  }

  return schema
})
</script>

<template>
  <Head>
    <Script type="application/ld+json" :children="JSON.stringify(articleSchema)" />
  </Head>
</template>
