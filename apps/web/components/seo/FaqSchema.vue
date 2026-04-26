<script setup lang="ts">
const props = defineProps<{
  faqs: Array<{
    question: string
    answer: string
  }>
}>()

const faqSchema = computed(() => ({
  '@context': 'https://schema.org',
  '@type': 'FAQPage',
  mainEntity: props.faqs.map(faq => ({
    '@type': 'Question',
    name: faq.question,
    acceptedAnswer: {
      '@type': 'Answer',
      text: faq.answer
    }
  }))
}))
</script>

<template>
  <Head>
    <Script type="application/ld+json" :children="JSON.stringify(faqSchema)" />
  </Head>
</template>