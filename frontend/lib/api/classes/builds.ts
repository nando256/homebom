import { BaseAPI, route } from "../base";
import type { BuildCreate, BuildOut, BuildSummary, BuildUpdate } from "../types/data-contracts";

export class BuildsApi extends BaseAPI {
  getAll() {
    return this.http.get<BuildSummary[]>({ url: route("/builds") });
  }

  create(body: BuildCreate) {
    return this.http.post<BuildCreate, BuildOut>({ url: route("/builds"), body });
  }

  get(id: string) {
    return this.http.get<BuildOut>({ url: route(`/builds/${id}`) });
  }

  update(id: string, body: BuildUpdate) {
    return this.http.put<BuildUpdate, BuildOut>({ url: route(`/builds/${id}`), body });
  }

  delete(id: string, releaseStock = false) {
    return this.http.delete<void>({ url: route(`/builds/${id}`, { releaseStock }) });
  }

  consume(id: string, force = false) {
    return this.http.post<Record<string, never>, BuildOut>({
      url: route(`/builds/${id}/consume`, force ? { force: true } : undefined),
      body: {},
    });
  }

  release(id: string) {
    return this.http.post<Record<string, never>, BuildOut>({
      url: route(`/builds/${id}/release`),
      body: {},
    });
  }

  uploadImage(id: string, file: File) {
    const formData = new FormData();
    formData.append("file", file);
    return this.http.post<FormData, BuildOut>({
      url: route(`/builds/${id}/image`),
      data: formData,
    });
  }

  deleteImage(id: string) {
    return this.http.delete<BuildOut>({
      url: route(`/builds/${id}/image`),
    });
  }
}
