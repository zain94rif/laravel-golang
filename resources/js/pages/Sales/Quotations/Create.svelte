<script lang="ts">
    import { useForm } from '@inertiajs/svelte';
    import AppLayout from '../../../components/AppLayout.svelte';
    import FormCard from '../../../components/FormCard.svelte';
    import SelectField from '../../../components/SelectField.svelte';
    import TextField from '../../../components/TextField.svelte';
    import type { Customer } from '../../../types';

    export let customers: Customer[] = [];

    const statusOptions = [
        { value: 'draft', label: 'Draft' },
        { value: 'sent', label: 'Dikirim' },
        { value: 'approved', label: 'Disetujui' },
        { value: 'rejected', label: 'Ditolak' },
    ];

    const customerOptions = customers.map((customer) => ({ value: customer.id, label: `${customer.code} — ${customer.name}` }));

    const form = useForm({
        number: '',
        customer_id: 0,
        status: 'draft',
        total: 0,
    });

    function submit() {
        form.post('/sales/quotations');
    }
</script>

<AppLayout title="Tambah Quotation" subtitle="Sales / Quotations">
    <FormCard
        title="Data quotation"
        description="Buat penawaran untuk pelanggan."
        backHref="/sales/quotations"
        submitLabel="Simpan Quotation"
        processing={form.processing}
        {submit}
    >
        <TextField label="Nomor" bind:value={form.number} error={form.errors.number} required placeholder="QT-2026-002" />
        <SelectField
            label="Customer"
            bind:value={form.customer_id}
            options={customerOptions}
            error={form.errors.customer_id}
            required
        />
        <SelectField label="Status" bind:value={form.status} options={statusOptions} error={form.errors.status} required />
        <TextField label="Total" type="number" bind:value={form.total} error={form.errors.total} />
    </FormCard>
</AppLayout>
