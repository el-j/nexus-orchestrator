import { ref, type Ref } from 'vue';

/**
 * Uploads chosen files into a project's brain one after the other, showing progress and a summary.
 * `ingest` stores one file and returns how many sections it made; `projectPath` is empty until a project is chosen.
 */
export function useUploadIngest(ingest: (file: File) => Promise<number>, projectPath: Ref<string>) {
  const ingesting = ref(false);
  const ingestProgress = ref('');
  const ingestResult = ref('');
  const fileInputRef = ref<HTMLInputElement | null>(null);

  /** Handles the file picker: ingests every chosen file, then clears the picker. */
  async function onFilesSelected(e: Event): Promise<void> {
    const files = (e.target as HTMLInputElement).files;
    if (!files || !projectPath.value) return;
    ingesting.value = true;
    ingestProgress.value = '';
    ingestResult.value = '';
    let totalSections = 0;
    for (let i = 0; i < files.length; i++) {
      ingestProgress.value = `Ingesting ${i + 1}/${files.length}: ${files[i].name}…`;
      totalSections += await ingest(files[i]);
    }
    ingesting.value = false;
    ingestProgress.value = '';
    ingestResult.value = `Ingested ${totalSections} sections from ${files.length} file${files.length !== 1 ? 's' : ''}.`;
    // Reset input
    if (fileInputRef.value) fileInputRef.value.value = '';
  }

  return { ingesting, ingestProgress, ingestResult, fileInputRef, onFilesSelected };
}
