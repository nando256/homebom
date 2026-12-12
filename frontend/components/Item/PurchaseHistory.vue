<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import { toast } from "@/components/ui/sonner";
  import MdiCartPlus from "~icons/mdi/cart-plus";
  import MdiDelete from "~icons/mdi/delete";
  import MdiHistory from "~icons/mdi/history";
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
  import type { EntityOut } from "~~/lib/api/types/data-contracts";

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

  const saving = ref(false);
  const form = reactive({
    quantity: 1,
    unitPrice: 0,
    purchaseDate: "",
    purchaseFrom: "",
    notes: "",
    addToStock: true,
    seedExisting: true,
  });

  function openAddModal() {
    form.quantity = 1;
    form.unitPrice = props.item.purchasePrice || 0;
    form.purchaseDate = new Date().toISOString().slice(0, 10);
    form.purchaseFrom = "";
    form.notes = "";
    form.addToStock = true;
    form.seedExisting = canSeedExisting.value;
    openDialog(DialogID.AddPurchaseEntry);
  }

  async function submitPurchase() {
    if (saving.value) return;
    saving.value = true;

    const { data, error } = await api.items.createPurchase(props.item.id, {
      quantity: Math.max(0.01, Number(form.quantity) || 1),
      unitPrice: Math.max(0, Number(form.unitPrice) || 0),
      purchaseDate: form.purchaseDate || undefined,
      purchaseFrom: form.purchaseFrom.trim(),
      notes: form.notes.trim(),
      addToStock: form.addToStock,
      seedExisting: canSeedExisting.value && form.seedExisting,
    });

    saving.value = false;
    if (error || !data) {
      toast.error(t("purchases.toast.create_failed"));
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
        <DialogTitle>{{ $t("purchases.modal_title") }}</DialogTitle>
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

        <div class="flex flex-col gap-1">
          <Label for="purchase-notes">{{ $t("purchases.fields.notes") }}</Label>
          <Input id="purchase-notes" v-model="form.notes" maxlength="1000" />
        </div>

        <div class="flex items-center gap-2 pt-1">
          <Switch id="add-to-stock" v-model="form.addToStock" />
          <Label for="add-to-stock" class="cursor-pointer text-sm">{{ $t("purchases.fields.add_to_stock") }}</Label>
        </div>

        <div v-if="canSeedExisting" class="flex items-center gap-2">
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
              <TableHead class="text-right">{{ $t("purchases.fields.quantity") }}</TableHead>
              <TableHead class="text-right">{{ $t("purchases.fields.unit_price") }}</TableHead>
              <TableHead class="text-right">{{ $t("purchases.fields.total") }}</TableHead>
              <TableHead>{{ $t("purchases.fields.notes") }}</TableHead>
              <TableHead class="w-10" />
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="entry in purchases.entries" :key="entry.id">
              <TableCell>
                <DateTime v-if="entry.purchaseDate" :date="entry.purchaseDate" />
                <span v-else class="text-muted-foreground">—</span>
              </TableCell>
              <TableCell>{{ entry.purchaseFrom || "—" }}</TableCell>
              <TableCell class="text-right">{{ entry.quantity }}</TableCell>
              <TableCell class="text-right">{{ formatCurrency(entry.unitPrice) }}</TableCell>
              <TableCell class="text-right font-medium">{{ formatCurrency(entry.totalPrice) }}</TableCell>
              <TableCell class="text-sm text-muted-foreground">{{ entry.notes || "" }}</TableCell>
              <TableCell>
                <Button type="button" variant="ghost" size="icon" @click="deleteEntry(entry.id)">
                  <MdiDelete class="size-4 text-destructive" />
                </Button>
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
