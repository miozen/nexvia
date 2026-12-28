<template>
  <div>
    <div v-for="(option,index) in modelValue || []" :key="index" style="display:flex;gap:6px;margin-bottom:6px">
      <el-select :model-value="option.code" style="width:150px" @update:model-value="update(index,{code:$event})">
        <el-option v-for="item in options" :key="item.code" :label="item.label" :value="item.code" />
      </el-select>
      <el-input :model-value="option.value" :placeholder="options.find(o=>o.code===option.code)?.hint" @update:model-value="update(index,{value:$event})" />
      <el-button @click="emit('update:modelValue',(modelValue || []).filter((_,i)=>i!==index))">删除</el-button>
    </div>
    <el-button size="small" @click="emit('update:modelValue',[...(modelValue || []),{code:15,value:''}])">新增高级参数</el-button>
  </div>
</template>
<script setup lang="ts">
type Option={code:number;value:string}
const props=defineProps<{modelValue?:Option[]}>()
const emit=defineEmits<{(e:'update:modelValue',value:Option[]):void}>()
const options=[
  {code:15,label:'15 域名',hint:'home.arpa'},
  {code:119,label:'119 搜索域',hint:'home.arpa,example.net'},
  {code:43,label:'43 厂商信息',hint:'01:02:03:04'},
  {code:66,label:'66 服务器名',hint:'boot.home.arpa'},
  {code:67,label:'67 启动文件',hint:'boot.img'},
  {code:121,label:'121 静态路由',hint:'192.168.2.0/24,10.10.10.2'},
]
function update(index:number,patch:Partial<Option>){
  emit('update:modelValue',(props.modelValue || []).map((o,i)=>i===index?{...o,...patch}:o))
}
</script>
