<script setup>
import { onBeforeUnmount, ref, watch } from "vue";
import BlogIcon from "@/components/BlogIcon.vue";
import GalaxyField from "./GalaxyField.vue";

const props = defineProps({ messages: { type: Array, required: true } });
const paused = ref(false);
const compact = matchMedia("(max-width: 640px)");
const flights = ref([]);
let waiting = [];
function resetFlights() {
  const lanes = compact.matches ? 2 : 3;
  flights.value = props.messages.slice(0, lanes);
  waiting = props.messages.slice(lanes);
}
function advance(lane) {
  if (!waiting.length || !flights.value[lane]) return;
  waiting.push(flights.value[lane]);
  flights.value[lane] = waiting.shift();
}
watch(() => props.messages, resetFlights, { immediate: true });
compact.addEventListener("change", resetFlights);
onBeforeUnmount(() => compact.removeEventListener("change", resetFlights));
</script>

<template>
  <section class="message-universe" aria-labelledby="sky-title">
    <div class="sky">
      <GalaxyField :paused="paused" />
      <div class="meteor-stream" :class="{ paused }" aria-hidden="true">
        <div
          v-for="(message, lane) in flights"
          :key="lane"
          class="message-meteor"
          @animationiteration.self="advance(lane)"
        >
          <i class="meteor-head"></i>
          <div class="meteor-note">
            <small>{{ message.nickname || "读者" }}</small>
            <span>{{ message.content }}</span>
          </div>
        </div>
      </div>
    </div>
    <div class="board-width intro">
      <div class="eyebrow" aria-hidden="true">Guestbook</div>
      <h1 id="sky-title">留言板</h1>
      <p>最近在忙些什么？路过也来打声招呼吧。</p>
      <a href="#guestbook">阅读留言 <BlogIcon name="arrow" :size="15" /></a>
      <button
        type="button"
        class="motion"
        :aria-label="paused ? '继续星空动画' : '暂停星空动画'"
        :title="paused ? '继续星空动画' : '暂停星空动画'"
        @click="paused = !paused"
      >
        <BlogIcon :name="paused ? 'play' : 'pause'" :size="18" />
      </button>
    </div>
  </section>
</template>

<style lang="scss" scoped>
.message-universe {
  position: relative;
  overflow: hidden;
  color: #fffdf8;
  background:
    radial-gradient(ellipse at 70% 120%, #9774ab8c, transparent 58%),
    radial-gradient(ellipse at 25% 120%, #5576b9a3, transparent 53%),
    linear-gradient(150deg, #121834 5%, #242950 58%, #101b38);
}
.sky {
  position: absolute;
  top: 48px;
  bottom: 16px;
  right: max(0px, 50% - 740px);
  width: min(70%, 960px);
  mask-image:
    linear-gradient(90deg, transparent, black 14%, black 92%, transparent),
    linear-gradient(transparent, black 10%, black 88%, transparent);
  mask-composite: intersect;
}
.intro {
  position: relative;
  padding: clamp(100px, 9vw, 138px) 0 clamp(74px, 6.4vw, 102px);
  pointer-events: none;
}
.eyebrow {
  display: flex;
  gap: 12px;
  align-items: center;
  font: 13px/1.2 Georgia, serif;
  color: #efdcbb;
  text-transform: uppercase;
  letter-spacing: .26em;
  &::before {
    content: "";
    width: 14px;
    height: 18px;
    background: currentColor;
    clip-path: polygon(50% 0, 61% 40%, 100% 50%, 61% 60%, 50% 100%, 39% 60%, 0 50%, 39% 40%);
  }
}
h1 {
  margin: 12px 0 10px;
  font: 600 clamp(42px, 4vw, 60px)/1.3 var(--journal-serif);
  letter-spacing: .12em;
}
p {
  margin: 0;
  font-size: clamp(14px, 1.2vw, 16px);
  color: #e1e6fe;
  letter-spacing: .03em;
}
a, button {
  pointer-events: auto;
  color: white;
  &:focus-visible { outline-color: #f9e3b5; }
}
a {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-top: 20px;
  padding: 7px 0;
  font-size: 14px;
  border-bottom: 1px solid #fff6;
  &:hover { border-color: white; }
}
.motion {
  position: absolute;
  right: 0;
  bottom: 62px;
  display: grid;
  place-items: center;
  background: #191b426e;
  border: 1px solid #ffffff61;
  border-radius: 50%;
  width: 38px;
  height: 38px;
  &:hover { background: #5b6391ad; }
}
.meteor-stream {
  position: absolute;
  inset: 0 clamp(94px, 50vw - 496px, 244px) 0 0;
  container-type: size;
  pointer-events: none;
  mask-image: linear-gradient(90deg, black 84%, transparent);
}
.message-meteor {
  --hue: #ffdfad;
  position: absolute;
  top: 5%;
  width: 1px;
  height: 1px;
  animation: message-flight 17s linear -6s infinite;
  &:nth-child(2) {
    --hue: #c8e4ff;
    top: 32%;
    animation-duration: 21s;
    animation-delay: -14s;
  }
  &:nth-child(3) {
    --hue: #f6c9ec;
    top: 58%;
    animation-duration: 19s;
    animation-delay: -4s;
  }
}
.paused .message-meteor { animation-play-state: paused; }
.meteor-head {
  position: absolute;
  inset: -2px;
  border-radius: 50%;
  background: #fff9e7;
  box-shadow: 0 0 5px 2px var(--hue), 0 0 15px 3px var(--hue);
  transform: rotate(-8deg);
  &::before {
    content: "";
    position: absolute;
    left: 2px;
    top: 1px;
    width: clamp(48px, 9vw, 130px);
    height: 2px;
    background: linear-gradient(90deg, white, var(--hue) 20%, transparent);
    clip-path: polygon(0 0, 100% 50%, 0 100%);
  }
}
.meteor-note {
  position: absolute;
  top: 5px;
  left: 3px;
  width: max-content;
  max-width: clamp(136px, 17vw, 230px);
  text-shadow: 0 1px 3px #080819;
  &::before {
    content: "";
    position: absolute;
    z-index: -1;
    inset: -3px -9px;
    border-radius: 8px;
    background: #15173994;
    filter: blur(5px);
  }
  small, span {
    display: block;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  small { font-size: 12px; color: var(--hue); }
  span { font-size: 14px; }
}
@keyframes message-flight {
  0% { opacity: 0; transform: translate3d(84cqw, 0, 0); }
  18%, 75% { opacity: 1; }
  100% { opacity: 0; transform: translate3d(2cqw, 22cqh, 0); }
}
@media (max-width: 860px) {
  .sky { width: 62%; }
  .intro p { max-width: 13em; text-wrap: balance; }
}
@media (max-width: 640px) {
  .sky { width: 100%; top: 155px; bottom: 14px; }
  .intro {
    padding: 83px 0 212px;
    text-align: center;
    p { max-width: none; }
    a, .eyebrow { display: none; }
  }
  h1 { margin: 0 0 6px; font-size: 36px; text-indent: .12em; }
  .motion { width: 40px; height: 40px; top: 86px; }
  .meteor-stream { inset: 0 4px 0 0; }
  .message-meteor {
    top: 7%;
    &:nth-child(2) { top: 43%; }
  }
  .meteor-note span { font-size: 13px; }
}
@media (prefers-reduced-motion: reduce) {
  .meteor-stream, .motion { display: none; }
}
</style>
