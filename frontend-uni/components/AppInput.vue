<template>
  <input
    :value="String(modelValue ?? '')"
    @input="onInput"
    :placeholder="placeholder"
    :password="password"
  />
</template>

<script setup>
defineProps({
  modelValue: { type: [String, Number], default: '' },
  placeholder: { type: String, default: '' },
  password: { type: Boolean, default: false }
})

const emit = defineEmits(['update:modelValue'])

function onInput(e) {
  console.log('[AppInput] event:', e.type, !!e.detail, !!e.target)
  const val = e.detail?.value ?? e.target?.value ?? ''
  console.log('[AppInput] val:', val)
  emit('update:modelValue', val)
}
</script>
