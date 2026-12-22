<script lang="ts">
    import { Link, router } from '@inertiajs/svelte';
    import AppLayout from '../../../components/AppLayout.svelte';
    import DetailList from '../../../components/DetailList.svelte';
    import type { CanProps, Customer } from '../../../types';

    export let item: Customer;
    export let can: CanProps = {};

    const details = [
        { label: 'ID', value: item.id },
        { label: 'Kode', value: item.code },
        { label: 'Nama', value: item.name },
        { label: 'Email', value: item.email },
        { label: 'Telepon', value: item.phone },
        { label: 'Status', value: item.is_active ? 'Aktif' : 'Nonaktif' },
        { label: 'Dibuat', value: item.created_at },
        { label: 'Diperbarui', value: item.updated_at },
    ];

    function destroy() {
        if (!window.confirm(`Hapus customer ${item.name}?`)) return;
        router.delete(`/master/customers/${item.id}`, { preserveScroll: true });
    }
</script>

<AppLayout title={item.name} subtitle={`Customer · ${item.code}`}>
    <svelte:fragment slot="actions">
        <Link href="/master/customers" class="rounded-sm border border-[#19140035] px-4 py-2 text-sm dark:border-[#3E3E3A]">
            Kembali
        </Link>
        {#if can.manage}
            <Link
                href={`/master/customers/${item.id}/edit`}
                class="rounded-sm border border-black bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white hover:bg-black dark:border-[#eeeeec] dark:bg-[#eeeeec] dark:text-[#1C1C1A]"
            >
                Edit
            </Link>
        {/if}
    </svelte:fragment>

    <div class="max-w-2xl space-y-4">
        <DetailList items={details} />
        {#if can.manage}
            <button type="button" on:click={destroy} class="text-sm text-[#d4351c] hover:underline">Hapus customer</button>
        {/if}
    </div>
</AppLayout>
