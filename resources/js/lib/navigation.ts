import type { NavGroup } from '../types';

export const navigation: NavGroup[] = [
    {
        label: 'Ringkasan',
        items: [
            { label: 'Dashboard', href: '/dashboard' },
            { label: 'Modul', href: '/modules' },
        ],
    },
    {
        label: 'Master Data',
        items: [
            { label: 'Customers', href: '/master/customers' },
            { label: 'Suppliers', href: '/master/suppliers' },
            { label: 'Items', href: '/master/items' },
        ],
    },
    {
        label: 'Penjualan',
        items: [
            { label: 'Quotations', href: '/sales/quotations' },
            { label: 'Contracts', href: '/sales/contracts' },
        ],
    },
    {
        label: 'Pengadaan',
        items: [
            { label: 'Purchase Requests', href: '/procurement/purchase-requests' },
            { label: 'Purchase Orders', href: '/procurement/purchase-orders' },
        ],
    },
    {
        label: 'Operasional',
        items: [
            { label: 'Stock Movements', href: '/inventory/stock-movements' },
            { label: 'Assets', href: '/asset/assets' },
        ],
    },
    {
        label: 'HR & Keuangan',
        items: [
            { label: 'Employees', href: '/hcga/employees' },
            { label: 'Leave Requests', href: '/hcga/leave-requests' },
            { label: 'Journals', href: '/accfin/journals' },
        ],
    },
    {
        label: 'Proyek & Admin',
        items: [
            { label: 'Tasks', href: '/projects/tasks' },
            { label: 'BAST', href: '/projects/basts' },
            { label: 'Roles', href: '/admin/roles' },
            { label: 'Reports', href: '/admin/reports' },
        ],
    },
];
