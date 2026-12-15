<template>
  <div class="field-section">
    <label v-if="label" :for="id">
      {{ label }}<span v-if="required" class="required">必須</span>
    </label>
    <slot :id="id" />
  </div>
</template>

<script setup lang="ts">
import { useId } from "vue";

defineProps<{ label?: string; required?: boolean }>();
const id = useId();
</script>

<style scoped>
.field-section {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

label {
  font-size: 13px;
  line-height: 18px;
  font-weight: 700;
}

.required {
  margin-left: 7px;
  font-size: 11px;
  color: var(--text-secondary);
}
</style>
