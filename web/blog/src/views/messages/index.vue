<script setup>
import { ref } from "vue";
import DiscussionFeed from "@/components/DiscussionFeed.vue";
import MessageSky from "./components/MessageSky.vue";
import Postcard from "./components/Postcard.vue";

const latest = ref([]);
</script>

<template>
  <div class="message-board">
    <MessageSky :messages="latest" />
    <div id="guestbook" class="board-width">
      <Postcard />
      <DiscussionFeed external-composer @latest="latest = $event" />
    </div>
  </div>
</template>

<style lang="scss" scoped>
.message-board {
  --discussion-ink: #292c47;
  --discussion-muted: #686b81;
  --discussion-rule: #e7e7f2;
  --discussion-wash: #eeebfa;
  --discussion-accent: #5d4c96;
  background:
    radial-gradient(ellipse at right top, #efe7f5, transparent 55%),
    linear-gradient(#e8ebf7, #f6f6fb 720px);
  min-height: 100svh;
  color: var(--discussion-ink);
}
.message-board :deep(.board-width) {
  width: min(1100px, calc(100% - clamp(32px, 8vw, 88px)));
  margin-inline: auto;
}
#guestbook {
  position: relative;
  display: grid;
  align-items: start;
  grid-template-columns: minmax(0, 1fr) clamp(342px, 32vw, 370px);
  gap: clamp(20px, 2vw, 30px);
  margin-top: -30px;
  padding-bottom: 70px;
  scroll-margin-top: 84px;
}
#guestbook :deep(.discussion) {
  grid-area: 1 / 1;
  width: 100%;
  border-radius: 18px;
  background: white;
  box-shadow: 0 12px 28px #30284609;
  padding: 24px clamp(18px, 2.4vw, 32px);
  header { justify-content: space-between; }
  h2 {
    font-size: 20px;
    letter-spacing: .025em;
  }
  header span { font-size: 14px; }
  ol {
    margin: 18px 0 0;
    &[aria-busy=true] { opacity: .6; }
  }
  li {
    padding: 22px 0;
    gap: 15px;
    &:last-child { padding-bottom: 4px; }
  }
  .avatar {
    width: 40px;
    height: 40px;
    font-size: 16px;
  }
  li:nth-child(4n+2) .avatar { background: #e1edf9; color: #426087; }
  li:nth-child(4n+3) .avatar { background: #f9e7e4; color: #944b48; }
  li:nth-child(4n) .avatar { background: #dff1ec; color: #386558; }
  li p {
    font-size: 15px;
    margin-top: 6px;
    color: #40445d;
    line-height: 1.8;
  }
  .byline { gap: 4px 12px; overflow-wrap: anywhere; }
  .byline strong { font-size: 15px; }
  .byline time { font-size: 13px; }
  .empty, > p {
    color: var(--discussion-muted);
    font-size: 15px;
    text-align: center;
    padding-block: 42px;
    margin-bottom: 0;
  }
  nav {
    padding-top: 22px;
    margin-top: 22px;
    border-top: 1px solid var(--discussion-rule);
  }
  button {
    padding: 8px 15px;
    color: var(--discussion-accent);
    font-size: 14px;
    border-radius: 9px;
    &:hover:enabled { background: var(--discussion-wash); }
  }
}
@media (max-width: 880px) {
  #guestbook {
    max-width: 700px;
    grid-template-columns: 100%;
    gap: 16px;
  }
  #guestbook :deep(.discussion) { grid-area: auto; }
}
@media (max-width: 540px) {
  #guestbook :deep(.discussion) {
    padding: 19px 16px;
    h2 { font-size: 18px; }
    header span { font-size: 13px; }
    .avatar { width: 32px; height: 32px; font-size: 14px; }
    li { gap: 10px; padding: 18px 0; }
    .byline time { font-size: 12px; }
  }
}
</style>
