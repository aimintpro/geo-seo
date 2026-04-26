<script setup lang="ts">
interface ArticleItem {
  title: string
  slug: string
  summary: string
  publishedAt: string
  author: string
}

interface BreadcrumbItem {
  name: string
  url?: string
}

const props = defineProps<{
  name: string
  description?: string
  url: string
  articles: ArticleItem[]
  breadcrumbItems?: BreadcrumbItem[]
}>()

const config = useRuntimeConfig()
const siteUrl = config.public.siteUrl || 'http://localhost:3000'

const collectionSchema = computed(() => {
  const itemList = props.articles.map((article, index) => ({
    '@type': 'ListItem',
    position: index + 1,
    item: {
      '@type': 'Article',
      '@id': `${siteUrl}/article/${article.slug}`,
      headline: article.title,
      description: article.summary,
      url: `${siteUrl}/article/${article.slug}`,
      datePublished: article.publishedAt,
      author: {
        '@type': 'Person',
        name: article.author
      }
    }
  }))

  const schema: any = {
    '@context': 'https://schema.org',
    '@type': 'CollectionPage',
    '@id': props.url,
    name: props.name,
    description: props.description,
    url: props.url,
    inLanguage: 'zh-CN',
    isPartOf: {
      '@type': 'WebSite',
      '@id': `${siteUrl}/#website`,
      url: siteUrl,
      name: config.public.siteName
    },
    publisher: {
      '@type': 'Organization',
      '@id': `${siteUrl}/#organization`,
      name: config.public.siteName
    },
    breadcrumb: {
      '@type': 'BreadcrumbList',
      '@id': `${props.url}#breadcrumb`,
      itemListElement: [
        {
          '@type': 'ListItem',
          position: 1,
          name: '首页',
          item: siteUrl
        },
        ...(props.breadcrumbItems || []).map((item, index) => ({
          '@type': 'ListItem',
          position: index + 2,
          name: item.name,
          item: item.url || undefined
        })),
        {
          '@type': 'ListItem',
          position: (props.breadcrumbItems?.length || 0) + 2,
          name: props.name
        }
      ].filter(item => item.name !== undefined)
    },
    mainEntity: {
      '@type': 'ItemList',
      '@id': `${props.url}#article-list`,
      name: `${props.name} - 文章列表`,
      numberOfItems: props.articles.length,
      itemListElement: itemList
    }
  }

  if (props.description) {
    schema.description = props.description
  }

  return schema
})
</script>

<template>
  <Head>
    <Script type="application/ld+json" :children="JSON.stringify(collectionSchema)" />
  </Head>
</template>
