<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import { toast } from "@/components/ui/sonner";
  import MdiPlus from "~icons/mdi/plus";
  import MdiAlertCircleOutline from "~icons/mdi/alert-circle-outline";
  import MdiCardTextOutline from "~icons/mdi/card-text-outline";
  import MdiCheckCircleOutline from "~icons/mdi/check-circle-outline";
  import MdiTable from "~icons/mdi/table";
  import { Button, ButtonGroup } from "@/components/ui/button";
  import { Card } from "@/components/ui/card";
  import { Badge } from "@/components/ui/badge";
  import { Input } from "@/components/ui/input";
  import { Separator } from "@/components/ui/separator";
  import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
  import { useDialog } from "@/components/ui/dialog-provider";
  import { DialogID } from "~/components/ui/dialog-provider/utils";
  import BaseCard from "@/components/Base/Card.vue";
  import BaseContainer from "@/components/Base/Container.vue";
  import BaseSectionHeader from "@/components/Base/SectionHeader.vue";
  import BuildCreateModal from "~/components/Build/CreateModal.vue";
  import BuildStatusBadge from "~/components/Build/StatusBadge.vue";
  import type { BuildStatus, BuildSummary } from "~~/lib/api/types/data-contracts";

  definePageMeta({
    middleware: ["auth"],
  });

  const { t } = useI18n();

  useHead({
    title: computed(() => `HomeBox | ${t("builds.title")}`),
  });

  const api = useUserApi();
  const preferences = useViewPreferences();
  const { openDialog } = useDialog();

  const search = ref("");
  const statusFilter = ref<"all" | BuildStatus>("all");
  const itemView = computed(() => preferences.value.itemDisplayView ?? "card");

  function setViewPreference(view: "card" | "table") {
    preferences.value.itemDisplayView = view;
  }

  function buildImageUrl(b: BuildSummary): string {
    if (!b.hasImage) return "/no-image.jpg";
    const ver = b.imageUpdatedAt ? `?v=${encodeURIComponent(String(b.imageUpdatedAt))}` : "";
    return api.authURL(`/builds/${b.id}/image${ver}`);
  }

  const formatCurrency = ref<(v: number | string) => string>(v => String(v));
  onMounted(async () => {
    formatCurrency.value = await useFormatCurrency();
  });

  const { data: builds, refresh } = useAsyncData("builds", async () => {
    const { data, error } = await api.builds.getAll();
    if (error) {
      toast.error(t("builds.toast.load_failed"));
      return [];
    }
    return data ?? [];
  });

  onServerEvent(ServerEvent.EntityMutation, () => {
    refresh();
  });

  const filteredBuilds = computed(() => {
    const list = builds.value ?? [];
    const q = search.value.trim().toLowerCase();
    return list.filter(b => {
      if (statusFilter.value !== "all" && b.status !== statusFilter.value) {
        return false;
      }
      if (!q) return true;
      return b.name.toLowerCase().includes(q) || b.description.toLowerCase().includes(q);
    });
  });

  function onCreated(id: string) {
    refresh();
    navigateTo(`/builds/${id}`);
  }
</script>

<template>
  <BaseContainer>
    <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
      <div>
        <BaseSectionHeader>{{ $t("builds.title") }}</BaseSectionHeader>
        <p class="text-sm text-muted-foreground">{{ $t("builds.subtitle") }}</p>
      </div>
      <Button @click="openDialog(DialogID.CreateBuild)">
        <MdiPlus class="mr-2 size-4" />
        {{ $t("builds.new_build") }}
      </Button>
    </div>

    <BuildCreateModal @created="onCreated" />

    <div v-if="builds && builds.length > 0" class="mb-4 flex flex-wrap items-center justify-between gap-2">
      <div class="flex flex-wrap items-center gap-2">
        <Input v-model="search" class="max-w-xs" :placeholder="$t('builds.search_placeholder')" type="search" />
        <div class="flex flex-wrap gap-1">
          <Button
            v-for="opt in (['all', 'draft', 'built', 'disassembled'] as const)"
            :key="opt"
            size="sm"
            :variant="statusFilter === opt ? 'default' : 'outline'"
            @click="statusFilter = opt"
          >
            {{ opt === "all" ? $t("builds.filter_all") : $t(`builds.status.${opt}`) }}
          </Button>
        </div>
      </div>
      <ButtonGroup>
        <Button size="sm" :variant="itemView === 'card' ? 'default' : 'outline'" @click="setViewPreference('card')">
          <MdiCardTextOutline class="size-5" />
          {{ $t("components.item.view.selectable.card") }}
        </Button>
        <Button size="sm" :variant="itemView === 'table' ? 'default' : 'outline'" @click="setViewPreference('table')">
          <MdiTable class="size-5" />
          {{ $t("components.item.view.selectable.table") }}
        </Button>
      </ButtonGroup>
    </div>

    <div v-if="filteredBuilds.length > 0 && itemView === 'card'" class="grid grid-cols-1 gap-4 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
      <NuxtLink v-for="b in filteredBuilds" :key="b.id" :to="`/builds/${b.id}`" class="block">
        <Card class="relative flex h-full flex-col overflow-hidden transition-shadow hover:shadow-lg">
          <div class="relative h-[200px] bg-muted">
            <img
              v-if="b.hasImage && !preferences.legacyImageFit"
              class="absolute h-[200px] w-full object-cover blur-md"
              loading="lazy"
              :src="buildImageUrl(b)"
              alt=""
            />
            <img
              class="absolute h-[200px] w-full shadow-md"
              :class="b.hasImage && !preferences.legacyImageFit ? 'object-contain' : 'object-cover'"
              loading="lazy"
              :src="buildImageUrl(b)"
              :alt="b.name"
            />
            <div class="absolute right-2 top-2">
              <BuildStatusBadge :status="b.status" />
            </div>
          </div>
          <div class="flex grow flex-col gap-y-2 p-4 pt-3">
            <h2 class="line-clamp-2 text-lg font-bold">{{ b.name }}</h2>
            <Separator />
            <p v-if="b.description" class="line-clamp-2 text-sm text-muted-foreground">
              {{ b.description }}
            </p>
            <div class="grid grid-cols-3 gap-2 pt-1 text-sm">
              <div>
                <p class="text-xs text-muted-foreground">{{ $t("builds.fields.parts_count") }}</p>
                <p class="font-medium">{{ b.itemCount }} ({{ b.totalPartQuantity }})</p>
              </div>
              <div>
                <p class="text-xs text-muted-foreground">{{ $t("builds.fields.total_cost") }}</p>
                <p class="font-medium">{{ formatCurrency(b.totalCost) }}</p>
              </div>
              <div>
                <p class="text-xs text-muted-foreground">{{ $t("builds.fields.buildable") }}</p>
                <p class="font-medium">{{ b.buildableCount }}</p>
              </div>
            </div>
            <div class="mt-auto flex flex-wrap items-center gap-2 pt-2">
              <Badge v-if="b.hasShortage" variant="destructive" class="gap-1">
                <MdiAlertCircleOutline class="size-3.5" />
                {{ $t("builds.fields.shortage") }} ({{ b.shortageCount }})
              </Badge>
              <Badge v-else-if="b.itemCount > 0" variant="outline" class="gap-1 text-emerald-600 dark:text-emerald-400">
                <MdiCheckCircleOutline class="size-3.5" />
                {{ $t("builds.bom.ok") }}
              </Badge>
              <Badge v-if="b.stockConsumed" variant="secondary">
                {{ $t("builds.used_in.consumed_badge") }}
              </Badge>
            </div>
          </div>
        </Card>
      </NuxtLink>
    </div>

    <BaseCard v-else-if="filteredBuilds.length > 0 && itemView === 'table'" class="overflow-hidden">
      <div class="overflow-x-auto">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead class="w-16 whitespace-nowrap">{{ $t("builds.fields.image") }}</TableHead>
              <TableHead>{{ $t("builds.fields.name") }}</TableHead>
              <TableHead>{{ $t("builds.fields.status") }}</TableHead>
              <TableHead class="text-right">{{ $t("builds.fields.parts_count") }}</TableHead>
              <TableHead class="text-right">{{ $t("builds.fields.total_cost") }}</TableHead>
              <TableHead class="text-right">{{ $t("builds.fields.buildable") }}</TableHead>
              <TableHead>{{ $t("builds.fields.stock_status") }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="b in filteredBuilds" :key="b.id">
              <TableCell>
                <NuxtLink :to="`/builds/${b.id}`" class="block">
                  <img
                    :src="buildImageUrl(b)"
                    :alt="b.name"
                    loading="lazy"
                    class="size-10 min-w-10 shrink-0 rounded bg-muted object-cover"
                  />
                </NuxtLink>
              </TableCell>
              <TableCell class="font-medium">
                <NuxtLink :to="`/builds/${b.id}`" class="hover:underline">
                  {{ b.name }}
                </NuxtLink>
              </TableCell>
              <TableCell>
                <BuildStatusBadge :status="b.status" />
              </TableCell>
              <TableCell class="text-right">{{ b.itemCount }} ({{ b.totalPartQuantity }})</TableCell>
              <TableCell class="text-right">{{ formatCurrency(b.totalCost) }}</TableCell>
              <TableCell class="text-right">{{ b.buildableCount }}</TableCell>
              <TableCell>
                <div class="flex flex-wrap items-center gap-1">
                  <Badge v-if="b.hasShortage" variant="destructive" class="gap-1">
                    <MdiAlertCircleOutline class="size-3.5" />
                    {{ $t("builds.fields.shortage") }} ({{ b.shortageCount }})
                  </Badge>
                  <Badge v-else-if="b.itemCount > 0" variant="outline" class="gap-1 text-emerald-600 dark:text-emerald-400">
                    <MdiCheckCircleOutline class="size-3.5" />
                    {{ $t("builds.bom.ok") }}
                  </Badge>
                  <Badge v-if="b.stockConsumed" variant="secondary">
                    {{ $t("builds.used_in.consumed_badge") }}
                  </Badge>
                </div>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
    </BaseCard>

    <div v-else-if="builds && builds.length > 0" class="py-12 text-center text-muted-foreground">
      {{ $t("builds.no_matching_builds") }}
    </div>

    <div v-else class="flex flex-col items-center justify-center py-12 text-center">
      <p class="mb-4 text-muted-foreground">{{ $t("builds.no_builds") }}</p>
      <Button @click="openDialog(DialogID.CreateBuild)">
        <MdiPlus class="mr-2 size-4" />
        {{ $t("builds.new_build") }}
      </Button>
    </div>
  </BaseContainer>
</template>
