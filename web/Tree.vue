<script setup>
import {Folder,FileText,ChevronRight} from '@lucide/vue'
defineProps(['group','current'])
</script>
<template>
<template v-for="child in group.children" :key="child.key">
<details v-if="child.children" :open="current===child.key||current?.startsWith(child.key+'/')">
<summary :aria-label="'展开或收起 '+child.title"><ChevronRight class="arrow"/><a :href="child.route" :class="{selected:child.key===current}"><Folder/>{{child.title}}</a></summary>
<Tree :group="child" :current="current"/>
</details>
<a v-else :class="{selected:child.key===current}" :href="child.route||'/wiki?note='+encodeURIComponent(child.key)"><FileText/>{{child.title}}</a>
</template>
</template>
