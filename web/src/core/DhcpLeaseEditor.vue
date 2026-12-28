<template>
  <div style="display:flex;gap:8px;width:100%">
    <el-input-number v-if="unit !== 'infinite' && unit !== 'inherit'" :model-value="amount" :min="1" :max="365000" @update:model-value="setAmount" />
    <el-select :model-value="unit" style="width:120px" @update:model-value="setUnit">
      <el-option label="继承默认" value="inherit" />
      <el-option label="秒" value="s" />
      <el-option label="分钟" value="m" />
      <el-option label="小时" value="h" />
      <el-option label="天" value="d" />
      <el-option label="周" value="w" />
      <el-option label="永久" value="infinite" />
    </el-select>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue'
const props=defineProps<{modelValue?:string}>()
const emit=defineEmits<{(e:'update:modelValue',value:string):void}>()
const unit=computed(()=>{
  if(!props.modelValue)return 'inherit'
  if(props.modelValue==='infinite')return 'infinite'
  return /[smhdw]$/.test(props.modelValue) ? props.modelValue.slice(-1) : 's'
})
const amount=computed(()=>Number.parseInt(props.modelValue || '',10)||12)
function setAmount(value:number|undefined){if(value!==undefined)emit('update:modelValue',String(value)+unit.value)}
function setUnit(value:string){emit('update:modelValue',value==='inherit'?'':value==='infinite'?'infinite':String(amount.value)+value)}
</script>
