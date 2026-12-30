<script setup>
defineProps({
  loading: Boolean,
  error: String,
  title: { type: String, default: "暂无内容" },
  description: String,
});
defineEmits(["retry"]);
</script>
<template>
  <div
    class="content-state"
    role="status"
    :aria-live="error ? 'assertive' : 'polite'"
  >
    <div v-if="loading" class="loading-mark" aria-hidden="true">◌</div>
    <h3>
      {{ loading ? "加载中…" : error ? "暂时无法加载" : title }}
    </h3>
    <p v-if="!loading && (error || description)">{{ error || description }}</p>
    <button
      v-if="error"
      class="text-button"
      type="button"
      @click="$emit('retry')"
    >
      重新加载
    </button>
  </div>
</template>
<style lang="scss" scoped>
.loading-mark {
  width: fit-content;
  margin: 0 auto;
  font: 36px/1 Georgia, serif;
  color: var(--accent);
}
@media (prefers-reduced-motion: no-preference) {
  .loading-mark {
    animation: loading-turn 1.6s linear infinite;
  }
  @keyframes loading-turn {
    to { transform: rotate(1turn); }
  }
}
.content-state {
  padding: 65px 24px;
  text-align: center;
  color: var(--muted);
  h3 {
    color: var(--ink);
    font-size: 17px;
    font-weight: 500;
  }
  p {
    font-size: 13px;
    line-height: 1.9;
  }
}
</style>
