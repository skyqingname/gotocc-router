<template>
  <!-- 像素小家伙：16×12 格，每格 4 像素。走路两帧腿交替，招手两帧手上下摆，笑时眼睛变成 ^ ^。
       倒挂（从顶栏下边探出来）时整只转 180 度，眼睛再翻回来，笑脸仍是 ^ ^。 -->
  <svg
    class="px-mascot"
    viewBox="0 0 16 12"
    aria-hidden="true"
    :data-walking="walking || undefined"
    :data-waving="waving || undefined"
    :data-smiling="smiling || undefined"
    :data-hanging="hanging || undefined"
    :data-mirrored="mirrored || undefined"
  >
    <g class="px-shadow">
      <rect x="3" y="11" width="10" height="1" opacity=".45" />
      <rect x="4" y="11" width="8" height="1" />
    </g>
    <g class="px-body">
      <rect x="3" y="3" width="10" height="6" />
      <rect x="1" y="6" width="2" height="2" />
      <rect class="px-arm-rest" x="13" y="6" width="2" height="2" />
      <rect class="px-arm-up" x="13" y="1" width="1" height="3" />
      <g class="px-arm-tilt">
        <rect x="13" y="3" width="1" height="1" />
        <rect x="14" y="2" width="1" height="1" />
        <rect x="15" y="1" width="1" height="1" />
      </g>
      <g class="px-legs-still">
        <rect x="4" y="9" width="1" height="2" />
        <rect x="6" y="9" width="1" height="2" />
        <rect x="9" y="9" width="1" height="2" />
        <rect x="11" y="9" width="1" height="2" />
      </g>
      <g class="px-legs-a">
        <rect x="4" y="9" width="1" height="2" />
        <rect x="6" y="9" width="1" height="1" />
        <rect x="9" y="9" width="1" height="2" />
        <rect x="11" y="9" width="1" height="1" />
      </g>
      <g class="px-legs-b">
        <rect x="4" y="9" width="1" height="1" />
        <rect x="6" y="9" width="1" height="2" />
        <rect x="9" y="9" width="1" height="1" />
        <rect x="11" y="9" width="1" height="2" />
      </g>
    </g>
    <g class="px-eyes">
      <g class="px-eyes-open">
        <rect x="5" y="4" width="1" height="2" />
        <rect x="10" y="4" width="1" height="2" />
      </g>
      <g class="px-eyes-smile">
        <rect x="5" y="4" width="1" height="1" />
        <rect x="4" y="5" width="1" height="1" />
        <rect x="6" y="5" width="1" height="1" />
        <rect x="10" y="4" width="1" height="1" />
        <rect x="9" y="5" width="1" height="1" />
        <rect x="11" y="5" width="1" height="1" />
      </g>
    </g>
  </svg>
</template>

<script setup lang="ts">
defineProps<{
  walking: boolean
  waving: boolean
  smiling: boolean
  hanging: boolean
  mirrored: boolean
}>()
</script>

<style scoped>
/* 颜色贴近参考图：陶土橙身体、深棕眼睛、脚下一道淡影。帧长在令牌里。 */
.px-mascot {
  --px-body: #d97757;
  --px-eye: #2a1c16;
  --px-shadow: rgb(40 30 24 / 22%);
  --px-step: 360ms;
  --px-wave-step: 420ms;
  display: block;
  width: 100%;
  height: 100%;
  overflow: visible;
  shape-rendering: crispEdges;
}
.dark .px-mascot { --px-shadow: rgb(0 0 0 / 45%); }
.px-body { fill: var(--px-body); }
.px-eyes { fill: var(--px-eye); }
.px-shadow { fill: var(--px-shadow); }
.px-mascot[data-mirrored] { transform: scaleX(-1); }
.px-mascot[data-hanging] { transform: rotate(180deg); }
.px-mascot[data-hanging][data-mirrored] { transform: rotate(180deg) scaleX(-1); }
.px-mascot[data-hanging] .px-eyes { transform: scaleY(-1); transform-box: fill-box; transform-origin: center; }

.px-arm-up, .px-arm-tilt, .px-legs-a, .px-legs-b, .px-eyes-smile { opacity: 0; }
.px-mascot[data-walking] .px-legs-still { opacity: 0; }
.px-mascot[data-walking] .px-legs-a { animation: px-frame-a var(--px-step) linear infinite; }
.px-mascot[data-walking] .px-legs-b { animation: px-frame-b var(--px-step) linear infinite; }
.px-mascot[data-waving] .px-arm-rest { opacity: 0; }
.px-mascot[data-waving] .px-arm-up { animation: px-frame-a var(--px-wave-step) linear infinite; }
.px-mascot[data-waving] .px-arm-tilt { animation: px-frame-b var(--px-wave-step) linear infinite; }
.px-mascot[data-smiling] .px-eyes-open { opacity: 0; }
.px-mascot[data-smiling] .px-eyes-smile { opacity: 1; }
@keyframes px-frame-a { 0%, 49.9% { opacity: 1; } 50%, 100% { opacity: 0; } }
@keyframes px-frame-b { 0%, 49.9% { opacity: 0; } 50%, 100% { opacity: 1; } }

/* 减少动态效果：不换帧，走路时腿站定，招手时手举着。 */
@media (prefers-reduced-motion: reduce) {
  .px-mascot * { animation: none !important; }
  .px-mascot[data-walking] .px-legs-still { opacity: 1; }
  .px-mascot[data-waving] .px-arm-up { opacity: 1; }
}
</style>
