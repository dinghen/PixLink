<script setup lang="ts">
import home from './views/home.vue'
import login from './views/login.vue'

const isLogin = window.location.pathname === '/login' || window.location.pathname === '/login/'
</script>

<template>
  <login v-if="isLogin"></login>
  <home v-else></home>
</template>

<style scoped>
.logo {
  height: 6em;
  padding: 1.5em;
  will-change: filter;
  transition: filter 300ms;
}
.logo:hover {
  filter: drop-shadow(0 0 2em #646cffaa);
}
.logo.vue:hover {
  filter: drop-shadow(0 0 2em #42b883aa);
}
</style>
