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
  const selectedImage = ref<File | null>(null);
  const form = reactive({
    name: "",
    description: "",
  });

  function reset() {
    form.name = "";
    form.description = "";
    selectedImage.value = null;
    loading.value = false;
  }

  function onFileChange(e: Event) {
    const input = e.target as HTMLInputElement;
    selectedImage.value = input.files?.[0] ?? null;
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

    const createdId = data.id;
    if (selectedImage.value) {
      const { error: imgErr } = await api.builds.uploadImage(createdId, selectedImage.value);
      if (imgErr) {
        toast.error(t("builds.toast.image_upload_failed"));
      }
    }
    toast.success(t("builds.toast.created"));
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
      <div class="flex flex-col gap-1.5">
        <label class="text-sm font-medium">{{ $t("builds.fields.image") }}</label>
        <input
          type="file"
          accept="image/*"
          class="text-sm file:mr-3 file:rounded-md file:border-0 file:bg-primary file:px-3 file:py-1.5 file:text-xs file:font-medium file:text-primary-foreground hover:file:bg-primary/90"
          @change="onFileChange"
        />
      </div>
      <div class="mt-2 flex justify-end">
        <Button type="submit" :loading="loading">{{ $t("global.create") }}</Button>
      </div>
    </form>
  </BaseModal>
</template>
