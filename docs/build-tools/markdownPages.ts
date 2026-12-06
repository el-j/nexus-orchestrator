/**
 * markdownPages.ts: a Vite plugin that renders a markdown file to HTML while the site is built.
 *
 *   import page from '../../api-reference.md?page';   // { html, toc }
 *   import page from '../../using-nexus.md?guide';    // the same, with links between guides rewritten
 *
 * The browser then receives finished HTML and its table of contents, not the markdown and the
 * parser that would render it.
 */
import { readFileSync } from 'node:fs';
import type { Plugin } from 'vite';
import { guideCatalog } from '../src/data/guideCatalog.ts';
import { renderMarkdown } from '../src/utils/markdown.ts';
import { guideLink } from './guideLinks.ts';

const REQUEST = /^(.+\.md)\?(page|guide)$/;

/** Creates the plugin; guides are rewritten against the site's base path. */
export function markdownPages(): Plugin {
  let base = '/';
  const slugs = guideCatalog.map((g) => g.slug);
  return {
    name: 'nexus-markdown-pages',
    enforce: 'pre',
    configResolved(config) {
      base = config.base;
    },
    load(id) {
      const request = REQUEST.exec(id);
      if (!request) return null;
      const [, file, kind] = request;
      this.addWatchFile(file);
      const linkHref =
        kind === 'guide' ? (href: string) => guideLink(href, base, slugs) : undefined;
      const page = renderMarkdown(readFileSync(file, 'utf8'), { linkHref });
      return `export default ${JSON.stringify(page)};`;
    },
  };
}
