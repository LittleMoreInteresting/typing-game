<template>
  <div>
    <AppHeader />
    <main class="flex items-center justify-center p-4 md:p-8 pt-6">
      <TypingGame mode="random" />
    </main>
    <footer class="text-center pb-8 text-xs text-gray-400">
      <p>Press <kbd class="px-2 py-0.5 bg-gray-100 rounded text-gray-500 font-mono">Esc</kbd> to restart &middot;
      <kbd class="px-2 py-0.5 bg-gray-100 rounded text-gray-500 font-mono">Backspace</kbd> to undo</p>
    </footer>
  </div>
</template>

<script setup>
useHead({
  title: 'TypeMaster - English Typing Game'
})
</script>
