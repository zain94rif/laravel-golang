<script lang="ts">
  let { error, status, message }: { error?: { status: number; message: string }; status?: number; message?: string } = $props();

  const displayStatus = $derived(error?.status ?? status ?? 500);
  const displayMessage = $derived(error?.message ?? message ?? 'Something went wrong.');
</script>

<svelte:head>
  <title>Error {displayStatus}</title>
</svelte:head>

<div class="flex min-h-screen items-center justify-center bg-white px-6 text-[#1b1b18]">
  <main class="flex items-center gap-4 text-[#706f6c]">
    <span class="border-r border-[#1b1b18]/10 pr-4 text-lg font-medium text-[#1b1b18]">{displayStatus}</span>
    <p class="text-sm">{displayMessage}</p>
  </main>
</div>
