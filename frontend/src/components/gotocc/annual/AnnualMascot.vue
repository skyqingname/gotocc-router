<template>
  <span class="guide"><PixelMascot :walking="walking" :waving="waving" :smiling="smiling" :hanging="false" :mirrored="mirrored" /></span>
</template>

<script setup lang="ts">
import PixelMascot from '@/components/gotocc/easter-egg/PixelMascot.vue'

// 控制台彩蛋里的同一只小家伙，在年度报告里当向导。没写的动作就是不做。
withDefaults(defineProps<{ walking?: boolean; waving?: boolean; smiling?: boolean; mirrored?: boolean }>(), {
  walking: false, waving: false, smiling: false, mirrored: false,
})
</script>

<style scoped>
.guide { display: block; height: 60px; width: 80px; flex: none; }
</style>
