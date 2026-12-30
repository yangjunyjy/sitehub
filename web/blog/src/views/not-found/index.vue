<script setup>
import SkyHero from "@/components/SkyHero.vue";
</script>
<template>
  <SkyHero
    title="找不到这个页面"
    eyebrow="404"
    full
    ><router-link class="button button--glass" :to="{ name: 'home' }"
      >回到首页</router-link
    ></SkyHero
  >
</template>
