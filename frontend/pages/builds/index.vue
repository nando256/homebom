<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import { toast } from "@/components/ui/sonner";
  import MdiPlus from "~icons/mdi/plus";
  import MdiAlertCircleOutline from "~icons/mdi/alert-circle-outline";
  import MdiCheckCircleOutline from "~icons/mdi/check-circle-outline";
  import MdiHammerWrench from "~icons/mdi/hammer-wrench";
  import { Button } from "@/components/ui/button";
  import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
  import { Badge } from "@/components/ui/badge";
  import { Input } from "@/components/ui/input";
  import { useDialog } from "@/components/ui/dialog-provider";
  import { DialogID } from "~/components/ui/dialog-provider/utils";
  import BaseContainer from "@/components/Base/Container.vue";
  import BaseSectionHeader from "@/components/Base/SectionHeader.vue";
  import BuildCreateModal from "~/components/Build/CreateModal.vue";
  import BuildStatusBadge from "~/components/Build/StatusBadge.vue";
  import type { BuildStatus } from "~~/lib/api/types/data-contracts";

  definePageMeta({
    middleware: ["auth"],
  });

  const { t } = useI18n();

  useHead({
    title: computed(() => `HomeBox | ${t("builds.title")}`),
  });

  const api = useUserApi();
  const { openDialog } = useDialog();

  const search = ref("");
  const statusFilter = ref<"all" | BuildStatus>("all");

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

    <div v-if="builds && builds.length > 0" class="mb-4 flex flex-wrap items-center gap-2">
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

    <div v-if="filteredBuilds.length > 0" class="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
      <NuxtLink v-for="b in filteredBuilds" :key="b.id" :to="`/builds/${b.id}`" class="block">
        <Card class="h-full transition-shadow hover:shadow-lg">
          <CardHeader class="pb-2">
            <div class="flex items-start justify-between gap-2">
              <CardTitle class="flex items-center gap-2 text-lg">
                <MdiHammerWrench class="size-5 shrink-0 text-primary" />
                <span class="line-clamp-1">{{ b.name }}</span>
              </CardTitle>
              <BuildStatusBadge :status="b.status" />
            </div>
            <CardDescription v-if="b.description" class="line-clamp-2">
              {{ b.description }}
            </CardDescription>
          </CardHeader>
          <CardContent class="space-y-3 pt-2">
            <div class="grid grid-cols-3 gap-2 text-sm">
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

            <div class="flex flex-wrap items-center gap-2">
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
          </CardContent>
        </Card>
      </NuxtLink>
    </div>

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
