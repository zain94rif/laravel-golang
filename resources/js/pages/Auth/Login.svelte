<script lang="ts">
  import { useForm } from '@inertiajs/svelte';

  const form = useForm({
    email: '',
    password: '',
    remember: false,
  });

  function submit(event: SubmitEvent) {
    event.preventDefault();
    form.post('/login');
  }
</script>

<svelte:head>
  <title>Login</title>
</svelte:head>

<div class="min-h-screen bg-[#FDFDFC] px-6 py-16 text-[#1b1b18] dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
  <div class="mx-auto w-full max-w-md rounded-lg border border-[#19140035] bg-white p-8 shadow-[0px_0px_1px_0px_rgba(0,0,0,0.03),0px_1px_2px_0px_rgba(0,0,0,0.06)] dark:border-[#3E3E3A] dark:bg-[#161615]">
    <p class="text-sm font-medium text-[#706f6c] dark:text-[#A1A09A]">ZaaS</p>
    <h1 class="mt-2 text-2xl font-medium">Sign in</h1>
    <p class="mt-2 text-sm text-[#706f6c] dark:text-[#A1A09A]">Use your account to access the dashboard.</p>

    <form class="mt-8 space-y-5" on:submit={submit}>
      <label class="block">
        <span class="mb-1 block text-sm font-medium">Email</span>
        <input
          type="email"
          bind:value={form.email}
          class="w-full rounded-sm border border-[#19140035] bg-transparent px-3 py-2 text-sm outline-none focus:border-[#1b1b18] dark:border-[#3E3E3A] dark:focus:border-[#EDEDEC]"
          autocomplete="username"
          required
        />
        {#if form.errors.email}
          <span class="mt-1 block text-sm text-[#d4351c] dark:text-[#ff7a6b]">{form.errors.email}</span>
        {/if}
      </label>

      <label class="block">
        <span class="mb-1 block text-sm font-medium">Password</span>
        <input
          type="password"
          bind:value={form.password}
          class="w-full rounded-sm border border-[#19140035] bg-transparent px-3 py-2 text-sm outline-none focus:border-[#1b1b18] dark:border-[#3E3E3A] dark:focus:border-[#EDEDEC]"
          autocomplete="current-password"
          required
        />
        {#if form.errors.password}
          <span class="mt-1 block text-sm text-[#d4351c] dark:text-[#ff7a6b]">{form.errors.password}</span>
        {/if}
      </label>

      <label class="flex items-center gap-2 text-sm">
        <input type="checkbox" bind:checked={form.remember} />
        <span>Remember me</span>
      </label>

      <button
        type="submit"
        disabled={form.processing}
        class="inline-block w-full rounded-sm border border-black bg-[#1b1b18] px-5 py-2 text-sm font-medium text-white hover:bg-black disabled:opacity-60 dark:border-[#eeeeec] dark:bg-[#eeeeec] dark:text-[#1C1C1A] dark:hover:bg-white"
      >
        {form.processing ? 'Signing in...' : 'Sign in'}
      </button>
    </form>
  </div>
</div>
