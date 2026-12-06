/**
 * guides.ts: the guides of the site. Each is a markdown file of the repository's docs/ folder,
 * rendered to HTML by the build (build-tools/markdownPages.ts), so the site and the repository
 * cannot drift apart and the browser never carries a markdown parser.
 */
import type { RenderedMarkdown } from '../utils/markdown';
import { guideCatalog, type GuideEntry } from './guideCatalog';
import usingNexus from '../../using-nexus.md?guide';
import howWork from '../../how-work-reaches-nexus.md?guide';
import subscriptions from '../../delegating-subscriptions.md?guide';
import streaming from '../../streaming.md?guide';
import policy from '../../rulebased-workflow.md?guide';
import planFiles from '../../plan-files.md?guide';
import modelBridge from '../../vscode-model-bridge.md?guide';
import tokenEconomy from '../../token-economy.md?guide';
import switchingProviders from '../../switching-providers.md?guide';
import subscriptionBridges from '../../subscription-bridges.md?guide';
import standaloneClis from '../../standalone-clis.md?guide';
import unifiedOrchestration from '../../unified-orchestration.md?guide';

/** One guide: its identity and its rendered page (HTML and table of contents). */
export interface Guide extends GuideEntry {
  page: RenderedMarkdown;
}

const pages: Record<string, RenderedMarkdown> = {
  'using-nexus': usingNexus,
  'how-work-reaches-nexus': howWork,
  'delegating-subscriptions': subscriptions,
  streaming: streaming,
  'rulebased-workflow': policy,
  'plan-files': planFiles,
  'vscode-model-bridge': modelBridge,
  'token-economy': tokenEconomy,
  'switching-providers': switchingProviders,
  'subscription-bridges': subscriptionBridges,
  'standalone-clis': standaloneClis,
  'unified-orchestration': unifiedOrchestration,
};

/** The guides, in the order the index lists them. */
export const guides: Guide[] = guideCatalog.map((entry) => ({ ...entry, page: pages[entry.slug] }));
