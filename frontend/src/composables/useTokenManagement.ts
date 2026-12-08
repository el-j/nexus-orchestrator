import { ref, type Ref } from 'vue';
import { setApiToken, updateRuntimeConfig } from '../types/wails';

/** Which of the two daemon tokens an action is about. */
export type TokenKind = 'api' | 'mcp';

/** What `useTokenManagement` needs from the settings page. */
export interface TokenManagementDeps {
  /** Reads the runtime configuration again after a token changed. */
  loadConfig: () => Promise<void> | void;
  /** The API token this browser sends; kept in step with a rotated or removed token. */
  browserApiToken: Ref<string>;
  /** Asks the user to confirm before the action runs. */
  confirm: (title: string, message: string, onConfirm: () => void) => void;
}

/** The label of a token kind in messages. */
const label = (kind: TokenKind): string => (kind === 'api' ? 'HTTP API' : 'MCP');

/**
 * Rotating, disabling and copying the daemon's API and MCP tokens. One action runs at a time;
 * a new token is shown once so it can be copied.
 */
export function useTokenManagement({ loadConfig, browserApiToken, confirm }: TokenManagementDeps) {
  const newToken = ref<{ kind: TokenKind; value: string } | null>(null);
  const tokenError = ref<string | null>(null);
  const tokenOperation = ref<{ kind: TokenKind; action: 'rotate' | 'disable' } | null>(null);

  /** Whether this action on this token is running now (its button shows a spinner). */
  function isTokenActionBusy(kind: TokenKind, action: 'rotate' | 'disable'): boolean {
    return tokenOperation.value?.kind === kind && tokenOperation.value?.action === action;
  }

  /** Replaces the token with a new one and shows it. */
  async function rotateToken(kind: TokenKind): Promise<void> {
    if (tokenOperation.value) return;
    newToken.value = null;
    tokenError.value = null;
    const update = kind === 'api' ? { rotateApiToken: true } : { rotateMcpToken: true };
    tokenOperation.value = { kind, action: 'rotate' };
    try {
      const cfg = await updateRuntimeConfig(update);
      const val = kind === 'api' ? cfg.apiToken : cfg.mcpToken;
      if (val) {
        newToken.value = { kind, value: val };
        if (kind === 'api') {
          setApiToken(val);
          browserApiToken.value = val;
        }
      }
      await loadConfig();
    } catch (e) {
      tokenError.value = e instanceof Error ? e.message : 'Failed to rotate token';
    } finally {
      tokenOperation.value = null;
    }
  }

  /** Removes token authentication from the endpoint, after the user confirms. */
  function disableToken(kind: TokenKind): void {
    confirm(
      `Disable ${label(kind)} token`,
      `This will remove token authentication from the ${label(kind)} endpoint.`,
      async () => {
        if (tokenOperation.value) return;
        const update = kind === 'api' ? { apiToken: '' } : { mcpToken: '' };
        tokenOperation.value = { kind, action: 'disable' };
        try {
          await updateRuntimeConfig(update);
          if (kind === 'api') {
            setApiToken('');
            browserApiToken.value = '';
          }
          newToken.value = null;
          tokenError.value = null;
          await loadConfig();
        } catch (e) {
          tokenError.value = e instanceof Error ? e.message : 'Failed to disable token';
        } finally {
          tokenOperation.value = null;
        }
      },
    );
  }

  const tokenCopied = ref(false);
  let tokenCopyTimer: ReturnType<typeof setTimeout> | null = null;

  /** Copies the freshly generated token; the confirmation lasts two seconds. */
  async function copyToken(): Promise<void> {
    // The Copy button only exists while a freshly generated token is shown.
    const token = newToken.value!.value;
    try {
      await navigator.clipboard.writeText(token);
      tokenCopied.value = true;
      if (tokenCopyTimer) clearTimeout(tokenCopyTimer);
      tokenCopyTimer = setTimeout(() => {
        tokenCopied.value = false;
      }, 2000);
    } catch {
      /* clipboard unavailable */
    }
  }

  return {
    newToken,
    tokenError,
    tokenOperation,
    isTokenActionBusy,
    rotateToken,
    disableToken,
    tokenCopied,
    copyToken,
  };
}
