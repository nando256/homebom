<script setup lang="ts">
  import MdiHammerWrench from "~icons/mdi/hammer-wrench";
  import BaseCard from "@/components/Base/Card.vue";
  import { Badge } from "@/components/ui/badge";
  import BuildStatusBadge from "~/components/Build/StatusBadge.vue";

  const props = defineProps<{
    itemId: string;
  }>();

  const api = useUserApi();

  const { data: usage, refresh } = useAsyncData(
    () => `item_builds_${props.itemId}`,
    async () => {
      if (!props.itemId) return null;
      const { data, error } = await api.items.getBuilds(props.itemId);
      if (error || !data) return null;
      return data;
    },
    { watch: [() => props.itemId] }
  );

  onServerEvent(ServerEvent.EntityMutation, () => {
    refresh();
  });
</script>

<template>
  <BaseCard collapsable>
    <template #title>
      <div class="flex flex-wrap items-center gap-2">
        <MdiHammerWrench class="size-5 text-primary" />
        <span>{{ $t("builds.used_in.title") }}</span>
        <Badge v-if="usage && usage.buildCount > 0" variant="secondary">
          {{ $t("builds.used_in.summary", { count: usage.buildCount, total: usage.totalQuantity }) }}
        </Badge>
        <Badge v-if="usage" variant="outline">
          {{
            $t("builds.used_in.stock_summary", {
              total: usage.totalStock,
              used: usage.consumedQuantity,
              available: usage.availableQuantity,
            })
          }}
        </Badge>
      </div>
    </template>

    <div class="border-t px-4 py-4 sm:px-6">
      <div v-if="usage && usage.builds.length > 0" class="divide-y">
        <div
          v-for="entry in usage.builds"
          :key="entry.buildId"
          class="flex flex-wrap items-center justify-between gap-2 py-2.5 first:pt-0 last:pb-0"
        >
          <div class="min-w-0">
            <NuxtLink :to="`/builds/${entry.buildId}`" class="font-medium text-primary hover:underline">
              {{ entry.buildName }}
            </NuxtLink>
            <p v-if="entry.notes" class="truncate text-xs text-muted-foreground">
              {{ entry.notes }}
            </p>
          </div>
          <div class="flex items-center gap-2">
            <Badge variant="outline">
              {{ $t("builds.used_in.qty_used", { qty: entry.quantity }) }}
            </Badge>
            <BuildStatusBadge :status="entry.status" />
            <Badge v-if="entry.stockConsumed" variant="secondary">
              {{ $t("builds.used_in.consumed_badge") }}
            </Badge>
          </div>
        </div>
      </div>
      <p v-else class="text-sm text-muted-foreground">
        {{ $t("builds.used_in.empty") }}
      </p>
    </div>
  </BaseCard>
</template>
