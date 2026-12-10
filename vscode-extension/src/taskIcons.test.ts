import { describe, expect, it, vi } from 'vitest';

vi.mock('vscode', () => ({
  ThemeIcon: class {
    constructor(public id: string) {}
  },
}));

import { taskStatusIcon } from './taskIcons';

describe('taskStatusIcon', () => {
  it.each([
    ['QUEUED', 'clock'],
    ['PROCESSING', 'loading~spin'],
    ['COMPLETED', 'pass'],
    ['FAILED', 'error'],
    ['CANCELLED', 'circle-slash'],
    ['TOO_LARGE', 'file-binary'],
    ['WAITING', 'watch'],
    ['NO_PROVIDER', 'plug'],
    ['DRAFT', 'edit'],
    ['BACKLOG', 'checklist'],
  ])('shows %s as %s', (status, id) => {
    expect((taskStatusIcon(status) as unknown as { id: string }).id).toBe(id);
  });

  it('shows a question mark for a status it does not know', () => {
    expect((taskStatusIcon('SOMETHING_NEW') as unknown as { id: string }).id).toBe('question');
  });
});
