<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import { toast } from "@/components/ui/sonner";
  import MdiArrowLeft from "~icons/mdi/arrow-left";
  import MdiContentSave from "~icons/mdi/content-save";
  import MdiDelete from "~icons/mdi/delete";
  import MdiHammerWrench from "~icons/mdi/hammer-wrench";
  import MdiPackageDown from "~icons/mdi/package-down";
  import MdiPackageUp from "~icons/mdi/package-up";
  import MdiPlus from "~icons/mdi/plus";
  import MdiAlertCircleOutline from "~icons/mdi/alert-circle-outline";
  import MdiCheckCircleOutline from "~icons/mdi/check-circle-outline";
  import BaseContainer from "@/components/Base/Container.vue";
  import DateTime from "~/components/global/DateTime.vue";
  import ItemSelector from "~/components/Item/Selector.vue";
  import BuildStatusBadge from "~/components/Build/StatusBadge.vue";
  import { Button } from "@/components/ui/button";
  import { Badge } from "@/components/ui/badge";
  import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
  import { Input } from "@/components/ui/input";
  import { Label } from "@/components/ui/label";
  import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
  import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
  import { useDialog } from "@/components/ui/dialog-provider";
  import { DialogID } from "~/components/ui/dialog-provider/utils";
  import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
  } from "@/components/ui/dialog";
  import FormTextField from "~/components/Form/TextField.vue";
  import FormTextArea from "~/components/Form/TextArea.vue";
  import type { BuildItemOut, BuildOut, BuildStatus, EntitySummary } from "~~/lib/api/types/data-contracts";

  definePageMeta({
    middleware: ["auth"],
  });

  const { t } = useI18n();
  const route = useRoute();
  const api = useUserApi();
  const confirm = useConfirm();
  const { openDialog, closeDialog } = useDialog();

  const buildId = computed<string>(() => route.params.id as string);

  const formatCurrency = ref<(v: number | string) => string>(v => String(v));
  onMounted(async () => {
    formatCurrency.value = await useFormatCurrency();
  });

  const saving = ref(false);
  const acting = ref(false);
  const uploadingImage = ref(false);
  const imageInputRef = ref<HTMLInputElement | null>(null);

  const form = reactive({
    name: "",
    description: "",
    status: "draft" as BuildStatus,
    items: [] as BuildItemOut[],
  });

  function syncFromBuild(b: BuildOut) {
    form.name = b.name;
    form.description = b.description;
    form.status = b.status;
    form.items = b.items.map(i => ({ ...i }));
  }

  const { data: build, refresh } = useAsyncData(
    () => `build_${buildId.value}`,
    async () => {
      const { data, error } = await api.builds.get(buildId.value);
      if (error || !data) {
        toast.error(t("builds.toast.load_one_failed"));
        navigateTo("/builds");
        return null;
      }
      syncFromBuild(data);
      return data;
    },
    { watch: [buildId] }
  );

  useHead({
    title: computed(() => (build.value ? `HomeBox | ${build.value.name}` : `HomeBox | ${t("builds.title")}`)),
  });

  onServerEvent(ServerEvent.EntityMutation, () => {
    refresh();
  });

  const isConsumed = computed(() => Boolean(build.value?.stockConsumed));

  const buildImageUrl = computed(() => {
    if (!build.value?.hasImage) return "/no-image.jpg";
    const ver = build.value.imageUpdatedAt ? `?v=${encodeURIComponent(String(build.value.imageUpdatedAt))}` : "";
    return api.authURL(`/builds/${build.value.id}/image${ver}`);
  });

  function partImageUrl(item: BuildItemOut) {
    return item.imageId
      ? api.authURL(`/entities/${item.itemId}/attachments/${item.thumbnailId || item.imageId}`)
      : "/no-image.jpg";
  }

  async function onImageSelected(e: Event) {
    const input = e.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!file || !build.value) return;
    uploadingImage.value = true;
    const { data, error } = await api.builds.uploadImage(build.value.id, file);
    uploadingImage.value = false;
    input.value = "";
    if (error || !data) {
      toast.error(t("builds.toast.image_upload_failed"));
      return;
    }
    build.value = data;
    toast.success(t("builds.toast.image_uploaded"));
  }

  async function deleteBuildImage() {
    if (!build.value?.hasImage) return;
    uploadingImage.value = true;
    const { data, error } = await api.builds.deleteImage(build.value.id);
    uploadingImage.value = false;
    if (error || !data) {
      toast.error(t("builds.toast.image_delete_failed"));
      return;
    }
    build.value = data;
    toast.success(t("builds.toast.image_deleted"));
  }

  // Computed live BOM totals based on edited quantities
  const computedItems = computed(() => {
    return form.items.map(item => {
      const qty = Math.max(1, Math.floor(Number(item.quantity) || 1));
      const available = item.available ?? item.inStock;
      const shortage = Math.max(0, qty - available);
      const lineTotal = qty * item.unitPrice;
      return {
        ...item,
        available,
        quantity: qty,
        shortage,
        lineTotal,
      };
    });
  });

  const totalCost = computed(() => computedItems.value.reduce((sum, i) => sum + i.lineTotal, 0));
  const totalPartQuantity = computed(() => computedItems.value.reduce((sum, i) => sum + i.quantity, 0));
  const shortageCount = computed(() => computedItems.value.filter(i => i.shortage > 0).length);
  const hasShortage = computed(() => shortageCount.value > 0);
  const buildableCount = computed(() => {
    if (computedItems.value.length === 0) return 0;
    return computedItems.value.reduce((minVal, i) => {
      const possible = i.quantity > 0 && i.available > 0 ? Math.floor(i.available / i.quantity) : 0;
      return Math.min(minVal, possible);
    }, Number.MAX_SAFE_INTEGER);
  });

  // Part selector state
  const {
    query: partQuery,
    results: partResults,
    isLoading: partSearching,
    triggerSearch: triggerPartSearch,
  } = useItemSearch(api);

  const selectedPart = ref<EntitySummary | null>(null);
  const newPartQty = ref(1);
  const newPartNotes = ref("");

  const excludedSelectorItems = computed(() =>
    form.items.map(i => ({ id: i.itemId }) as unknown as Record<string, unknown>)
  );

  function addPart() {
    if (isConsumed.value) return;
    if (!selectedPart.value) {
      toast.error(t("builds.toast.select_part_first"));
      return;
    }
    const existing = form.items.find(i => i.itemId === selectedPart.value!.id);
    if (existing) {
      toast.error(t("builds.toast.duplicate_part"));
      return;
    }

    const qty = Math.max(1, Math.floor(Number(newPartQty.value) || 1));
    const unitPrice = selectedPart.value.purchasePrice ?? 0;
    const inStock = selectedPart.value.quantity ?? 0;

    form.items.push({
      id: "",
      itemId: selectedPart.value.id,
      itemName: selectedPart.value.name,
      manufacturer: "",
      modelNumber: "",
      quantity: qty,
      inStock,
      available: inStock,
      usedInBuilds: 0,
      totalStock: inStock,
      shortage: Math.max(0, qty - inStock),
      unitPrice,
      lineTotal: qty * unitPrice,
      notes: newPartNotes.value.trim(),
      imageId: selectedPart.value.imageId ?? undefined,
      thumbnailId: selectedPart.value.thumbnailId ?? undefined,
    });

    selectedPart.value = null;
    newPartQty.value = 1;
    newPartNotes.value = "";
  }

  function removePart(index: number) {
    if (isConsumed.value) return;
    form.items.splice(index, 1);
  }

  async function saveBuild(skipShortageConfirm = false): Promise<boolean> {
    if (saving.value || !build.value) return false;

    if (!skipShortageConfirm && !isConsumed.value && hasShortage.value) {
      const { isCanceled } = await confirm.open(t("builds.confirm.save_with_shortage"));
      if (isCanceled) return false;
    }

    saving.value = true;

    const payload = {
      name: form.name.trim(),
      description: form.description.trim(),
      status: form.status,
      items: computedItems.value.map(i => ({
        itemId: i.itemId,
        quantity: i.quantity,
        notes: i.notes,
      })),
    };

    const { data, error } = await api.builds.update(build.value.id, payload);
    saving.value = false;

    if (error || !data) {
      toast.error(t("builds.toast.update_failed"));
      return false;
    }

    build.value = data;
    syncFromBuild(data);
    toast.success(t("builds.toast.updated"));
    return true;
  }

  async function consumeStock() {
    if (acting.value || !build.value) return;
    const msg = hasShortage.value ? t("builds.confirm.consume_with_shortage") : t("builds.confirm.consume");
    const { isCanceled } = await confirm.open(msg);
    if (isCanceled) return;

    const forceConsume = hasShortage.value;
    const saved = await saveBuild(true);
    if (!saved) return;

    acting.value = true;
    const { data, error } = await api.builds.consume(build.value.id, forceConsume);
    acting.value = false;

    if (error || !data) {
      toast.error(t("builds.toast.consume_failed"));
      return;
    }

    build.value = data;
    syncFromBuild(data);
    toast.success(t("builds.toast.consumed"));
  }

  async function releaseStock() {
    if (acting.value || !build.value) return;
    const { isCanceled } = await confirm.open(t("builds.confirm.release"));
    if (isCanceled) return;

    acting.value = true;
    const { data, error } = await api.builds.release(build.value.id);
    acting.value = false;

    if (error || !data) {
      toast.error(t("builds.toast.release_failed"));
      return;
    }

    build.value = data;
    syncFromBuild(data);
    toast.success(t("builds.toast.released"));
  }

  async function handleDeleteClick() {
    if (!build.value) return;
    if (build.value.stockConsumed) {
      openDialog(DialogID.DeleteConsumedBuild);
      return;
    }

    const { isCanceled } = await confirm.open(t("builds.confirm.delete"));
    if (isCanceled) return;
    await performDelete(false);
  }

  async function performDelete(releaseStockBeforeDelete: boolean) {
    if (acting.value || !build.value) return;
    acting.value = true;
    const { error } = await api.builds.delete(build.value.id, releaseStockBeforeDelete);
    acting.value = false;
    closeDialog(DialogID.DeleteConsumedBuild);

    if (error) {
      toast.error(t("builds.toast.delete_failed"));
      return;
    }

    toast.success(t("builds.toast.deleted"));
    navigateTo("/builds");
  }
</script>

<template>
  <BaseContainer v-if="build">
    <Dialog :dialog-id="DialogID.DeleteConsumedBuild">
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{{ $t("builds.confirm.delete_consumed_title") }}</DialogTitle>
          <DialogDescription>
            {{ $t("builds.confirm.delete_consumed_description") }}
          </DialogDescription>
        </DialogHeader>
        <DialogFooter class="flex flex-wrap gap-2">
          <Button variant="outline" @click="closeDialog(DialogID.DeleteConsumedBuild)">
            {{ $t("global.cancel") }}
          </Button>
          <Button variant="destructive" :loading="acting" @click="performDelete(false)">
            {{ $t("builds.actions.delete_keep") }}
          </Button>
          <Button :loading="acting" @click="performDelete(true)">
            {{ $t("builds.actions.delete_restore") }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
      <Button variant="ghost" size="sm" as-child>
        <NuxtLink to="/builds">
          <MdiArrowLeft class="mr-1 size-4" />
          {{ $t("builds.title") }}
        </NuxtLink>
      </Button>

      <div class="flex flex-wrap items-center gap-2">
        <Button variant="outline" :loading="saving" @click="saveBuild()">
          <MdiContentSave class="mr-1.5 size-4" />
          {{ $t("builds.actions.save") }}
        </Button>

        <Button
          v-if="!isConsumed"
          :disabled="computedItems.length === 0"
          :loading="acting"
          @click="consumeStock"
        >
          <MdiPackageDown class="mr-1.5 size-4" />
          {{ $t("builds.actions.consume") }}
        </Button>

        <Button v-else variant="secondary" :loading="acting" @click="releaseStock">
          <MdiPackageUp class="mr-1.5 size-4" />
          {{ $t("builds.actions.release") }}
        </Button>

        <Button variant="destructive" size="icon" :aria-label="$t('builds.actions.delete')" @click="handleDeleteClick">
          <MdiDelete class="size-4" />
        </Button>
      </div>
    </div>

    <!-- Header & Metadata -->
    <Card class="mb-6">
      <CardHeader>
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex items-center gap-3">
            <div class="flex size-10 items-center justify-center rounded-full bg-secondary text-secondary-foreground">
              <MdiHammerWrench class="size-5" />
            </div>
            <div>
              <CardTitle class="text-2xl">{{ build.name }}</CardTitle>
              <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                <span>{{ $t("items.updated_at") }} <DateTime :date="build.updatedAt" /></span>
                <span v-if="build.consumedAt">
                  · {{ $t("builds.fields.consumed_at") }}: <DateTime :date="build.consumedAt" />
                </span>
              </div>
            </div>
          </div>
          <BuildStatusBadge :status="build.status" />
        </div>
      </CardHeader>
      <CardContent class="space-y-4">
        <div class="flex flex-col gap-4 sm:flex-row sm:items-start">
          <div class="flex shrink-0 flex-col items-start gap-2">
            <img
              :src="buildImageUrl"
              :alt="build.name"
              class="h-36 w-48 rounded-md border bg-muted object-cover"
            />
            <input ref="imageInputRef" type="file" accept="image/*" class="hidden" @change="onImageSelected" />
            <div class="flex flex-wrap gap-2">
              <Button
                size="sm"
                variant="outline"
                :loading="uploadingImage"
                @click="imageInputRef?.click()"
              >
                {{ build.hasImage ? $t("builds.actions.change_image") : $t("builds.actions.upload_image") }}
              </Button>
              <Button
                v-if="build.hasImage"
                size="sm"
                variant="ghost"
                class="text-destructive hover:text-destructive"
                :disabled="uploadingImage"
                @click="deleteBuildImage"
              >
                <MdiDelete class="size-4" />
              </Button>
            </div>
          </div>

          <div class="grid flex-1 gap-4 md:grid-cols-3">
            <FormTextField v-model="form.name" :label="$t('builds.fields.name')" :max-length="255" :min-length="1" />
            <div class="flex flex-col gap-1.5">
              <Label>{{ $t("builds.fields.status") }}</Label>
              <Select v-model="form.status" :disabled="isConsumed">
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="draft">{{ $t("builds.status.draft") }}</SelectItem>
                  <SelectItem value="built">{{ $t("builds.status.built") }}</SelectItem>
                  <SelectItem value="disassembled">{{ $t("builds.status.disassembled") }}</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <FormTextArea v-model="form.description" :label="$t('builds.fields.description')" :max-length="2500" />
          </div>
        </div>

        <!-- Summary Metrics -->
        <div class="grid grid-cols-2 gap-3 border-t pt-4 sm:grid-cols-4">
          <div class="rounded-lg border p-3">
            <p class="text-xs text-muted-foreground">{{ $t("builds.fields.total_cost") }}</p>
            <p class="text-lg font-semibold">{{ formatCurrency(totalCost) }}</p>
          </div>
          <div class="rounded-lg border p-3">
            <p class="text-xs text-muted-foreground">{{ $t("builds.fields.parts_count") }}</p>
            <p class="text-lg font-semibold">{{ computedItems.length }} ({{ totalPartQuantity }})</p>
          </div>
          <div class="rounded-lg border p-3">
            <p class="text-xs text-muted-foreground">{{ $t("builds.fields.buildable") }}</p>
            <p class="text-lg font-semibold">{{ buildableCount }}</p>
          </div>
          <div class="rounded-lg border p-3">
            <p class="text-xs text-muted-foreground">{{ $t("builds.fields.shortage") }}</p>
            <p class="text-lg font-semibold" :class="hasShortage ? 'text-destructive' : 'text-emerald-600'">
              {{ shortageCount }}
            </p>
          </div>
        </div>
      </CardContent>
    </Card>

    <!-- BOM Table -->
    <Card>
      <CardHeader>
        <CardTitle>{{ $t("builds.bom.title") }}</CardTitle>
      </CardHeader>
      <CardContent class="space-y-4">
        <div
          v-if="isConsumed"
          class="rounded-md border border-amber-500/40 bg-amber-500/10 px-4 py-3 text-sm text-amber-700 dark:text-amber-300"
        >
          {{ $t("builds.bom.locked_notice") }}
        </div>

        <!-- Add Part Bar -->
        <div v-if="!isConsumed" class="grid items-end gap-3 rounded-lg border p-3 md:grid-cols-12">
          <div class="md:col-span-5">
            <ItemSelector
              v-model="selectedPart"
              v-model:search="partQuery"
              :label="$t('builds.bom.add_part')"
              :items="partResults"
              item-text="name"
              item-value="id"
              :placeholder="$t('builds.bom.select_part')"
              :is-loading="partSearching"
              :trigger-search="triggerPartSearch"
              :exclude-items="excludedSelectorItems"
            />
          </div>
          <div class="md:col-span-2">
            <Label class="mb-1 block px-1">{{ $t("builds.bom.required_qty") }}</Label>
            <Input v-model.number="newPartQty" type="number" min="1" step="1" />
          </div>
          <div class="md:col-span-3">
            <Label class="mb-1 block px-1">{{ $t("builds.bom.notes") }}</Label>
            <Input v-model="newPartNotes" :placeholder="$t('builds.bom.notes_placeholder')" />
          </div>
          <div class="md:col-span-2">
            <Button type="button" class="w-full" @click="addPart">
              <MdiPlus class="mr-1 size-4" />
              {{ $t("global.add") }}
            </Button>
          </div>
        </div>

        <div v-if="computedItems.length > 0" class="overflow-x-auto">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead class="w-14">{{ $t("items.image") }}</TableHead>
                <TableHead>{{ $t("builds.bom.part_name") }}</TableHead>
                <TableHead class="w-28">{{ $t("builds.bom.required_qty") }}</TableHead>
                <TableHead class="w-24">{{ $t("builds.bom.total_stock") }}</TableHead>
                <TableHead class="w-24">{{ $t("builds.bom.used_in_builds") }}</TableHead>
                <TableHead class="w-24">{{ $t("builds.bom.available") }}</TableHead>
                <TableHead class="w-32">{{ $t("builds.bom.availability") }}</TableHead>
                <TableHead class="w-28 text-right">{{ $t("builds.bom.unit_price") }}</TableHead>
                <TableHead class="w-28 text-right">{{ $t("builds.bom.line_total") }}</TableHead>
                <TableHead>{{ $t("builds.bom.notes") }}</TableHead>
                <TableHead v-if="!isConsumed" class="w-12" />
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-for="(item, idx) in computedItems" :key="item.itemId">
                <TableCell>
                  <NuxtLink :to="`/item/${item.itemId}`" class="block w-10">
                    <img
                      :src="partImageUrl(item)"
                      :alt="item.itemName"
                      loading="lazy"
                      class="size-10 rounded bg-muted object-cover"
                    />
                  </NuxtLink>
                </TableCell>
                <TableCell>
                  <NuxtLink :to="`/item/${item.itemId}`" class="font-medium text-primary hover:underline">
                    {{ item.itemName }}
                  </NuxtLink>
                  <p v-if="item.manufacturer || item.modelNumber" class="text-xs text-muted-foreground">
                    {{ [item.manufacturer, item.modelNumber].filter(Boolean).join(" · ") }}
                  </p>
                </TableCell>
                <TableCell>
                  <Input
                    v-if="!isConsumed"
                    v-model.number="form.items[idx]!.quantity"
                    type="number"
                    min="1"
                    step="1"
                    class="h-8 w-20"
                  />
                  <span v-else>{{ item.quantity }}</span>
                </TableCell>
                <TableCell>{{ item.totalStock }}</TableCell>
                <TableCell>{{ item.usedInBuilds }}</TableCell>
                <TableCell :class="item.available < 0 ? 'font-medium text-destructive' : ''">
                  {{ item.available }}
                </TableCell>
                <TableCell>
                  <Badge v-if="item.shortage > 0" variant="destructive" class="gap-1">
                    <MdiAlertCircleOutline class="size-3.5" />
                    {{ $t("builds.bom.short_by", { count: item.shortage }) }}
                  </Badge>
                  <Badge v-else variant="outline" class="gap-1 text-emerald-600 dark:text-emerald-400">
                    <MdiCheckCircleOutline class="size-3.5" />
                    {{ $t("builds.bom.ok") }}
                  </Badge>
                </TableCell>
                <TableCell class="text-right">{{ formatCurrency(item.unitPrice) }}</TableCell>
                <TableCell class="text-right font-medium">{{ formatCurrency(item.lineTotal) }}</TableCell>
                <TableCell>
                  <Input
                    v-if="!isConsumed"
                    v-model="form.items[idx]!.notes"
                    class="h-8"
                    :placeholder="$t('builds.bom.notes_placeholder')"
                  />
                  <span v-else class="text-sm text-muted-foreground">{{ item.notes }}</span>
                </TableCell>
                <TableCell v-if="!isConsumed">
                  <Button type="button" variant="ghost" size="icon" @click="removePart(idx)">
                    <MdiDelete class="size-4 text-destructive" />
                  </Button>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
        <p v-else class="py-8 text-center text-sm text-muted-foreground">
          {{ $t("builds.bom.empty") }}
        </p>
      </CardContent>
    </Card>
  </BaseContainer>
</template>
