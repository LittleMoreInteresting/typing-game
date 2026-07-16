<template>
  <div>
    <AppHeader />
    <main class="flex items-center justify-center p-4 md:p-8 pt-6">
      <div class="w-full max-w-4xl">
        <div class="text-center mb-6">
          <div class="inline-flex items-center gap-2 mb-2">
            <span class="text-2xl">📅</span>
            <h1 class="text-2xl font-extrabold text-gray-800">Daily Challenge</h1>
          </div>
          <p class="text-gray-400 text-sm">{{ today }} - Practice today's featured text</p>
        </div>
        <TypingGame mode="daily" />
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
const today = new Date().toLocaleDateString('en-US', {
  weekday: 'long', year: 'numeric', month: 'long', day: 'numeric'
})
</script>
