<template>
  <div class="field-section">
    <div v-if="label || counter" class="label-row">
      <label v-if="label" :for="id">
        {{ label }}<span v-if="required" class="required">必須</span>
      </label>
      <span v-if="counter" class="counter">{{ counter }}</span>
    </div>
    <slot :id="id" />
  </div>
</template>

<script setup lang="ts">
import { useId } from "vue";

defineProps<{ label?: string; required?: boolean; counter?: string }>();
const id = useId();
</script>

<style scoped>
.field-section {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.label-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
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

.counter {
  margin-left: auto;
  font-size: 11px;
  line-height: 16px;
  color: var(--text-muted);
}
</style>
