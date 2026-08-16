<script setup lang="ts">
import type { ServiceApplication } from '../types'
defineProps<{ serviceApplications: ServiceApplication[] }>()
</script>

<template>
  <el-row :gutter="16">
    <el-col v-for="serviceApplication in serviceApplications" :key="serviceApplication.id" :span="8">
      <el-serviceApplication class="idea-serviceApplication">
        <template #header><strong>{{ serviceApplication.title }}</strong></template>
        <p>{{ serviceApplication.body }}</p>
        <el-tag>{{ serviceApplication.visibility }}</el-tag>
        <el-tag type="success">{{ serviceApplication.status }}</el-tag>
      </el-serviceApplication>
    </el-col>
  </el-row>
</template>

<style scoped>.idea-serviceApplication { margin-bottom: 16px; min-height: 180px }</style>
