<script setup>
import DiscussionComposer from "@/components/discussion/DiscussionComposer.vue";
</script>

<template>
  <aside class="postcard" aria-labelledby="postcard-title">
    <svg class="stamp" viewBox="0 0 120 88" aria-hidden="true">
      <g transform="rotate(8 84 44)">
        <rect x="54" y="10" width="56" height="68" fill="#edeaf9" stroke="#edeaf9" stroke-width="6" stroke-dasharray="4 2" />
        <rect x="56" y="12" width="52" height="64" fill="#fffdf6" />
        <rect x="59" y="15" width="46" height="58" fill="#696dab" />
        <circle cx="84" cy="37" r="11" fill="#ffe3af" />
        <path d="M59 51 66 42 75 49 92 33 105 44V73H59Z" fill="#a9b4de" />
        <path d="M59 54 70 49 84 54 100 45 105 46V73H59Z" fill="#777ab0" />
        <path d="M59 59Q70 55 86 61T105 57V73H59Z" fill="#454979" />
        <path d="M68 24v7m-3.5-3.5h7M96 19v5m-2.5-2.5h5" stroke="#fff9ee" stroke-linecap="round" />
      </g>
      <g stroke="#584667" fill="none" opacity=".65" transform="rotate(-12 40 48)">
        <circle cx="47" cy="50" r="21" />
        <circle cx="47" cy="50" r="17" />
        <path d="M3 43q6-3 12 0t12 0M3 50q6-3 12 0t11 0M3 57q6-3 12 0t12 0" />
        <path d="m37 46 20 0v11H37Zm0 0 10 7 10-7" stroke-linejoin="round" />
      </g>
    </svg>
    <h2 id="postcard-title">致云间小记</h2>
    <p>留言审核通过后公开。</p>
    <DiscussionComposer />
  </aside>
</template>

<style lang="scss" scoped>
.postcard {
  position: sticky;
  top: 82px;
  padding: 30px 24px 34px;
  background: linear-gradient(125deg, #fffefb, #fcf8f2);
  border-radius: 16px;
  box-shadow: 0 12px 28px #3028460e;
  &::after {
    content: "";
    position: absolute;
    bottom: 10px;
    left: 10px;
    right: 10px;
    height: 5px;
    border-radius: 3px;
    background: repeating-linear-gradient(115deg, #9998bf 0 12px, transparent 12px 24px, #db9895 24px 36px, transparent 36px 48px);
  }
}
.stamp {
  position: absolute;
  width: 112px;
  top: 15px;
  right: 20px;
}
h2 {
  font: 600 24px/1.4 var(--journal-serif);
  letter-spacing: .06em;
  margin: 0;
}
p {
  color: #707083;
  font-size: 13px;
  margin: 9px 0 0;
}
.postcard :deep(.composer) {
  border-top: 1px dashed #d1cddd;
  margin: 26px 0 0;
  padding-top: 22px;
  .start, .signin, .send {
    background: var(--discussion-accent);
    color: white;
    border: 0;
    border-radius: 10px;
    &:hover { background: #4c3e80; }
  }
  .start, .signin {
    justify-content: center;
    margin-inline: auto;
    min-height: 44px;
    width: 100%;
    font-size: 15px;
  }
  .signin {
    position: relative;
    padding: 0;
    a::after { content: ""; position: absolute; inset: 0; }
    &:focus-within { outline: 2px solid var(--discussion-accent); outline-offset: 3px; }
  }
  form {
    padding: 12px;
    border-color: #d6d2e3;
    &:focus-within { border-color: var(--discussion-accent); }
  }
  label { overflow-wrap: anywhere; }
  textarea:focus { outline: none; }
  .tools { gap: 4px; flex-wrap: wrap; justify-content: flex-end; }
  .tools button { padding-inline: 6px; min-height: 36px; }
  .palette { grid-template-columns: repeat(6, minmax(0, 36px)); }
  .success, .error { margin: 0 0 14px; }
}
@media (max-width: 880px), (max-height: 590px) {
  .postcard { position: relative; top: auto; }
}
@media (max-width: 880px) {
  .postcard { padding: 20px 18px 27px; }
  .stamp { width: 92px; top: 9px; right: 16px; }
  h2 { font-size: 21px; }
  p { margin-top: 6px; }
  .postcard :deep(.composer) {
    margin-top: 15px;
    padding-top: 0;
    border: none;
  }
}
@media (max-width: 350px) {
  .postcard :deep(.composer) {
    .emoji-button { gap: 0; font-size: 0; }
    .tools button { padding-inline: 4px; }
  }
}
</style>
