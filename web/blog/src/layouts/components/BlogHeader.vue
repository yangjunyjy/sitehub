<script setup>
import MemberMenu from "./MemberMenu.vue";
import MenuBranch from "@shared/navigation/MenuBranch.vue";
import { computed, inject, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import BlogIcon from "@/components/BlogIcon.vue";
import { useMember } from "@/composables/useMember";
const navigation = inject('navigation');
const reload = () => window.location.reload();
const route = useRoute(), menu = ref(false), showBackTop = ref(false), hidden = ref(false);
const header = ref(null);
const menuToggle = ref(null);
function dismissOutside(event) {
  if (menu.value && !header.value?.contains(event.target)) menu.value = false;
}
function dismissMenu() {
  if (!menu.value) return;
  menu.value = false;
  menuToggle.value?.focus();
}
const { restore } = useMember();
const overContent = ref(false);
const landscape = computed(() => ["projects", "project"].includes(route.meta.page));
const solid = computed(() => ['article','login','register','account','about'].includes(route.meta.page) || overContent.value || menu.value);
let anchor = 0,
  previousPosition = 0,
  idleTimer,
  frame = 0,
  compactLayout;
function updateHeader() {
  frame = 0;
  const position = Math.max(
    0,
    Math.min(
      window.scrollY,
      document.documentElement.scrollHeight - window.innerHeight,
    ),
  );
  if (position !== previousPosition) {
    clearTimeout(idleTimer);
    showBackTop.value = position > 180 && position < previousPosition;
    if (showBackTop.value) idleTimer = setTimeout(() => { showBackTop.value = false; }, 1500);
    previousPosition = position;
  }
  const hero = document.querySelector("main .sky-hero, main .message-universe, main .project-hero");
  overContent.value = hero
    ? hero.getBoundingClientRect().bottom <= 60
    : position > 55;
  if (position <= 64 || menu.value || header.value?.querySelector('[aria-expanded="true"]')) {
    hidden.value = false;
    anchor = position;
  } else if (hidden.value) {
    anchor = Math.max(anchor, position);
    if (anchor - position >= 12) {
      hidden.value = false;
      anchor = position;
    }
  } else {
    anchor = Math.min(anchor, position);
    if (position - anchor >= 48) {
      hidden.value = true;
      anchor = position;
    }
  }
}
const onScroll = () => {
  if (!frame) frame = requestAnimationFrame(updateHeader);
};
const scrollToTop = () =>
  window.scrollTo({
    top: 0,
    behavior: matchMedia("(prefers-reduced-motion: reduce)").matches
      ? "instant"
      : "smooth",
  });
function resetNavigation() {
  previousPosition = window.scrollY;
  clearTimeout(idleTimer);
  showBackTop.value = false;
  menu.value = false;
  hidden.value = false;
  anchor = window.scrollY;
}
watch(
  () => route.fullPath,
  () => {
    resetNavigation();
    onScroll();
  },
  { flush: "post" },
);
onMounted(() => {
  compactLayout = matchMedia("(max-width: 820px)");
  compactLayout.addEventListener("change", resetNavigation);
  document.addEventListener("pointerdown", dismissOutside);
  document.addEventListener("focusin", dismissOutside);
  window.addEventListener("scroll", onScroll, { passive: true });
  window.addEventListener("resize", onScroll);
  anchor = window.scrollY;
  updateHeader();
  restore().catch(() => {});
});
onBeforeUnmount(() => {
  clearTimeout(idleTimer);
  compactLayout?.removeEventListener("change", resetNavigation);
  document.removeEventListener("pointerdown", dismissOutside);
  document.removeEventListener("focusin", dismissOutside);
  window.removeEventListener("scroll", onScroll);
  window.removeEventListener("resize", onScroll);
  cancelAnimationFrame(frame);
});
</script>
<template>
  <header
    ref="header" class="blog-header"
    @keydown.esc="dismissMenu"
    :class="{ 'is-landscape': landscape, 'is-solid': solid, 'is-hidden': hidden && !menu }"
  >
    <router-link class="blog-brand" :to="{ name: 'home' }"
      ><BlogIcon name="feather" :size="25" /><span>云间小记</span></router-link
    >
    <nav class="desktop-nav" aria-label="主要导航">
      <button
        v-if="navigation.failed"
        class="navigation-retry"
        @click="reload()"
      >
        导航暂不可用 · 重试
      </button>
      <MenuBranch v-for="item in navigation.links" :key="item.id" :item="item" />
    </nav>
    <div class="header-actions">
      <router-link :to="{ name: 'search' }" aria-label="搜索文章">
        <BlogIcon name="search" :size="18" />
      </router-link>
      <MemberMenu :mobile-nav-open="menu" @open="menu = false" />
      <button
        class="menu-toggle"
        ref="menuToggle"
        :aria-expanded="menu"
        aria-controls="mobile-navigation"
        aria-label="切换导航"
        @click="menu = !menu"
      >
        <BlogIcon :name="menu ? 'close' : 'menu'" />
      </button>
    </div>
    <nav
      v-if="menu"
      id="mobile-navigation"
      class="mobile-nav"
      aria-label="移动导航"
    >
      <button
        v-if="navigation.failed"
        class="navigation-retry"
        @click="reload()"
      >
        导航暂不可用 · 重试
      </button>
      <MenuBranch v-for="item in navigation.links" :key="item.id" :item="item" mobile />
    </nav>
  </header>
  <Transition name="back-top-fade"><button
    v-if="showBackTop"
    class="back-top"
    aria-label="返回顶部"
    @click="scrollToTop"
  >
    ↑
  </button></Transition>
</template>
<style lang="scss" scoped src="./header.scss"></style>
