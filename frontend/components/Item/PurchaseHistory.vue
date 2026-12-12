<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import { toast } from "@/components/ui/sonner";
  import MdiCartPlus from "~icons/mdi/cart-plus";
  import MdiDelete from "~icons/mdi/delete";
  import MdiHistory from "~icons/mdi/history";
  import MdiOpenInNew from "~icons/mdi/open-in-new";
  import MdiPencil from "~icons/mdi/pencil";
  import BaseCard from "@/components/Base/Card.vue";
  import DateTime from "~/components/global/DateTime.vue";
  import { Badge } from "@/components/ui/badge";
  import { Button } from "@/components/ui/button";
  import { Input } from "@/components/ui/input";
  import { Label } from "@/components/ui/label";
  import { Switch } from "@/components/ui/switch";
  import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
  import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
  import { useDialog } from "@/components/ui/dialog-provider";
  import { DialogID } from "~/components/ui/dialog-provider/utils";
  import type { EntityOut, PurchaseEntryOut } from "~~/lib/api/types/data-contracts";

  const props = defineProps<{
    item: EntityOut;
  }>();

  const emit = defineEmits<{
    updated: [];
  }>();

  const { t } = useI18n();
  const api = useUserApi();
  const confirm = useConfirm();
  const { openDialog, closeDialog } = useDialog();

  const formatCurrency = ref<(v: number | string) => string>(v => String(v));
  onMounted(async () => {
    formatCurrency.value = await useFormatCurrency();
  });

  const { data: purchases, refresh } = useAsyncData(
    () => `item_purchases_${props.item.id}`,
    async () => {
      if (!props.item.id) return null;
      const { data, error } = await api.items.getPurchases(props.item.id);
      if (error || !data) return null;
      return data;
    },
    { watch: [() => props.item.id] }
  );

  onServerEvent(ServerEvent.EntityMutation, () => {
    refresh();
  });

  const hasExistingPurchaseInfo = computed(() => {
    return Boolean(
      props.item.purchasePrice > 0 || props.item.purchaseFrom || validDate(props.item.purchaseDate)
    );
  });

  const canSeedExisting = computed(() => {
    return (purchases.value?.purchaseCount ?? 0) === 0 && hasExistingPurchaseInfo.value;
  });

  function resolveOrderUrl(entry: Pick<PurchaseEntryOut, "purchaseUrl" | "purchaseFrom">): string | null {
    const raw = entry.purchaseUrl?.trim();
    if (raw && (raw.startsWith("https://") || raw.startsWith("http://"))) {
      return raw;
    }
    const vendor = (entry.purchaseFrom || "").toLowerCase();
    if (vendor.includes("aliexpress")) {
      return "https://www.aliexpress.com/p/order/index.html";
    }
    if (vendor.includes("amazon")) {
      return "https://www.amazon.co.jp/gp/your-account/order-history";
    }
    return null;
  }

  const editingEntryId = ref<string | null>(null);
  const saving = ref(false);
  const form = reactive({
    quantity: 1,
    unitPrice: 0,
    purchaseDate: "",
    purchaseFrom: "",
    sku: "",
    orderNumber: "",
    purchaseUrl: "",
    notes: "",
    addToStock: true,
    seedExisting: true,
  });

  function toDateInputValue(dateVal?: Date | string): string {
    if (!dateVal) return "";
    const d = new Date(dateVal);
    if (Number.isNaN(d.getTime())) return "";
    return d.toISOString().slice(0, 10);
  }

  function openAddModal() {
    editingEntryId.value = null;
    form.quantity = 1;
    form.unitPrice = props.item.purchasePrice || 0;
    form.purchaseDate = new Date().toISOString().slice(0, 10);
    form.purchaseFrom = "";
    form.sku = "";
    form.orderNumber = "";
    form.purchaseUrl = "";
    form.notes = "";
    form.addToStock = true;
    form.seedExisting = canSeedExisting.value;
    openDialog(DialogID.AddPurchaseEntry);
  }

  function openEditModal(entry: PurchaseEntryOut) {
    editingEntryId.value = entry.id;
    form.quantity = entry.quantity;
    form.unitPrice = entry.unitPrice;
    form.purchaseDate = toDateInputValue(entry.purchaseDate);
    form.purchaseFrom = entry.purchaseFrom || "";
    form.sku = entry.sku || "";
    form.orderNumber = entry.orderNumber || "";
    form.purchaseUrl = entry.purchaseUrl || "";
    form.notes = entry.notes || "";
    form.addToStock = true;
    form.seedExisting = false;
    openDialog(DialogID.AddPurchaseEntry);
  }

  async function submitPurchase() {
    if (saving.value) return;
    saving.value = true;

    if (editingEntryId.value) {
      const { data, error, status } = await api.items.updatePurchase(editingEntryId.value, {
        quantity: Math.max(0.01, Number(form.quantity) || 1),
        unitPrice: Math.max(0, Number(form.unitPrice) || 0),
        purchaseDate: form.purchaseDate || undefined,
        purchaseFrom: form.purchaseFrom.trim(),
        sku: form.sku.trim(),
        orderNumber: form.orderNumber.trim(),
        purchaseUrl: form.purchaseUrl.trim(),
        notes: form.notes.trim(),
        adjustStock: form.addToStock,
      });

      saving.value = false;
      if (error || !data) {
        if (status === 409) {
          toast.error(t("purchases.toast.duplicate_order"));
        } else {
          toast.error(t("purchases.toast.update_failed"));
        }
        return;
      }

      purchases.value = data;
      closeDialog(DialogID.AddPurchaseEntry);
      toast.success(t("purchases.toast.updated"));
      emit("updated");
      return;
    }

    const { data, error, status } = await api.items.createPurchase(props.item.id, {
      quantity: Math.max(0.01, Number(form.quantity) || 1),
      unitPrice: Math.max(0, Number(form.unitPrice) || 0),
      purchaseDate: form.purchaseDate || undefined,
      purchaseFrom: form.purchaseFrom.trim(),
      sku: form.sku.trim(),
      orderNumber: form.orderNumber.trim(),
      purchaseUrl: form.purchaseUrl.trim(),
      notes: form.notes.trim(),
      addToStock: form.addToStock,
      seedExisting: canSeedExisting.value && form.seedExisting,
    });

    saving.value = false;
    if (error || !data) {
      if (status === 409) {
        toast.error(t("purchases.toast.duplicate_order"));
      } else {
        toast.error(t("purchases.toast.create_failed"));
      }
      return;
    }

    purchases.value = data;
    closeDialog(DialogID.AddPurchaseEntry);
    toast.success(t("purchases.toast.created"));
    emit("updated");
  }

  async function deleteEntry(entryId: string) {
    const { isCanceled } = await confirm.open(t("purchases.confirm_delete"));
    if (isCanceled) return;

    const { error } = await api.items.deletePurchase(entryId, true);
    if (error) {
      toast.error(t("purchases.toast.delete_failed"));
      return;
    }

    toast.success(t("purchases.toast.deleted"));
    await refresh();
    emit("updated");
  }
</script>

<template>
  <Dialog :dialog-id="DialogID.AddPurchaseEntry">
    <DialogContent>
      <DialogHeader>
        <DialogTitle>
          {{ editingEntryId ? $t("purchases.modal_edit_title") : $t("purchases.modal_title") }}
        </DialogTitle>
      </DialogHeader>
      <form class="flex flex-col gap-3" @submit.prevent="submitPurchase">
        <div class="grid grid-cols-2 gap-3">
          <div class="flex flex-col gap-1">
            <Label for="purchase-qty">{{ $t("purchases.fields.quantity") }}</Label>
            <Input id="purchase-qty" v-model.number="form.quantity" type="number" min="0.01" step="any" required />
          </div>
          <div class="flex flex-col gap-1">
            <Label for="purchase-price">{{ $t("purchases.fields.unit_price") }}</Label>
            <Input id="purchase-price" v-model.number="form.unitPrice" type="number" min="0" step="any" />
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div class="flex flex-col gap-1">
            <Label for="purchase-date">{{ $t("purchases.fields.date") }}</Label>
            <Input id="purchase-date" v-model="form.purchaseDate" type="date" />
          </div>
          <div class="flex flex-col gap-1">
            <Label for="purchase-vendor">{{ $t("purchases.fields.vendor") }}</Label>
            <Input id="purchase-vendor" v-model="form.purchaseFrom" maxlength="255" />
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div class="flex flex-col gap-1">
            <Label for="purchase-sku">{{ $t("purchases.fields.sku") }}</Label>
            <Input id="purchase-sku" v-model="form.sku" maxlength="255" placeholder="ESP32-C3 5PCS" />
          </div>
          <div class="flex flex-col gap-1">
            <Label for="purchase-order-number">{{ $t("purchases.fields.order_number") }}</Label>
            <Input id="purchase-order-number" v-model="form.orderNumber" maxlength="255" />
          </div>
        </div>

        <div class="flex flex-col gap-1">
          <Label for="purchase-url">{{ $t("purchases.fields.purchase_url") }}</Label>
          <Input
            id="purchase-url"
            v-model="form.purchaseUrl"
            type="url"
            maxlength="2048"
            placeholder="https://www.aliexpress.com/p/order/detail.html?orderId=..."
          />
        </div>

        <div class="flex flex-col gap-1">
          <Label for="purchase-notes">{{ $t("purchases.fields.notes") }}</Label>
          <Input id="purchase-notes" v-model="form.notes" maxlength="1000" />
        </div>

        <div class="flex items-center gap-2 pt-1">
          <Switch id="add-to-stock" v-model="form.addToStock" />
          <Label for="add-to-stock" class="cursor-pointer text-sm">
            {{ editingEntryId ? $t("purchases.fields.adjust_stock") : $t("purchases.fields.add_to_stock") }}
          </Label>
        </div>

        <div v-if="!editingEntryId && canSeedExisting" class="flex items-center gap-2">
          <Switch id="seed-existing" v-model="form.seedExisting" />
          <Label for="seed-existing" class="cursor-pointer text-sm">{{ $t("purchases.fields.seed_existing") }}</Label>
        </div>

        <DialogFooter class="pt-2">
          <Button type="button" variant="outline" @click="closeDialog(DialogID.AddPurchaseEntry)">
            {{ $t("global.cancel") }}
          </Button>
          <Button type="submit" :loading="saving">
            {{ $t("global.save") }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>

  <BaseCard collapsable>
    <template #title>
      <div class="flex flex-wrap items-center gap-2">
        <MdiHistory class="size-5 text-primary" />
        <span>{{ $t("purchases.title") }}</span>
        <Badge v-if="purchases && purchases.purchaseCount > 0" variant="secondary">
          {{
            $t("purchases.summary", {
              count: purchases.purchaseCount,
              total: purchases.totalQuantity,
              avg: formatCurrency(purchases.averageUnitPrice),
            })
          }}
        </Badge>
      </div>
    </template>

    <template #title-actions>
      <div class="mt-2 flex justify-end">
        <Button size="sm" variant="outline" @click="openAddModal">
          <MdiCartPlus class="mr-1.5 size-4" />
          {{ $t("purchases.add") }}
        </Button>
      </div>
    </template>

    <div class="border-t px-4 py-4 sm:px-6">
      <div v-if="purchases && purchases.entries.length > 0" class="overflow-x-auto">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{{ $t("purchases.fields.date") }}</TableHead>
              <TableHead>{{ $t("purchases.fields.vendor") }}</TableHead>
              <TableHead>{{ $t("purchases.fields.sku") }}</TableHead>
              <TableHead>{{ $t("purchases.fields.order_number") }}</TableHead>
              <TableHead class="text-right">{{ $t("purchases.fields.quantity") }}</TableHead>
              <TableHead class="text-right">{{ $t("purchases.fields.unit_price") }}</TableHead>
              <TableHead class="text-right">{{ $t("purchases.fields.total") }}</TableHead>
              <TableHead>{{ $t("purchases.fields.notes") }}</TableHead>
              <TableHead class="w-20" />
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="entry in purchases.entries" :key="entry.id">
              <TableCell>
                <DateTime v-if="entry.purchaseDate" :date="entry.purchaseDate" />
                <span v-else class="text-muted-foreground">—</span>
              </TableCell>
              <TableCell>{{ entry.purchaseFrom || "—" }}</TableCell>
              <TableCell class="text-sm">{{ entry.sku || "—" }}</TableCell>
              <TableCell class="text-sm">
                <a
                  v-if="resolveOrderUrl(entry)"
                  :href="resolveOrderUrl(entry)!"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="inline-flex items-center gap-1 text-primary hover:underline"
                >
                  <span>{{ entry.orderNumber || $t("purchases.order_detail_link") }}</span>
                  <MdiOpenInNew class="size-3.5 shrink-0" />
                </a>
                <span v-else>{{ entry.orderNumber || "—" }}</span>
              </TableCell>
              <TableCell class="text-right">{{ entry.quantity }}</TableCell>
              <TableCell class="text-right">{{ formatCurrency(entry.unitPrice) }}</TableCell>
              <TableCell class="text-right font-medium">{{ formatCurrency(entry.totalPrice) }}</TableCell>
              <TableCell class="text-sm text-muted-foreground">{{ entry.notes || "" }}</TableCell>
              <TableCell>
                <div class="flex items-center justify-end gap-1">
                  <Button type="button" variant="ghost" size="icon" @click="openEditModal(entry)">
                    <MdiPencil class="size-4" />
                  </Button>
                  <Button type="button" variant="ghost" size="icon" @click="deleteEntry(entry.id)">
                    <MdiDelete class="size-4 text-destructive" />
                  </Button>
                </div>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
      <p v-else class="text-sm text-muted-foreground">
        {{ $t("purchases.empty") }}
      </p>
    </div>
  </BaseCard>
</template>
