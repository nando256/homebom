<script setup lang="ts">
  import { Badge } from "@/components/ui/badge";
  import type { BuildStatus } from "~~/lib/api/types/data-contracts";

  const props = defineProps<{
    status: BuildStatus | string;
  }>();

  const badgeClass = computed(() => {
    switch (props.status) {
      case "built":
        return "border-transparent bg-emerald-600 text-white hover:bg-emerald-600/90";
      case "disassembled":
        return "border-transparent bg-amber-600 text-white hover:bg-amber-600/90";
      default:
        return "";
    }
  });

  const variant = computed(() => {
    if (props.status === "draft") return "secondary";
    return "default";
  });
</script>

<template>
  <Badge :variant="variant" :class="['shrink-0 whitespace-nowrap', badgeClass]">
    {{ $t(`builds.status.${status}`) }}
  </Badge>
</template>
