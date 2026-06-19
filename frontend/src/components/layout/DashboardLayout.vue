<template>
  <div class="min-h-screen bg-gray-50">
    <nav class="bg-white border-b border-gray-200 px-6 py-4 flex justify-between items-center sticky top-0 z-50">

      <div class="flex items-center gap-8">
        <slot name="brand">
          <span class="text-xl font-bold text-emerald-600">AmanahGizi</span>
        </slot>

        <div class="hidden md:flex gap-4">
          <slot name="nav-menu"></slot>
        </div>
      </div>

      <div class="flex items-center gap-4">
        <slot name="actions"></slot>
      </div>

    </nav>

    <main class="p-6 max-w-7xl mx-auto">
      <slot></slot>
    </main>
  </div>
</template>