<script setup>
import { ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import BlogIcon from "@/components/BlogIcon.vue";
const route = useRoute(),
  router = useRouter(),
  keyword = ref("");
watch(
  () => route.query.q,
  (value) => {
    keyword.value = String(value || "");
  },
  { immediate: true },
);
const submit = () =>
  router.push({
    name: route.name,
    query: { q: keyword.value.trim().slice(0, 200) || undefined },
  });
</script>
<template>
  <form class="search-form" role="search" @submit.prevent="submit">
    <BlogIcon name="search" :size="19" /><input
      v-model="keyword"
      type="search"
      enterkeyhint="search"
      maxlength="200"
      aria-label="搜索关键词"
      placeholder="输入关键词"
    /><button type="submit">搜索</button>
  </form>
</template>
<style lang="scss" scoped>
.search-form {
  max-width: 620px;
  margin: 35px auto 0;
  display: flex;
  align-items: center;
  gap: 17px;
  padding: 8px 12px 8px 22px;
  border-radius: 5px;
  background: #fffffff0;
  color: #9d91b0;
  box-shadow: 0 5px 35px #5a477513;
  &:focus-within {
    outline: 2px solid var(--journal-accent);
    outline-offset: 2px;
  }
  input {
    flex: 1;
    min-width: 0;
    background: none;
    border: 0;
    outline: none;
    font-size: 13px;
    padding: 10px 0;
    color: var(--ink);
  }
  button {
    border: 0;
    background: var(--journal-ink);
    color: white;
    border-radius: 3px;
    font-size: 14px;
    padding: 11px 18px;
  }
}
</style>
