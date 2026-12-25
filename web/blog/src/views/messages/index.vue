<script setup>
import { ref } from 'vue';
import MessageSky from "./components/MessageSky.vue";
import DiscussionFeed from '@/components/DiscussionFeed.vue';
const latest = ref([]);
</script>
<template><MessageSky :messages="latest" /><div id="guestbook" class="guestbook"><DiscussionFeed @latest="latest = $event" /></div></template>
<style scoped>
.guestbook {
  --discussion-ink: #302e4a;
  --discussion-muted: #64647f;
  --discussion-rule: #dddaed;
  --discussion-wash: #eeebfa;
  --discussion-accent: #5d4c96;
  padding: clamp(20px, 4vw, 46px) 16px;
  scroll-margin-top: 64px;
  background: linear-gradient(150deg, #e9ecf9, #f5f2fa 70%);
}
.guestbook :deep(.discussion) {
  background: linear-gradient(155deg, #f9f8ff, #fff 55%);
  box-shadow: 0 8px 28px #413b7110;
}
</style>
