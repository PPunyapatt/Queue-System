<template>
  <v-app-bar color="green" density="comfortable" flat>
    <v-app-bar-title class="topbar-title">
      {{ title }}
    </v-app-bar-title>
  </v-app-bar>
</template>

<script setup>
defineProps({
  title: {
    type: String,
    default: "TITLE"
  }
})
</script>

<style scoped>
.topbar-title {
  text-align: center;
  width: 100%;
  font-weight: 600;
}
</style>
