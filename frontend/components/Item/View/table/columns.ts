import type { Column, ColumnDef } from "@tanstack/vue-table";
import { h } from "vue";
import DropdownAction from "./data-table-dropdown.vue";
import { ArrowDown, ArrowUpDown, Check, ExternalLink, X } from "lucide-vue-next";
import Button from "~/components/ui/button/Button.vue";
import Checkbox from "~/components/Form/Checkbox.vue";
import type { EntitySummary } from "~/lib/api/types/data-contracts";

import Currency from "~/components/global/Currency.vue";
import DateTime from "~/components/global/DateTime.vue";
import { useUserApi } from "~~/composables/use-api";
import { cn } from "~/lib/utils";

function resolveOrderUrl(item: Pick<EntitySummary, "purchaseUrl" | "purchaseFrom">): string | null {
  const raw = item.purchaseUrl?.trim();
  if (raw && (raw.startsWith("https://") || raw.startsWith("http://"))) {
    return raw;
  }
  const vendor = (item.purchaseFrom || "").toLowerCase();
  if (vendor.includes("aliexpress")) {
    return "https://www.aliexpress.com/p/order/index.html";
  }
  if (vendor.includes("amazon")) {
    return "https://www.amazon.co.jp/gp/your-account/order-history";
  }
  return null;
}

/**
 * Create columns with i18n support.
 * Pass `t` from useI18n() when creating the columns in your component.
 */
export function makeColumns({
  t,
  refresh,
  disableSort,
}: {
  t: (key: string) => string;
  refresh?: () => void;
  disableSort?: boolean;
}): ColumnDef<EntitySummary>[] {
  const api = useUserApi();
  const sortable = (column: Column<EntitySummary, unknown>, key: string) => {
    const sortState = column.getIsSorted(); // 'asc' | 'desc' | false
    if (!sortState) {
      // show the neutral up/down icon when not sorted
      return [t(key), h(ArrowUpDown, { class: cn(["ml-2 h-4 w-4 opacity-40", disableSort && "opacity-0"]) })];
    }
    // show a single arrow that points up for asc (rotate-180) and down for desc
    return [
      t(key),
      h(ArrowDown, {
        class: cn([
          "ml-2 h-4 w-4 transition-transform opacity-100",
          sortState === "asc" ? "rotate-180" : "",
          disableSort && "opacity-0",
        ]),
      }),
    ];
  };

  return [
    {
      id: "select",
      header: ({ table }) =>
        h(Checkbox, {
          modelValue: table.getIsAllPageRowsSelected()
            ? true
            : table.getSelectedRowModel().rows.length > 0
              ? ("indeterminate" as unknown as boolean) // :)
              : false,
          "onUpdate:modelValue": (value: boolean) => table.toggleAllPageRowsSelected(!!value),
          ariaLabel: t("components.item.view.selectable.select_all"),
        }),
      cell: ({ row }) =>
        h(Checkbox, {
          modelValue: row.getIsSelected(),
          "onUpdate:modelValue": (value: boolean) => row.toggleSelected(!!value),
          ariaLabel: t("components.item.view.selectable.select_row"),
        }),
      enableHiding: false,
    },
    {
      id: "image",
      header: () => h("span", { class: "text-sm" }, t("items.image")),
      cell: ({ row }) => {
        const item = row.original as EntitySummary;
        const src = item.imageId
          ? api.authURL(`/entities/${item.id}/attachments/${item.thumbnailId || item.imageId}`)
          : "/no-image.jpg";
        return h("img", {
          src,
          alt: item.name,
          loading: "lazy",
          class: "size-10 rounded object-cover bg-muted shrink-0",
        });
      },
    },
    {
      id: "assetId",
      accessorKey: "assetId",
      header: ({ column }) =>
        h(
          Button,
          {
            variant: "ghost",
            onClick: () => !disableSort && column.toggleSorting(column.getIsSorted() === "asc"),
          },
          () => sortable(column, "items.asset_id")
        ),
      cell: ({ row }) => h("div", { class: "text-sm" }, String(row.getValue("assetId") ?? "")),
    },
    {
      id: "name",
      accessorKey: "name",
      header: ({ column }) =>
        h(
          Button,
          {
            variant: "ghost",
            onClick: () => !disableSort && column.toggleSorting(column.getIsSorted() === "asc"),
          },
          () => sortable(column, "items.name")
        ),
      cell: ({ row }) => h("span", { class: "text-sm font-medium" }, row.getValue("name")),
    },
    {
      id: "totalStock",
      accessorKey: "totalStock",
      header: ({ column }) =>
        h(
          Button,
          {
            variant: "ghost",
            onClick: () => !disableSort && column.toggleSorting(column.getIsSorted() === "asc"),
          },
          () => sortable(column, "items.total_stock")
        ),
      cell: ({ row }) => {
        const item = row.original as EntitySummary;
        return h("div", { class: "text-center" }, String(item.totalStock ?? item.quantity ?? 0));
      },
    },
    {
      id: "usedInBuilds",
      accessorKey: "usedInBuilds",
      header: ({ column }) =>
        h(
          Button,
          {
            variant: "ghost",
            onClick: () => !disableSort && column.toggleSorting(column.getIsSorted() === "asc"),
          },
          () => sortable(column, "items.used_in_builds")
        ),
      cell: ({ row }) => {
        const item = row.original as EntitySummary;
        return h("div", { class: "text-center" }, String(item.usedInBuilds ?? 0));
      },
    },
    {
      id: "quantity",
      accessorKey: "quantity",
      header: ({ column }) =>
        h(
          Button,
          {
            variant: "ghost",
            onClick: () => !disableSort && column.toggleSorting(column.getIsSorted() === "asc"),
          },
          () => sortable(column, "items.in_stock")
        ),
      cell: ({ row }) => h("div", { class: "text-center" }, String(row.getValue("quantity") ?? "")),
    },
    {
      id: "insured",
      accessorKey: "insured",
      header: ({ column }) =>
        h(
          Button,
          {
            variant: "ghost",
            onClick: () => !disableSort && column.toggleSorting(column.getIsSorted() === "asc"),
          },
          () => sortable(column, "items.insured")
        ),
      cell: ({ row }) => {
        const val = row.getValue("insured");
        return h(
          "div",
          { class: "block mx-auto w-min" },
          val ? h(Check, { class: "h-4 w-4 text-green-500" }) : h(X, { class: "h-4 w-4 text-destructive" })
        );
      },
    },
    {
      id: "purchasePrice",
      accessorKey: "purchasePrice",
      header: ({ column }) =>
        h(
          Button,
          {
            variant: "ghost",
            onClick: () => !disableSort && column.toggleSorting(column.getIsSorted() === "asc"),
          },
          () => sortable(column, "items.purchase_price")
        ),
      cell: ({ row }) =>
        h("div", { class: "text-center" }, h(Currency, { amount: Number(row.getValue("purchasePrice")) })),
    },
    {
      id: "purchaseDate",
      accessorKey: "purchaseDate",
      header: ({ column }) =>
        h(
          Button,
          {
            variant: "ghost",
            onClick: () => !disableSort && column.toggleSorting(column.getIsSorted() === "asc"),
          },
          () => sortable(column, "purchases.fields.date")
        ),
      cell: ({ row }) => {
        const item = row.original as EntitySummary;
        const children = [
          h(DateTime, { date: row.getValue("purchaseDate") as Date, format: "short", datetimeType: "date" }),
        ];
        if (item.otherPurchaseDates && item.otherPurchaseDates.length > 0) {
          children.push(
            h(
              "div",
              { class: "text-xs text-muted-foreground mt-0.5" },
              `${t("items.other_purchase_dates")}: ${item.otherPurchaseDates.join(", ")}`
            )
          );
        }
        return h("div", { class: "text-center text-sm" }, children);
      },
    },
    {
      id: "purchaseFrom",
      accessorKey: "purchaseFrom",
      header: ({ column }) =>
        h(
          Button,
          {
            variant: "ghost",
            onClick: () => !disableSort && column.toggleSorting(column.getIsSorted() === "asc"),
          },
          () => sortable(column, "purchases.fields.vendor")
        ),
      cell: ({ row }) => h("div", { class: "text-sm" }, String(row.getValue("purchaseFrom") ?? "")),
    },
    {
      id: "orderNumber",
      accessorKey: "orderNumber",
      header: ({ column }) =>
        h(
          Button,
          {
            variant: "ghost",
            onClick: () => !disableSort && column.toggleSorting(column.getIsSorted() === "asc"),
          },
          () => sortable(column, "purchases.fields.order_number")
        ),
      cell: ({ row }) => {
        const item = row.original as EntitySummary;
        const url = resolveOrderUrl(item);
        const label = item.orderNumber || (item.purchaseUrl ? t("purchases.order_detail_link") : "");
        if (url && label) {
          return h(
            "a",
            {
              href: url,
              target: "_blank",
              rel: "noopener noreferrer",
              class: "inline-flex items-center gap-1 text-sm text-primary hover:underline",
              onClick: (e: MouseEvent) => e.stopPropagation(),
            },
            [label, h(ExternalLink, { class: "h-3.5 w-3.5" })]
          );
        }
        return h("div", { class: "text-sm" }, item.orderNumber ?? "");
      },
    },
    {
      id: "unitPrice",
      accessorKey: "unitPrice",
      header: ({ column }) =>
        h(
          Button,
          {
            variant: "ghost",
            onClick: () => !disableSort && column.toggleSorting(column.getIsSorted() === "asc"),
          },
          () => sortable(column, "purchases.fields.unit_price")
        ),
      cell: ({ row }) => {
        const item = row.original as EntitySummary;
        return h("div", { class: "text-center" }, h(Currency, { amount: Number(item.unitPrice ?? item.purchasePrice ?? 0) }));
      },
    },
    {
      id: "totalSpent",
      accessorKey: "totalSpent",
      header: ({ column }) =>
        h(
          Button,
          {
            variant: "ghost",
            onClick: () => !disableSort && column.toggleSorting(column.getIsSorted() === "asc"),
          },
          () => sortable(column, "purchases.fields.total")
        ),
      cell: ({ row }) => {
        const item = row.original as EntitySummary;
        return h("div", { class: "text-center" }, h(Currency, { amount: Number(item.totalSpent ?? 0) }));
      },
    },
    {
      id: "location",
      accessorKey: "location",
      header: ({ column }) =>
        h(
          Button,
          {
            variant: "ghost",
            onClick: () => !disableSort && column.toggleSorting(column.getIsSorted() === "asc"),
          },
          () => sortable(column, "items.location")
        ),
      cell: ({ row }) => {
        const item = row.original as EntitySummary;
        const loc = item.location || item.parent;
        if (loc) {
          // The parent can be an item, which lives under /item, not /location.
          const type = loc.entityType?.isLocation === false ? "item" : "location";
          return h("a", { href: `/${type}/${loc.id}`, class: "hover:underline text-sm" }, loc.name);
        }
        return h("div", { class: "text-sm text-muted-foreground" }, "");
      },
    },
    {
      id: "archived",
      accessorKey: "archived",
      header: ({ column }) =>
        h(
          Button,
          {
            variant: "ghost",
            onClick: () => !disableSort && column.toggleSorting(column.getIsSorted() === "asc"),
          },
          () => sortable(column, "items.archived")
        ),
      cell: ({ row }) => {
        const val = row.getValue("archived");
        return h(
          "div",
          { class: "block mx-auto w-min" },
          val ? h(Check, { class: "h-4 w-4 text-green-500" }) : h(X, { class: "h-4 w-4 text-destructive" })
        );
      },
    },
    {
      id: "createdAt",
      accessorKey: "createdAt",
      header: ({ column }) =>
        h(
          Button,
          {
            variant: "ghost",
            onClick: () => !disableSort && column.toggleSorting(column.getIsSorted() === "asc"),
          },
          () => sortable(column, "items.created_at")
        ),
      cell: ({ row }) =>
        h(
          "div",
          { class: "text-center text-sm" },
          h(DateTime, { date: row.getValue("createdAt") as Date, datetimeType: "date" })
        ),
    },
    {
      id: "updatedAt",
      accessorKey: "updatedAt",
      header: ({ column }) =>
        h(
          Button,
          {
            variant: "ghost",
            onClick: () => !disableSort && column.toggleSorting(column.getIsSorted() === "asc"),
          },
          () => sortable(column, "items.updated_at")
        ),
      cell: ({ row }) =>
        h(
          "div",
          { class: "text-center text-sm" },
          h(DateTime, { date: row.getValue("updatedAt") as Date, datetimeType: "date" })
        ),
    },
    {
      id: "actions",
      enableHiding: false,
      header: ({ table }) => {
        const selectedCount = table.getSelectedRowModel().rows.length;
        return h(
          "div",
          {
            class: [
              "relative inline-flex items-center",
              selectedCount === 0 ? "opacity-50 pointer-events-none" : "",
            ].join(" "),
          },
          [
            h(DropdownAction, {
              multi: {
                items: table.getSelectedRowModel().rows,
                columns: table.getAllColumns(),
              },
              onExpand: () => {
                table.getSelectedRowModel().rows.forEach(row => row.toggleExpanded());
              },
              view: "table",
              onRefresh: () => refresh?.(),
              table,
            }),
            selectedCount > 0 &&
              h(
                "span",
                {
                  class: "-right-1 -top-1 absolute flex size-4",
                },
                h(
                  "span",
                  {
                    class:
                      "relative flex size-4 items-center justify-center rounded-full bg-primary p-1 text-primary-foreground text-xs pointer-events-none whitespace-nowrap",
                  },
                  String(selectedCount)
                )
              ),
          ]
        );
      },
      cell: ({ row, table }) => {
        const item = row.original;
        return h(
          "div",
          { class: "relative" },
          h(DropdownAction, {
            item,
            onExpand: row.toggleExpanded,
            view: "table",
            onRefresh: () => refresh?.(),
            table,
          })
        );
      },
    },
  ];
}
