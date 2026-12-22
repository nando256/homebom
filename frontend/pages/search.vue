<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import { toast } from "@/components/ui/sonner";
  import { Input } from "~/components/ui/input";
  import type { EntitySummary, EntityTypeSummary, TagSummary } from "~~/lib/api/types/data-contracts";
  import { useTagStore } from "~/stores/tags";
  import { useLocationStore } from "~~/stores/locations";
  import MdiLoading from "~icons/mdi/loading";
  import MdiMagnify from "~icons/mdi/magnify";
  import MdiDelete from "~icons/mdi/delete";
  import MdiCalendarRange from "~icons/mdi/calendar-range";
  import { Button } from "@/components/ui/button";
  import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
  import { Label } from "@/components/ui/label";
  import { Switch } from "@/components/ui/switch";
  import { Separator } from "@/components/ui/separator";
  import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
  import BaseContainer from "@/components/Base/Container.vue";
  import SearchFilter from "~/components/Search/Filter.vue";
  import ItemViewSelectable from "~/components/Item/View/Selectable.vue";
  import Currency from "~/components/global/Currency.vue";
  import FormDatePicker from "~/components/Form/DatePicker.vue";
  import type { LocationQueryRaw } from "vue-router";

  const { t } = useI18n();

  definePageMeta({
    middleware: ["auth"],
  });

  useHead({
    title: "HomeBox | " + t("global.items"),
  });

  const searchLocked = ref(false);
  const queryParamsInitialized = ref(false);
  const initialSearch = ref(true);

  const api = useUserApi();
  const loading = useMinLoader(500);
  const items = ref<EntitySummary[]>([]);
  const total = ref(0);
  const summaryTotals = ref({
    totalSpent: 0,
    stockValue: 0,
    builtValue: 0,
  });

  // Using useRouteQuery directly has two downsides
  // 1. It persists the default value in the query string
  // 2. The ref returned by useRouteQuery updates asynchronously after calling the setter.
  //    This can cause unintuitive behaviors.
  // -> We copy query parameters into separate refs on page load and update the query explicitly via `router.push`.
  type QueryParamValue = string | string[] | number | boolean;
  type QueryRef = Ref<boolean | string | string[] | number, boolean | string | string[] | number>;
  const queryParamDefaultValues: Record<string, QueryParamValue> = {};
  function useOptionalRouteQuery(key: string, defaultValue: string): Ref<string>;
  function useOptionalRouteQuery(key: string, defaultValue: string[]): Ref<string[]>;
  function useOptionalRouteQuery(key: string, defaultValue: number): Ref<number>;
  function useOptionalRouteQuery(key: string, defaultValue: boolean): Ref<boolean>;
  function useOptionalRouteQuery(key: string, defaultValue: QueryParamValue): QueryRef {
    queryParamDefaultValues[key] = defaultValue;
    if (typeof defaultValue === "string") {
      const val = useRouteQuery(key, defaultValue);
      return ref(val.value);
    }
    if (Array.isArray(defaultValue)) {
      const val = useRouteQuery(key, defaultValue);
      return ref(val.value);
    }
    if (typeof defaultValue === "number") {
      const val = useRouteQuery(key, defaultValue);
      return ref(val.value);
    }
    if (typeof defaultValue === "boolean") {
      const val = useRouteQuery(key, defaultValue);
      return ref(val.value);
    }

    throw Error(`Invalid query value type ${typeof defaultValue}`);
  }

  const page1 = useOptionalRouteQuery("page", 1);

  const page = computed({
    get: () => page1.value,
    set: value => {
      page1.value = value;
    },
  });

  const query = useOptionalRouteQuery("q", "");
  const includeArchived = useOptionalRouteQuery("archived", false);
  const fieldSelector = useOptionalRouteQuery("fieldSelector", false);
  const negateTags = useOptionalRouteQuery("negateTags", false);
  const matchAllTags = useOptionalRouteQuery("matchAllTags", false);
  const onlyWithoutPhoto = useOptionalRouteQuery("onlyWithoutPhoto", false);
  const onlyWithPhoto = useOptionalRouteQuery("onlyWithPhoto", false);
  const useOldestPurchase = useOptionalRouteQuery("oldestPurchase", false);
  const splitByPurchase = useOptionalRouteQuery("splitByPurchase", false);
  const purchaseDateFrom = useOptionalRouteQuery("purchaseDateFrom", "");
  const purchaseDateTo = useOptionalRouteQuery("purchaseDateTo", "");
  const orderBy = useOptionalRouteQuery("orderBy", "name");
  const orderDirection = useOptionalRouteQuery("orderDirection", "asc");
  const qLoc = useOptionalRouteQuery("loc", []);
  const qTag = useOptionalRouteQuery("tag", []);
  const qEntityType = useOptionalRouteQuery("entityTypeIds", []);

  const preferences = useViewPreferences();
  const pageSize = computed(() => preferences.value.itemsPerTablePage);

  const route = useRoute();
  const router = useRouter();

  onMounted(async () => {
    loading.value = true;
    searchLocked.value = true;
    await Promise.all([
      locationsStore.ensureLocationsFetched(),
      tagStore.ensureAllTagsFetched(),
      entityTypeStore.ensureFetched(),
    ]);
    if (qLoc) {
      selectedLocations.value = locations.value.filter(l => qLoc.value.includes(l.id));
    }

    if (qTag) {
      selectedTags.value = tags.value.filter(l => qTag.value.includes(l.id));
    }

    if (qEntityType) {
      selectedEntityTypes.value = entityTypes.value.filter(t => qEntityType.value.includes(t.id));
    }

    queryParamsInitialized.value = true;
    searchLocked.value = false;

    const qFields = route.query.fields as string[];
    if (qFields) {
      fieldTuples.value = qFields.map(f => f.split("=") as [string, string]);

      for (const t of fieldTuples.value) {
        if (t[0] && t[1]) {
          await fetchValues(t[0]);
        }
      }
    }

    // trigger search if no changes
    if (!qTag && !qLoc) {
      search();
    }

    loading.value = false;
    window.scroll({
      top: 0,
      left: 0,
      behavior: "smooth",
    });
  });

  const locationsStore = useLocationStore();

  const locationFlatTree = useFlatLocations();

  const locations = computed(() => locationsStore.allLocations);

  const tagStore = useTagStore();
  const tags = computed(() => tagStore.tags);

  const entityTypeStore = useEntityTypeStore();
  const entityTypes = computed(() => entityTypeStore.allTypes);

  const selectedLocations = ref<EntitySummary[]>([]);
  const selectedTags = ref<TagSummary[]>([]);
  const selectedEntityTypes = ref<EntityTypeSummary[]>([]);

  const locIDs = computed(() => selectedLocations.value.map(l => l.id));
  const tagIDs = computed(() => selectedTags.value.map(l => l.id));
  const entityTypeIDs = computed(() => selectedEntityTypes.value.map(t => t.id));
  const effectiveEntityTypeIDs = computed(() => {
    if (entityTypeIDs.value.length > 0) {
      return entityTypeIDs.value;
    }

    return entityTypes.value.map(t => t.id);
  });

  function parseAssetIDString(d: string) {
    d = d.replace(/"/g, "").replace(/-/g, "");

    const aidInt = parseInt(d);
    if (isNaN(aidInt)) {
      return [-1, false];
    }

    return [aidInt, true];
  }

  const byAssetId = computed(() => query.value?.startsWith("#") || false);
  const parsedAssetId = computed(() => {
    if (!byAssetId.value) {
      return "";
    } else {
      const [aid, valid] = parseAssetIDString(query.value.replace("#", ""));
      if (!valid) {
        return t("items.invalid_asset_id");
      } else {
        return aid;
      }
    }
  });

  const fieldTuples = ref<[string, string][]>([]);
  const fieldValuesCache = ref<Record<string, string[]>>({});

  const { data: allFields } = useAsyncData(async () => {
    const { data, error } = await api.items.fields.getAll();

    if (error) {
      return [];
    }

    return data;
  });

  watch(includeArchived, (newV, oldV) => {
    if (newV !== oldV) {
      search();
    }
  });

  watch(fieldSelector, (newV, oldV) => {
    if (newV === false && oldV === true) {
      fieldTuples.value = [];
    }
  });

  watch(negateTags, (newV, oldV) => {
    if (newV !== oldV) {
      search();
    }
  });

  watch(matchAllTags, (newV, oldV) => {
    if (newV !== oldV) {
      search();
    }
  });

  watch(onlyWithoutPhoto, (newV, oldV) => {
    if (newV && onlyWithPhoto.value) {
      // this triggers the watch on onlyWithPhoto
      onlyWithPhoto.value = false;
    } else if (newV !== oldV) {
      search();
    }
  });

  watch(onlyWithPhoto, (newV, oldV) => {
    if (newV && onlyWithoutPhoto.value) {
      // this triggers the watch on onlyWithoutPhoto
      onlyWithoutPhoto.value = false;
    } else if (newV !== oldV) {
      search();
    }
  });

  watch(useOldestPurchase, (newV, oldV) => {
    if (newV !== oldV) {
      search();
    }
  });

  watch(splitByPurchase, (newV, oldV) => {
    if (newV !== oldV) {
      search();
    }
  });

  function formatDateInput(d: Date): string {
    const y = d.getFullYear();
    const m = String(d.getMonth() + 1).padStart(2, "0");
    const day = String(d.getDate()).padStart(2, "0");
    return `${y}-${m}-${day}`;
  }

  type PurchasePreset =
    | "today"
    | "1w"
    | "1m"
    | "3m"
    | "6m"
    | "1y"
    | "this_month"
    | "last_month"
    | "this_year"
    | "last_year";

  const purchasePresets: { key: PurchasePreset; labelKey: string }[] = [
    { key: "today", labelKey: "items.preset_today" },
    { key: "1w", labelKey: "items.preset_1w" },
    { key: "1m", labelKey: "items.preset_1m" },
    { key: "3m", labelKey: "items.preset_3m" },
    { key: "6m", labelKey: "items.preset_6m" },
    { key: "1y", labelKey: "items.preset_1y" },
    { key: "this_month", labelKey: "items.preset_this_month" },
    { key: "last_month", labelKey: "items.preset_last_month" },
    { key: "this_year", labelKey: "items.preset_this_year" },
    { key: "last_year", labelKey: "items.preset_last_year" },
  ];

  function getPurchasePresetRange(preset: PurchasePreset): { from: string; to: string } {
    const now = new Date();
    const y = now.getFullYear();
    const m = now.getMonth();
    switch (preset) {
      case "today": {
        const d = formatDateInput(now);
        return { from: d, to: d };
      }
      case "1w": {
        const start = new Date(now);
        start.setDate(now.getDate() - 7);
        return { from: formatDateInput(start), to: formatDateInput(now) };
      }
      case "1m": {
        const start = new Date(now);
        start.setMonth(m - 1);
        return { from: formatDateInput(start), to: formatDateInput(now) };
      }
      case "3m": {
        const start = new Date(now);
        start.setMonth(m - 3);
        return { from: formatDateInput(start), to: formatDateInput(now) };
      }
      case "6m": {
        const start = new Date(now);
        start.setMonth(m - 6);
        return { from: formatDateInput(start), to: formatDateInput(now) };
      }
      case "1y": {
        const start = new Date(now);
        start.setFullYear(y - 1);
        return { from: formatDateInput(start), to: formatDateInput(now) };
      }
      case "this_month":
        return {
          from: formatDateInput(new Date(y, m, 1)),
          to: formatDateInput(new Date(y, m + 1, 0)),
        };
      case "last_month":
        return {
          from: formatDateInput(new Date(y, m - 1, 1)),
          to: formatDateInput(new Date(y, m, 0)),
        };
      case "this_year":
        return {
          from: formatDateInput(new Date(y, 0, 1)),
          to: formatDateInput(new Date(y, 11, 31)),
        };
      case "last_year":
        return {
          from: formatDateInput(new Date(y - 1, 0, 1)),
          to: formatDateInput(new Date(y - 1, 11, 31)),
        };
    }
  }

  function applyPurchasePreset(preset: PurchasePreset) {
    const range = getPurchasePresetRange(preset);
    purchaseDateFrom.value = range.from;
    purchaseDateTo.value = range.to;
  }

  function isPurchasePresetActive(preset: PurchasePreset): boolean {
    if (!purchaseDateFrom.value || !purchaseDateTo.value) return false;
    const range = getPurchasePresetRange(preset);
    return purchaseDateFrom.value === range.from && purchaseDateTo.value === range.to;
  }

  function clearPurchasePeriod() {
    purchaseDateFrom.value = "";
    purchaseDateTo.value = "";
  }

  const hasPurchasePeriod = computed(() => Boolean(purchaseDateFrom.value || purchaseDateTo.value));

  const purchasePeriodLabel = computed(() => {
    if (!hasPurchasePeriod.value) {
      return t("items.purchase_period");
    }
    const matched = purchasePresets.find(p => isPurchasePresetActive(p.key));
    if (matched) {
      return `${t("items.purchase_period")}: ${t(matched.labelKey)} (${purchaseDateFrom.value} ~ ${purchaseDateTo.value})`;
    }
    const from = purchaseDateFrom.value || "...";
    const to = purchaseDateTo.value || "...";
    return `${t("items.purchase_period")}: ${from} ~ ${to}`;
  });

  watch(orderBy, (newV, oldV) => {
    if (newV !== oldV) {
      search();
    }
  });

  watch(orderDirection, (newV, oldV) => {
    if (newV !== oldV) {
      search();
    }
  });

  watch(
    () => useRoute().query.q,
    (newV, oldV) => {
      if (newV !== oldV) {
        query.value = (newV as string) || "";
      }
    }
  );

  async function fetchValues(field: string): Promise<string[]> {
    if (fieldValuesCache.value[field]) {
      return fieldValuesCache.value[field];
    }

    const { data, error } = await api.items.fields.getAllValues(field);

    if (error) {
      return [];
    }

    fieldValuesCache.value[field] = data;

    return data;
  }

  async function search() {
    if (searchLocked.value) {
      return;
    }

    loading.value = true;

    const fields = [];

    for (const t of fieldTuples.value) {
      if (t[0] && t[1]) {
        fields.push(`${t[0]}=${t[1]}`);
      }
    }

    const push_query: Record<string, string | string[] | number | boolean | undefined> = {
      archived: includeArchived.value,
      fieldSelector: fieldSelector.value,
      negateTags: negateTags.value,
      matchAllTags: matchAllTags.value,
      onlyWithoutPhoto: onlyWithoutPhoto.value,
      onlyWithPhoto: onlyWithPhoto.value,
      oldestPurchase: useOldestPurchase.value,
      splitByPurchase: splitByPurchase.value,
      purchaseDateFrom: purchaseDateFrom.value,
      purchaseDateTo: purchaseDateTo.value,
      orderBy: orderBy.value,
      orderDirection: orderDirection.value,
      page: page.value,
      q: query.value,
      loc: locIDs.value,
      tag: tagIDs.value,
      entityTypeIds: entityTypeIDs.value,
      fields: fields,
    };

    for (const key in push_query) {
      const val = push_query[key];
      const defaultVal = queryParamDefaultValues[key];
      if (
        (Array.isArray(val) &&
          Array.isArray(defaultVal) &&
          val.length == defaultVal.length &&
          val.every(v => (defaultVal as string[]).includes(v))) ||
        val === queryParamDefaultValues[key]
      ) {
        push_query[key] = undefined;
      }

      // Empirically seen to be unnecessary but according to router.push types,
      // booleans are not supported. This might be more stable.
      if (typeof push_query[key] === "boolean") {
        push_query[key] = String(val);
      }
    }

    await router.push({ query: push_query as LocationQueryRaw });

    const { data, error } = await api.items.getAll({
      q: query.value || "",
      parentIds: locIDs.value,
      entityTypeIds: effectiveEntityTypeIDs.value,
      tags: tagIDs.value,
      negateTags: negateTags.value,
      matchAllTags: matchAllTags.value,
      onlyWithoutPhoto: onlyWithoutPhoto.value,
      onlyWithPhoto: onlyWithPhoto.value,
      includeArchived: includeArchived.value,
      page: page.value,
      pageSize: pageSize.value,
      orderBy: orderBy.value,
      orderDirection: orderDirection.value,
      purchaseDateMode: useOldestPurchase.value ? "oldest" : "latest",
      splitByPurchase: splitByPurchase.value,
      purchaseDateFrom: purchaseDateFrom.value || undefined,
      purchaseDateTo: purchaseDateTo.value || undefined,
      fields,
    });

    function resetItems() {
      page.value = Math.max(1, page.value - 1);
      loading.value = false;
      total.value = 0;
      items.value = [];
      summaryTotals.value = { totalSpent: 0, stockValue: 0, builtValue: 0 };
    }

    if (error) {
      resetItems();
      toast.error(t("items.toast.failed_search_items"));
      return;
    }

    if (!data.items || data.items.length === 0) {
      resetItems();
      return;
    }

    total.value = data.total;
    items.value = data.items;
    summaryTotals.value = {
      totalSpent: data.totalSpent ?? 0,
      stockValue: data.stockValue ?? 0,
      builtValue: data.builtValue ?? 0,
    };

    loading.value = false;
    initialSearch.value = false;
  }

  watchDebounced([page, pageSize, query, selectedTags, selectedLocations, selectedEntityTypes], search, {
    debounce: 250,
    maxWait: 1000,
  });

  watchDebounced(
    [purchaseDateFrom, purchaseDateTo],
    () => {
      page.value = 1;
      search();
    },
    { debounce: 250, maxWait: 1000 }
  );

  async function submit() {
    // Set URL Params
    const fields = [];
    for (const t of fieldTuples.value) {
      if (t[0] && t[1]) {
        fields.push(`${t[0]}=${t[1]}`);
      }
    }

    // Reset Pagination
    page.value = 1;

    // Perform Search
    await search();
  }

  async function reset() {
    // Set URL Params
    const fields = [];
    for (const t of fieldTuples.value) {
      if (t[0] && t[1]) {
        fields.push(`${t[0]}=${t[1]}`);
      }
    }

    await search();
  }

  const pagination = proxyRefs({
    page,
    pageSize,
    totalSize: total,
    setPage: (newPage: number) => {
      page.value = newPage;
    },
  });

  // saved search

  const savedSearchName = ref("");

  function saveCurrentSearch() {
    const name = savedSearchName.value.trim();
    if (!name) {
      toast.error(t("items.toast.saved_search_name_required")); // TODO: add this translation
      return;
    }

    preferences.value.savedSearches.push({
      name,
      query: JSON.stringify(route.query),
      id: crypto.randomUUID(),
    });

    savedSearchName.value = "";
    toast.success(t("items.toast.saved_search_saved")); // TODO: add this translation
  }

  function deleteSavedSearch(id: string) {
    const index = preferences.value.savedSearches.findIndex(s => s.id === id);
    if (index !== -1) {
      preferences.value.savedSearches.splice(index, 1);
      toast.success(t("items.toast.saved_search_deleted")); // TODO: add this translation
    }
  }

  async function applySavedSearch(id: string) {
    const savedSearch = preferences.value.savedSearches.find(s => s.id === id);

    const queryObj = JSON.parse(savedSearch!.query);

    await router.push({ query: queryObj });
    window.location.reload();
  }
</script>

<template>
  <BaseContainer>
    <div v-if="locations && tags">
      <div class="flex flex-wrap items-end gap-4 md:flex-nowrap">
        <div class="w-full">
          <Input v-model:model-value="query" :placeholder="$t('global.search')" class="h-12" />
          <div v-if="byAssetId" class="pl-2 pt-2 text-sm">
            <p>{{ $t("items.query_id", { id: parsedAssetId }) }}</p>
          </div>
        </div>
        <Button class="mb-auto h-12 w-full md:w-auto" @click.prevent="submit">
          <MdiLoading v-if="loading" class="animate-spin" />
          <MdiMagnify v-else />
          {{ $t("global.search") }}
        </Button>
      </div>

      <div class="flex w-full flex-wrap gap-2 py-2 md:flex-nowrap">
        <SearchFilter v-model="selectedLocations" :label="$t('global.locations')" :options="locationFlatTree" />
        <SearchFilter v-model="selectedTags" :label="$t('global.tags')" :options="tags" />
        <SearchFilter v-model="selectedEntityTypes" :label="$t('global.entity_types')" :options="entityTypes" />
        <Popover>
          <PopoverTrigger as-child>
            <Button size="sm" :variant="hasPurchasePeriod ? 'default' : 'outline'" class="gap-1.5">
              <MdiCalendarRange class="size-4" />
              {{ purchasePeriodLabel }}
            </Button>
          </PopoverTrigger>
          <PopoverContent class="z-40 w-[340px] sm:w-[480px]" align="start">
            <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <div class="flex flex-col gap-3">
                <p class="text-xs font-semibold text-muted-foreground">
                  {{ $t("items.purchase_period_custom") }}
                </p>
                <FormDatePicker v-model="purchaseDateFrom" :label="$t('items.purchase_period_from')" />
                <FormDatePicker v-model="purchaseDateTo" :label="$t('items.purchase_period_to')" />
                <Button v-if="hasPurchasePeriod" size="sm" variant="ghost" type="button" @click="clearPurchasePeriod">
                  {{ $t("items.clear_period") }}
                </Button>
              </div>
              <div class="flex flex-col gap-2 sm:border-l sm:pl-4">
                <p class="text-xs font-semibold text-muted-foreground">
                  {{ $t("items.purchase_period_presets") }}
                </p>
                <div class="grid grid-cols-2 gap-1.5">
                  <Button
                    v-for="preset in purchasePresets"
                    :key="preset.key"
                    size="sm"
                    :variant="isPurchasePresetActive(preset.key) ? 'default' : 'outline'"
                    type="button"
                    class="justify-start text-xs"
                    @click="applyPurchasePreset(preset.key)"
                  >
                    {{ $t(preset.labelKey) }}
                  </Button>
                </div>
              </div>
            </div>
          </PopoverContent>
        </Popover>
        <Popover>
          <PopoverTrigger as-child>
            <Button size="sm" variant="outline"> {{ $t("items.options") }}</Button>
          </PopoverTrigger>
          <PopoverContent class="z-40 flex flex-col gap-2">
            <Label class="flex cursor-pointer items-center">
              <Switch v-model="includeArchived" class="ml-auto" />
              <div class="grow" />
              <span class="text-right"> {{ $t("items.include_archive") }} </span>
            </Label>
            <Label class="flex cursor-pointer items-center">
              <Switch v-model="fieldSelector" class="ml-auto" />
              <div class="grow" />
              <span class="text-right"> {{ $t("items.field_selector") }} </span>
            </Label>
            <Label class="flex cursor-pointer items-center">
              <Switch v-model="negateTags" class="ml-auto" />
              <div class="grow" />
              <span class="text-right"> {{ $t("items.negate_tags") }} </span>
            </Label>
            <Label class="flex cursor-pointer items-center">
              <Switch v-model="matchAllTags" class="ml-auto" />
              <div class="grow" />
              <span class="text-right"> {{ $t("items.match_all_tags") }} </span>
            </Label>
            <Label class="flex cursor-pointer items-center">
              <Switch v-model="onlyWithoutPhoto" class="ml-auto" />
              <div class="grow" />
              <span class="text-right"> {{ $t("items.only_without_photo") }} </span>
            </Label>
            <Label class="flex cursor-pointer items-center">
              <Switch v-model="onlyWithPhoto" class="ml-auto" />
              <div class="grow" />
              <span class="text-right"> {{ $t("items.only_with_photo") }} </span>
            </Label>
            <Separator />
            <Label class="flex cursor-pointer items-center">
              <Switch v-model="splitByPurchase" class="ml-auto" />
              <div class="grow" />
              <span class="text-right"> {{ $t("items.split_by_purchase") }} </span>
            </Label>
            <Label class="flex cursor-pointer items-center" :class="{ 'opacity-50 pointer-events-none': splitByPurchase }">
              <Switch v-model="useOldestPurchase" :disabled="splitByPurchase" class="ml-auto" />
              <div class="grow" />
              <span class="text-right"> {{ $t("items.use_oldest_purchase") }} </span>
            </Label>
            <Label class="flex cursor-pointer flex-col gap-2">
              <span class="text-right">
                <span class="text-right"> {{ $t("items.order_by") }} </span>
              </span>

              <Select v-model="orderBy">
                <SelectTrigger>
                  <SelectValue :placeholder="$t('items.order_by')" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="name"> {{ $t("items.name") }} </SelectItem>
                  <SelectItem value="createdAt"> {{ $t("items.created_at") }} </SelectItem>
                  <SelectItem value="updatedAt"> {{ $t("items.updated_at") }} </SelectItem>
                  <SelectItem value="assetId"> {{ $t("items.asset_id") }} </SelectItem>
                  <SelectItem value="purchasePrice"> {{ $t("items.purchase_price") }} </SelectItem>
                  <SelectItem value="purchaseDate"> {{ $t("purchases.fields.date") }} </SelectItem>
                  <SelectItem value="purchaseFrom"> {{ $t("purchases.fields.vendor") }} </SelectItem>
                  <SelectItem value="orderNumber"> {{ $t("purchases.fields.order_number") }} </SelectItem>
                  <SelectItem value="unitPrice"> {{ $t("purchases.fields.unit_price") }} </SelectItem>
                  <SelectItem value="totalSpent"> {{ $t("purchases.fields.total") }} </SelectItem>
                  <SelectItem value="location"> {{ $t("items.location") }} </SelectItem>
                  <SelectItem value="totalStock"> {{ $t("items.total_stock") }} </SelectItem>
                  <SelectItem value="usedInBuilds"> {{ $t("items.used_in_builds") }} </SelectItem>
                  <SelectItem value="quantity"> {{ $t("items.in_stock") }} </SelectItem>
                  <SelectItem value="insured"> {{ $t("items.insured") }} </SelectItem>
                  <SelectItem value="archived"> {{ $t("items.archived") }} </SelectItem>
                </SelectContent>
              </Select>
            </Label>
            <Select v-model="orderDirection">
              <SelectTrigger>
                <SelectValue :placeholder="$t('items.order_direction')" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="asc"> {{ $t("items.asc") }} </SelectItem>
                <SelectItem value="desc"> {{ $t("items.desc") }} </SelectItem>
              </SelectContent>
            </Select>

            <Separator />
            <Button @click="reset"> {{ $t("items.reset_search") }} </Button>
          </PopoverContent>
        </Popover>
        <div class="grow" />
        <Popover>
          <PopoverTrigger as-child>
            <Button size="sm" variant="outline"> {{ $t("items.saved_searches") }}</Button>
          </PopoverTrigger>
          <PopoverContent class="z-40 w-[325px]" align="end">
            <p class="text-base">{{ $t("items.saved_searches") }}</p>
            <div class="mt-2 flex flex-col gap-1">
              <div v-for="saved in preferences.savedSearches" :key="saved.id" class="flex items-center gap-1">
                <Button
                  variant="ghost"
                  size="sm"
                  class="h-9 grow justify-start truncate"
                  @click="applySavedSearch(saved.id)"
                >
                  {{ saved.name }}
                </Button>
                <Button variant="destructive" size="icon" @click="deleteSavedSearch(saved.id)">
                  <MdiDelete />
                </Button>
              </div>
              <p v-if="preferences.savedSearches.length === 0" class="text-sm text-muted-foreground">
                {{ $t("items.no_saved_searches") }}
              </p>
            </div>
            <Separator class="my-2" />
            <div class="flex items-center gap-2">
              <Input
                v-model="savedSearchName"
                :placeholder="$t('items.saved_search_name')"
                @keydown.enter="saveCurrentSearch"
              />
              <Button class="h-10" @click="saveCurrentSearch"> {{ $t("global.save") }} </Button>
            </div>
          </PopoverContent>
        </Popover>
        <Popover>
          <PopoverTrigger as-child>
            <Button size="sm" variant="outline"> {{ $t("items.tips") }}</Button>
          </PopoverTrigger>
          <PopoverContent class="z-40 w-[325px]" align="end">
            <p class="text-base">{{ $t("items.tips_sub") }}</p>
            <ul class="mt-1 list-disc pl-6 text-sm">
              <li>
                {{ $t("items.tip_1") }}
              </li>
              <li>
                {{ $t("items.tip_2") }}
              </li>
              <li>
                {{ $t("items.tip_3") }}
              </li>
              <li>
                {{ $t("items.tip_4") }}
              </li>
            </ul>
          </PopoverContent>
        </Popover>
      </div>
      <div v-if="fieldSelector" class="flex flex-col gap-2 pb-2">
        <p>{{ $t("items.custom_fields") }}</p>
        <div v-for="(f, idx) in fieldTuples" :key="idx" class="flex flex-wrap gap-2">
          <div class="flex w-full flex-col gap-1 md:w-auto md:grow">
            <Label> {{ $t("items.field") }} </Label>
            <Select v-model="fieldTuples[idx]![0]" @update:model-value="fetchValues(f[0])">
              <SelectTrigger>
                <SelectValue :placeholder="$t('items.select_field')" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem v-for="field in allFields" :key="field" :value="field"> {{ field }} </SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div class="flex w-full flex-col gap-1 md:w-auto md:grow">
            <Label> {{ $t("items.field_value") }} </Label>
            <Select v-model="fieldTuples[idx]![1]">
              <SelectTrigger>
                <SelectValue :placeholder="$t('items.select_value')" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem v-for="value in fieldValuesCache[f[0]]" :key="value" :value="value">
                  {{ value }}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>
          <Button variant="destructive" type="button" size="icon" class="my-auto" @click="fieldTuples.splice(idx, 1)">
            <MdiDelete />
          </Button>
        </div>
        <Button type="button" size="sm" class="mt-2" @click="() => fieldTuples.push(['', ''])">
          {{ $t("items.add") }}
        </Button>
      </div>
    </div>

    <section>
      <div class="mb-4 grid grid-cols-1 gap-3 sm:grid-cols-3">
        <div class="rounded-lg border bg-card p-3 text-card-foreground shadow-sm">
          <p class="text-xs font-medium text-muted-foreground">{{ $t("items.summary_purchased") }}</p>
          <p class="mt-1 text-lg font-semibold">
            <Currency :amount="summaryTotals.totalSpent" />
          </p>
        </div>
        <div class="rounded-lg border bg-card p-3 text-card-foreground shadow-sm">
          <p class="text-xs font-medium text-muted-foreground">{{ $t("items.summary_stock_value") }}</p>
          <p class="mt-1 text-lg font-semibold">
            <Currency :amount="summaryTotals.stockValue" />
          </p>
        </div>
        <div class="rounded-lg border bg-card p-3 text-card-foreground shadow-sm">
          <p class="text-xs font-medium text-muted-foreground">{{ $t("items.summary_built_value") }}</p>
          <p class="mt-1 text-lg font-semibold">
            <Currency :amount="summaryTotals.builtValue" />
          </p>
        </div>
      </div>
      <ItemViewSelectable
        :title="$t('global.results')"
        :items="items"
        :location-flat-tree="locationFlatTree"
        :pagination="pagination"
        disable-sort
        @refresh="async () => search()"
      />
    </section>
  </BaseContainer>
</template>
