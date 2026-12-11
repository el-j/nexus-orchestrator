/**
 * useDownloads.ts — the state behind the downloads page: the detected platform, the release channel
 * and its latest tag, and the download links and install commands built from them.
 */

import { ref, computed, onMounted } from 'vue';
import { DESKTOP_ASSETS, CLI_ASSETS } from '../data/downloads';

const REPO = 'el-j/nexus-orchestrator';

/** The part of the User-Agent Client Hints API this page reads (not yet in the DOM typings). */
interface NavigatorWithUAData extends Navigator {
  userAgentData?: {
    architecture?: string;
    getHighEntropyValues?: (hints: string[]) => Promise<{ architecture?: string }>;
  };
}

/** The platform this browser runs on: a label for people and the key of the matching download card. */
export interface DetectedPlatform {
  label: string;
  key: string;
}

/** True when the browser reports an ARM Mac, by client hints, the user agent or the GPU name. */
async function isAppleSilicon(ua: string): Promise<boolean> {
  try {
    const uad = (navigator as NavigatorWithUAData).userAgentData;
    if (uad?.getHighEntropyValues) {
      const hints = await uad.getHighEntropyValues(['architecture']);
      if (/arm/i.test(hints.architecture || '')) return true;
    } else if (uad?.architecture && /arm/i.test(uad.architecture)) {
      return true;
    }
  } catch {
    /* ignore */
  }
  if (/ARM64|arm64/i.test(ua)) return true;
  try {
    const canvas = document.createElement('canvas');
    const gl =
      canvas.getContext('webgl') ||
      (canvas.getContext('experimental-webgl') as WebGLRenderingContext | null);
    const ext = gl?.getExtension('WEBGL_debug_renderer_info');
    if (gl && ext) {
      const renderer = (gl.getParameter(ext.UNMASKED_RENDERER_WEBGL) as string) || '';
      if (/apple\s+m\d|apple\s+gpu/i.test(renderer)) return true;
    }
  } catch {
    /* ignore */
  }
  return false;
}

/** Works out which download card to recommend from the browser's platform and user agent. */
export async function detectPlatform(): Promise<DetectedPlatform> {
  const ua = navigator.userAgent || '';
  const platform = navigator.platform || '';
  if (/Mac/i.test(platform)) {
    return (await isAppleSilicon(ua))
      ? { label: 'macOS (Apple Silicon)', key: 'mac-arm' }
      : { label: 'macOS (architecture unknown — choose below)', key: '' };
  }
  if (/Win/i.test(platform)) return { label: 'Windows 64-bit', key: 'win' };
  if (/Linux/i.test(platform)) {
    const arm = /aarch64|arm64/i.test(ua);
    return { label: arm ? 'Linux ARM64' : 'Linux 64-bit', key: arm ? 'linux-arm' : 'linux' };
  }
  return { label: 'Unknown — choose below', key: '' };
}

/** The tag of the newest prerelease on GitHub, or null when there is none. */
async function fetchLatestPrerelease(): Promise<string | null> {
  const resp = await fetch(`https://api.github.com/repos/${REPO}/releases?per_page=20`);
  if (!resp.ok) return null;
  const releases: Array<{ prerelease: boolean; tag_name: string }> = await resp.json();
  return releases.find((r) => r.prerelease)?.tag_name ?? null;
}

/** State and derived links for the downloads page; call once from the page's setup. */
export function useDownloads() {
  // Baked in at SSG build time — 'beta' on develop, 'stable' on main.
  const channel = import.meta.env.VITE_DOCS_CHANNEL === 'beta' ? 'beta' : 'stable';
  const detectedOS = ref('Detecting...');
  const detectedKey = ref('');
  // For beta: the latest prerelease tag fetched from the GitHub API at runtime.
  const latestTag = ref<string | null>(null);
  const tagLoading = ref(channel === 'beta');
  const tagError = ref(false);

  onMounted(async () => {
    const detected = await detectPlatform();
    detectedOS.value = detected.label;
    detectedKey.value = detected.key;
    if (channel !== 'beta') return;
    try {
      latestTag.value = await fetchLatestPrerelease();
    } catch {
      tagError.value = true;
    } finally {
      tagLoading.value = false;
    }
  });

  function isRecommended(osKey: string) {
    return detectedKey.value && detectedKey.value === osKey;
  }

  // Stable always uses /releases/latest/download.
  // Beta uses the resolved prerelease tag; falls back to /latest if the API call failed.
  const baseURL = computed(() =>
    channel === 'beta' && latestTag.value
      ? `https://github.com/${REPO}/releases/download/${latestTag.value}`
      : `https://github.com/${REPO}/releases/latest/download`,
  );
  const vsixURL = computed(() => `${baseURL.value}/nexus-orchestrator.vsix`);
  const desktopCards = computed(() =>
    DESKTOP_ASSETS.map((a) => ({ ...a, url: `${baseURL.value}/${a.file}` })),
  );
  const cliCards = computed(() =>
    CLI_ASSETS.map((a) => ({ ...a, url: `${baseURL.value}/${a.file}` })),
  );
  const checksumURL = computed(() => `${baseURL.value}/SHA256SUMS.txt`);

  const installRef = computed(() =>
    channel === 'beta' && latestTag.value ? latestTag.value : 'main',
  );
  const installScript = computed(
    () =>
      `curl -sSfL https://raw.githubusercontent.com/${REPO}/${installRef.value}/scripts/install.sh | sh`,
  );
  const installDesktopScript = computed(() => `${installScript.value} -s -- --desktop`);

  const verifyWith = (os: string, cmd: string) =>
    computed(
      () => `# Download checksums
curl -sSfLO ${checksumURL.value}

# Verify (${os})
${cmd}`,
    );
  const verifyMac = verifyWith('macOS', 'shasum -a 256 -c SHA256SUMS.txt --ignore-missing');
  const verifyLinux = verifyWith('Linux', 'sha256sum -c SHA256SUMS.txt --ignore-missing');
  const verifyWin = `# PowerShell
Get-FileHash .\\nexus-orchestrator-windows-amd64.zip -Algorithm SHA256
# Compare with SHA256SUMS.txt`;

  return {
    channel,
    detectedOS,
    latestTag,
    tagLoading,
    tagError,
    isRecommended,
    vsixURL,
    desktopCards,
    cliCards,
    checksumURL,
    installScript,
    installDesktopScript,
    verifyMac,
    verifyLinux,
    verifyWin,
  };
}
