import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { markdownPages } from './markdownPages.ts';

type LoadContext = { addWatchFile: (file: string) => void };
type Hooks = {
  configResolved: (config: { base: string }) => void;
  load: (this: LoadContext, id: string) => string | null;
};

describe('markdownPages', () => {
  let dir: string;
  let file: string;
  let watched: string[];
  let plugin: Hooks;

  const load = (id: string) =>
    plugin.load.call({ addWatchFile: (f: string) => watched.push(f) }, id);
  const render = (id: string) =>
    JSON.parse(
      load(id)!
        .replace(/^export default /, '')
        .replace(/;$/, ''),
    );

  beforeEach(() => {
    dir = mkdtempSync(join(tmpdir(), 'md-pages-'));
    file = join(dir, 'page.md');
    writeFileSync(
      file,
      '# Title\n\n## Section\n\nSee [the guide](streaming.md#events) and [x](other.md).\n',
    );
    watched = [];
    plugin = markdownPages() as unknown as Hooks;
    plugin.configResolved({ base: '/site/' });
  });
  afterEach(() => rmSync(dir, { recursive: true, force: true }));

  it('leaves every other module alone', () => {
    expect(load(join(dir, 'page.md'))).toBeNull();
    expect(load('/src/main.ts?page')).toBeNull();
  });

  it('renders a ?page request to HTML and a table of contents, without touching links', () => {
    const page = render(`${file}?page`);
    expect(page.html).toContain('<h2 id="section">Section</h2>');
    expect(page.html).toContain('href="streaming.md#events"');
    expect(page.toc).toEqual([{ id: 'section', label: 'Section', depth: 2 }]);
    expect(watched).toEqual([file]);
  });

  it('rewrites links between guides on a ?guide request, against the site base', () => {
    const page = render(`${file}?guide`);
    expect(page.html).toContain('href="/site/guides/streaming/#events"');
    expect(page.html).toContain(
      'href="https://github.com/el-j/nexus-orchestrator/blob/main/docs/other.md"',
    );
  });
});
