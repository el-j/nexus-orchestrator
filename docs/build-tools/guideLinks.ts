/**
 * guideLinks.ts: where a link inside a guide should point on the built site. Used by the build
 * when it renders a guide to HTML.
 */

const REPO_BLOB = 'https://github.com/el-j/nexus-orchestrator/blob/main';

/**
 * Links between guides become site pages, other relative links point at the file in the
 * repository, absolute and in-page links stay. `base` is the site's base path
 * ("/nexus-orchestrator/"); `slugs` are the guides that have a page.
 */
export function guideLink(href: string, base: string, slugs: readonly string[]): string {
  if (/^([a-z][a-z0-9+.-]*:|#|\/)/i.test(href)) return href;
  const doc = /^([\w-]+)\.md(#.*)?$/.exec(href);
  if (doc) {
    const hash = doc[2] ?? '';
    return slugs.includes(doc[1])
      ? `${base}guides/${doc[1]}/${hash}`
      : `${REPO_BLOB}/docs/${doc[1]}.md${hash}`;
  }
  if (href.startsWith('../')) return `${REPO_BLOB}/${href.replace(/^(\.\.\/)+/, '')}`;
  return `${REPO_BLOB}/docs/${href}`;
}
