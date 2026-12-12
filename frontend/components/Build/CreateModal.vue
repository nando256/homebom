<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import { toast } from "@/components/ui/sonner";
  import { DialogID } from "@/components/ui/dialog-provider/utils";
  import { useDialog } from "~/components/ui/dialog-provider";
  import BaseModal from "@/components/App/CreateModal.vue";
  import FormTextField from "~/components/Form/TextField.vue";
  import FormTextArea from "~/components/Form/TextArea.vue";
  import { Button } from "~/components/ui/button";

  const emit = defineEmits<{ created: [id: string] }>();
  const { closeDialog } = useDialog();
  const api = useUserApi();
  const { t } = useI18n();

  const loading = ref(false);
  const form = reactive({
    name: "",
    description: "",
  });

  function reset() {
    form.name = "";
    form.description = "";
    loading.value = false;
  }

  async function create() {
    if (loading.value) return;
    loading.value = true;

    const { data, error } = await api.builds.create({
      name: form.name.trim(),
      description: form.description.trim(),
      status: "draft",
      items: [],
    });

    if (error || !data) {
      toast.error(t("builds.toast.create_failed"));
      loading.value = false;
      return;
    }

    toast.success(t("builds.toast.created"));
    const createdId = data.id;
    reset();
    closeDialog(DialogID.CreateBuild);
    emit("created", createdId);
  }
</script>

<template>
  <BaseModal :dialog-id="DialogID.CreateBuild" :title="$t('builds.new_build')" hide-footer>
    <form class="flex min-w-0 flex-col gap-3" @submit.prevent="create">
      <FormTextField
        v-model="form.name"
        :autofocus="true"
        :label="$t('builds.fields.name')"
        :max-length="255"
        :min-length="1"
        required
      />
      <FormTextArea v-model="form.description" :label="$t('builds.fields.description')" :max-length="2500" />
      <div class="mt-2 flex justify-end">
        <Button type="submit" :loading="loading">{{ $t("global.create") }}</Button>
      </div>
    </form>
  </BaseModal>
</template>
