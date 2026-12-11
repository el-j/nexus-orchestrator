import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vitest';
import DocTable from './DocTable.vue';

describe('DocTable', () => {
  it('shows the headers and one striped row per entry through the row slot', () => {
    const w = mount(DocTable, {
      props: {
        headers: ['Name', 'Kind'],
        rows: [
          { n: 'a', k: 'x' },
          { n: 'b', k: 'y' },
        ],
      },
      slots: {
        row: '<template #row="{ row }"><td>{{ row.n }}</td><td>{{ row.k }}</td></template>',
      },
    });
    expect(w.findAll('th').map((h) => h.text())).toEqual(['Name', 'Kind']);
    const rows = w.findAll('tbody tr');
    expect(rows.map((r) => r.text())).toEqual(['ax', 'by']);
    expect(rows[0].classes()).not.toEqual(rows[1].classes());
  });
});
