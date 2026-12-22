<script lang="ts">
    import { useForm } from '@inertiajs/svelte';
    import AppLayout from '../../../components/AppLayout.svelte';
    import FormCard from '../../../components/FormCard.svelte';
    import SelectField from '../../../components/SelectField.svelte';
    import TextField from '../../../components/TextField.svelte';
    import type { Item } from '../../../types';

    export let items: Item[] = [];

    const itemOptions = items.map((item) => ({ value: item.id, label: `${item.code} — ${item.name}` }));
    const movementOptions = [
        { value: 'in', label: 'Masuk' },
        { value: 'out', label: 'Keluar' },
        { value: 'adjustment', label: 'Penyesuaian' },
    ];

    const form = useForm({
        number: '',
        item_id: 0,
        warehouse: '',
        movement: 'in',
        quantity: 0,
        reference: '',
    });

    function submit() {
        form.post('/inventory/stock-movements');
    }
</script>

<AppLayout title="Tambah Pergerakan Stok" subtitle="Inventory / Stock Movements">
    <FormCard
        title="Data pergerakan stok"
        description="Catat barang masuk, keluar, atau penyesuaian."
        backHref="/inventory/stock-movements"
        submitLabel="Simpan Pergerakan"
        processing={form.processing}
        {submit}
    >
        <TextField label="Nomor" bind:value={form.number} error={form.errors.number} required placeholder="SM-2026-001" />
        <SelectField label="Item" bind:value={form.item_id} options={itemOptions} error={form.errors.item_id} required />
        <TextField label="Gudang" bind:value={form.warehouse} error={form.errors.warehouse} required />
        <SelectField label="Jenis" bind:value={form.movement} options={movementOptions} error={form.errors.movement} required />
        <TextField label="Kuantitas" type="number" bind:value={form.quantity} error={form.errors.quantity} required />
        <TextField label="Referensi" bind:value={form.reference} error={form.errors.reference} />
    </FormCard>
</AppLayout>
