import { beforeEach, expect } from 'vitest';

// A test that asserts nothing proves nothing: fail it.
beforeEach(() => {
  expect.hasAssertions();
});
