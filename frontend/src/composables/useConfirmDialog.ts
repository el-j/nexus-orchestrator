import { computed, reactive } from 'vue';

/**
 * One confirmation dialog: put `<AppConfirmDialog v-bind="confirmProps" v-on="confirmListeners" />` in the
 * template and call `showConfirm` to open it. The callback runs only if the user confirms; either answer closes it.
 */
export function useConfirmDialog() {
  const confirmDialog = reactive({
    open: false,
    title: '',
    message: '',
    onConfirm: () => {},
  });

  /** Opens the dialog with a title and message; `onConfirm` runs only if the user confirms. */
  function showConfirm(title: string, message: string, onConfirm: () => void): void {
    confirmDialog.title = title;
    confirmDialog.message = message;
    confirmDialog.onConfirm = onConfirm;
    confirmDialog.open = true;
  }

  const confirmProps = computed(() => ({
    open: confirmDialog.open,
    title: confirmDialog.title,
    message: confirmDialog.message,
    danger: true,
  }));
  const confirmListeners = {
    confirm: () => {
      confirmDialog.onConfirm();
      confirmDialog.open = false;
    },
    cancel: () => {
      confirmDialog.open = false;
    },
  };

  return { showConfirm, confirmProps, confirmListeners };
}
