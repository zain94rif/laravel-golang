<script lang="ts">
    import { Link, router, usePage } from '@inertiajs/svelte';
    import { navigation } from '../lib/navigation';
    import type { AuthUser } from '../types';

    export let title: string;
    export let subtitle: string | undefined = undefined;
    export let user: AuthUser | undefined = undefined;

    const page = usePage();

    $: currentUser = user ?? ((page.props as Record<string, unknown>).auth as { user?: AuthUser } | undefined)?.user;
    $: flash = (page.props as Record<string, unknown>).status as string | null | undefined;

    $: activeHref = [...navigation]
        .flatMap((group) => group.items)
        .map((item) => item.href)
        .filter((href) => page.url === href || page.url.startsWith(href + '/'))
        .sort((a, b) => b.length - a.length)[0];

    function logout() {
        router.post('/logout');
    }
</script>

<div class="min-h-screen bg-[#FDFDFC] text-[#1b1b18] dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
    <div class="flex min-h-screen">
        <aside class="hidden w-64 shrink-0 border-r border-[#19140035] bg-white px-4 py-6 dark:border-[#3E3E3A] dark:bg-[#161615] lg:flex lg:flex-col">
            <Link href="/dashboard" class="mb-8 px-2 text-lg font-semibold tracking-tight">ZaaS</Link>

            <nav class="flex-1 space-y-6 overflow-y-auto">
                {#each navigation as group (group.label)}
                    <div>
                        <p class="px-2 text-xs font-semibold uppercase tracking-wide text-[#706f6c] dark:text-[#A1A09A]">
                            {group.label}
                        </p>
                        <div class="mt-2 space-y-0.5">
                            {#each group.items as item (item.href)}
                                <Link
                                    href={item.href}
                                    class="block rounded-sm px-2 py-1.5 text-sm transition-colors {activeHref === item.href
                                        ? 'bg-[#1b1b18] text-white dark:bg-[#EDEDEC] dark:text-[#1b1b18]'
                                        : 'text-[#1b1b18] hover:bg-[#1914000d] dark:text-[#EDEDEC] dark:hover:bg-[#ffffff12]'}"
                                >
                                    {item.label}
                                </Link>
                            {/each}
                        </div>
                    </div>
                {/each}
            </nav>

            <div class="mt-6 border-t border-[#19140035] pt-4 dark:border-[#3E3E3A]">
                <p class="px-2 text-sm font-medium">{currentUser?.name ?? 'Pengguna'}</p>
                <p class="truncate px-2 text-xs text-[#706f6c] dark:text-[#A1A09A]">{currentUser?.email ?? ''}</p>
                <button
                    type="button"
                    on:click={logout}
                    class="mt-3 w-full rounded-sm border border-[#19140035] px-2 py-1.5 text-left text-sm hover:border-[#1915014a] dark:border-[#3E3E3A] dark:hover:border-[#62605b]"
                >
                    Log out
                </button>
            </div>
        </aside>

        <div class="min-w-0 flex-1">
            <header class="flex flex-wrap items-center justify-between gap-3 border-b border-[#19140035] px-6 py-4 dark:border-[#3E3E3A]">
                <div class="flex items-center gap-3">
                    <Link href="/modules" class="text-sm text-[#706f6c] hover:text-[#1b1b18] dark:text-[#A1A09A] dark:hover:text-[#EDEDEC] lg:hidden">
                        ZaaS
                    </Link>
                    <div>
                        <h1 class="text-xl font-medium">{title}</h1>
                        {#if subtitle}
                            <p class="mt-0.5 text-sm text-[#706f6c] dark:text-[#A1A09A]">{subtitle}</p>
                        {/if}
                    </div>
                </div>

                <div class="flex items-center gap-3">
                    <div class="flex items-center gap-3">
                        <div class="flex items-center gap-2">
                            <slot name="actions" />
                        </div>
                        <button
                            type="button"
                            on:click={logout}
                            class="rounded-sm border border-[#19140035] px-3 py-1.5 text-sm hover:border-[#1915014a] dark:border-[#3E3E3A] dark:hover:border-[#62605b] lg:hidden"
                        >
                            Log out
                        </button>
                    </div>
                </div>
            </header>

            {#if flash}
                <div class="border-b border-[#b7d7b4] bg-[#f0f8ef] px-6 py-3 text-sm text-[#256029] dark:border-[#2f5b33] dark:bg-[#162b18] dark:text-[#a7d8aa]">
                    {flash}
                </div>
            {/if}

            <main class="px-6 py-8">
                <slot />
            </main>
        </div>
    </div>
</div>
