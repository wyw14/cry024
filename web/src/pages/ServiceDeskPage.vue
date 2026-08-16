<script setup lang="ts">
import { onMounted } from 'vue'
import { useRoute } from 'vue-router'
import ServiceApplicationBoard from '../components/ServiceApplicationBoard.vue'
import { useServiceApplicationsStore } from '../stores/serviceApplications'
const route = useRoute()
const serviceApplications = useServiceApplicationsStore()
onMounted(() => serviceApplications.search(String(route.params.id)))
</script>

<template><main><header><h1>灵感协作办事大厅</h1><el-input v-model="serviceApplications.query" placeholder="搜索标题、正文或标签" @keyup.enter="serviceApplications.search(String(route.params.id))"/></header><ServiceApplicationBoard :serviceApplications="serviceApplications.items"/></main></template>
<style scoped>main { padding: 24px } header { display:flex; gap:24px; align-items:center; margin-bottom:24px } header .el-input { max-width: 520px }</style>
