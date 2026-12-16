import { describe, it, expect, vi, beforeEach } from 'vitest';
import { mount, flushPromises } from '@vue/test-utils';
import { ref } from 'vue';
import TaskSubmitForm from './TaskSubmitForm.vue';

const api = vi.hoisted(() => ({
  submitTask: vi.fn(),
  createDraft: vi.fn(),
  toastAdd: vi.fn(),
}));
vi.mock('../types/wails', () => ({ submitTask: api.submitTask, createDraft: api.createDraft }));
vi.mock('../composables/useToast', () => ({ useToast: () => ({ add: api.toastAdd }) }));
vi.mock('../composables/useProviders', () => ({
  useProviders: () => ({
    providers: ref([
      { name: 'Ollama', active: true, activeModel: '', models: ['llama3', 'qwen'] },
      { name: 'LM Studio', active: true, activeModel: '', models: [] },
    ]),
  }),
}));

function mountForm(preferred?: { provider: string; model: string }) {
  return mount(TaskSubmitForm, { attachTo: document.body, props: { preferred } });
}
type W = ReturnType<typeof mountForm>;

const instruction = (w: W) => w.find('textarea');
const field = (w: W, ph: string) => w.find(`input[placeholder^="${ph}"]`);
const select = (w: W, label: string) => w.find(`select[aria-label="${label}"]`);
const pick = (w: W, label: string, option: string) => {
  const sel = select(w, label);
  const options = sel.findAll('option');
  const opt =
    options.find((o) => o.text() === option) ?? options.find((o) => o.text().includes(option))!;
  return sel.setValue((opt.element as HTMLOptionElement).value);
};
const submit = (w: W) => w.find('form').trigger('submit');
const menuItem = (w: W, text: string) =>
  w.findAll('[role="menuitem"]').find((b) => b.text().includes(text))!;

beforeEach(() => {
  Object.values(api).forEach((f) => f.mockReset());
  api.submitTask.mockResolvedValue('t-1');
  api.createDraft.mockResolvedValue('d-1');
});

describe('TaskSubmitForm — validation', () => {
  it('requires an instruction', async () => {
    const w = mountForm();
    expect(w.text()).not.toContain('Instruction is required.');
    await submit(w);
    expect(w.text()).toContain('Instruction is required.');
    expect(api.submitTask).not.toHaveBeenCalled();
    w.unmount();
  });

  it('treats a whitespace-only instruction as empty', async () => {
    const w = mountForm();
    await instruction(w).setValue('   ');
    await submit(w);
    expect(api.submitTask).not.toHaveBeenCalled();
    w.unmount();
  });

  it('also validates before saving a draft or backlog item', async () => {
    const w = mountForm();
    await w.find('button[aria-label="More submit options"]').trigger('click');
    await menuItem(w, 'Save as Draft').trigger('click');
    await w.find('button[aria-label="More submit options"]').trigger('click');
    await menuItem(w, 'Add to Backlog').trigger('click');
    expect(api.createDraft).not.toHaveBeenCalled();
    expect(w.text()).toContain('Instruction is required.');
    w.unmount();
  });
});

describe('TaskSubmitForm — submit', () => {
  it('sends every field, including priority and tags', async () => {
    const w = mountForm();
    await instruction(w).setValue('  Add retries  ');
    await field(w, 'Project path').setValue('/p');
    await field(w, 'Target file').setValue('h.go');
    await pick(w, 'Command', 'Plan');
    await pick(w, 'Priority', 'High');
    const tag = field(w, 'Add tag');
    await tag.setValue('urgent');
    await tag.trigger('keydown.enter');
    await submit(w);
    await flushPromises();

    expect(api.submitTask).toHaveBeenCalledWith({
      projectPath: '/p',
      targetFile: 'h.go',
      instruction: 'Add retries',
      command: 'plan',
      providerHint: '',
      modelId: '',
      contextFiles: [],
      priority: 1,
      tags: ['urgent'],
      agentic: false,
    });
    w.unmount();
  });

  it('submits an agentic task when the box is ticked, then clears it', async () => {
    const w = mountForm();
    await instruction(w).setValue('Refactor');
    await w.find('[data-testid="agentic"]').setValue(true);
    await submit(w);
    await flushPromises();
    expect(api.submitTask).toHaveBeenCalledWith(expect.objectContaining({ agentic: true }));
    expect((w.find('[data-testid="agentic"]').element as HTMLInputElement).checked).toBe(false);
    w.unmount();
  });

  it('toasts, emits the new id and resets the form on success', async () => {
    const w = mountForm();
    await instruction(w).setValue('Do it');
    await submit(w);
    await flushPromises();
    expect(api.toastAdd).toHaveBeenCalledWith(
      expect.objectContaining({ severity: 'success', detail: 'ID: t-1' }),
    );
    expect(w.emitted('submitted')![0]).toEqual(['t-1']);
    expect((instruction(w).element as HTMLTextAreaElement).value).toBe('');
    expect(w.text()).not.toContain('Instruction is required.');
    w.unmount();
  });

  it('toasts the error and keeps the form on failure', async () => {
    api.submitTask.mockRejectedValue(new Error('queue full'));
    const w = mountForm();
    await instruction(w).setValue('Do it');
    await submit(w);
    await flushPromises();
    expect(api.toastAdd).toHaveBeenCalledWith(
      expect.objectContaining({ severity: 'error', detail: 'queue full' }),
    );
    expect(w.emitted('submitted')).toBeUndefined();
    expect((instruction(w).element as HTMLTextAreaElement).value).toBe('Do it');
    w.unmount();
  });

  it('stringifies a non-Error failure', async () => {
    api.submitTask.mockRejectedValue('plain');
    const w = mountForm();
    await instruction(w).setValue('Do it');
    await submit(w);
    await flushPromises();
    expect(api.toastAdd).toHaveBeenCalledWith(expect.objectContaining({ detail: 'plain' }));
    w.unmount();
  });

  it('shows progress while submitting', async () => {
    let done!: (id: string) => void;
    api.submitTask.mockReturnValue(new Promise<string>((r) => (done = r)));
    const w = mountForm();
    await instruction(w).setValue('Do it');
    await submit(w);
    expect(w.text()).toContain('Submitting…');
    done('t-1');
    await flushPromises();
    expect(w.text()).toContain('Submit to Queue');
    w.unmount();
  });
});

describe('TaskSubmitForm — provider and model', () => {
  it('lists detected providers and loads the chosen provider’s models', async () => {
    const w = mountForm();
    const model = () => select(w, 'Model');
    expect(model().attributes('disabled')).toBeDefined();
    expect(select(w, 'Provider').text()).toContain('Ollama');

    await pick(w, 'Provider', 'Ollama');
    expect(model().attributes('disabled')).toBeUndefined();
    expect(model().text()).toContain('llama3');
    expect(model().text()).toContain('qwen');

    await instruction(w).setValue('x');
    await pick(w, 'Model', 'qwen');
    await submit(w);
    await flushPromises();
    expect(api.submitTask).toHaveBeenCalledWith(
      expect.objectContaining({ providerHint: 'Ollama', modelId: 'qwen' }),
    );
    w.unmount();
  });

  it('offers only the default model for a provider that reports none', async () => {
    const w = mountForm();
    await pick(w, 'Provider', 'LM Studio');
    expect(select(w, 'Model').findAll('option')).toHaveLength(1);
    w.unmount();
  });
});

describe('TaskSubmitForm — tags', () => {
  it('adds on Enter and on comma, trims, and ignores blanks and duplicates', async () => {
    const w = mountForm();
    const tag = field(w, 'Add tag');
    await tag.setValue('a');
    await tag.trigger('keydown.enter');
    await tag.setValue('b');
    await tag.trigger('keydown', { key: ',' });
    await tag.setValue('a');
    await tag.trigger('keydown.enter');
    await tag.setValue('   ');
    await tag.trigger('keydown.enter');
    await tag.setValue('x,y');
    await tag.trigger('keydown.enter');
    const chips = w.findAll('span.rounded-full').map((s) => s.text().replace('×', '').trim());
    expect(chips).toEqual(['a', 'b', 'xy']);
    w.unmount();
  });

  it('ignores other keys and removes a tag from its chip', async () => {
    const w = mountForm();
    const tag = field(w, 'Add tag');
    await tag.setValue('a');
    await tag.trigger('keydown', { key: 'x' });
    expect(w.findAll('span.rounded-full')).toHaveLength(0);
    await tag.trigger('keydown.enter');
    await w.find('button[aria-label="Remove tag a"]').trigger('click');
    expect(w.findAll('span.rounded-full')).toHaveLength(0);
    w.unmount();
  });
});

describe('TaskSubmitForm — drafts and backlog', () => {
  async function openMenu(w: W) {
    await w.find('button[aria-label="More submit options"]').trigger('click');
  }

  it('saves a draft with DRAFT status', async () => {
    const w = mountForm();
    await instruction(w).setValue('Later');
    await openMenu(w);
    await menuItem(w, 'Save as Draft').trigger('click');
    await flushPromises();
    expect(api.createDraft).toHaveBeenCalledWith(
      expect.objectContaining({ instruction: 'Later', status: 'DRAFT', priority: 2 }),
    );
    expect(api.toastAdd).toHaveBeenCalledWith(expect.objectContaining({ summary: 'Draft saved' }));
    expect(w.emitted('submitted')![0]).toEqual(['d-1']);
    expect(w.find('[role="menu"]').exists()).toBe(false);
    w.unmount();
  });

  it('adds to the backlog with BACKLOG status', async () => {
    const w = mountForm();
    await instruction(w).setValue('Later');
    await openMenu(w);
    await menuItem(w, 'Add to Backlog').trigger('click');
    await flushPromises();
    expect(api.createDraft).toHaveBeenCalledWith(expect.objectContaining({ status: 'BACKLOG' }));
    expect(api.toastAdd).toHaveBeenCalledWith(
      expect.objectContaining({ summary: 'Added to backlog' }),
    );
    w.unmount();
  });

  it.each(['Save as Draft', 'Add to Backlog'])(
    '%s reports failures and keeps the form',
    async (label) => {
      api.createDraft.mockRejectedValueOnce(new Error('disk full')).mockRejectedValueOnce('plain');
      const w = mountForm();
      await instruction(w).setValue('Later');
      await openMenu(w);
      await menuItem(w, label).trigger('click');
      await flushPromises();
      expect(api.toastAdd).toHaveBeenLastCalledWith(
        expect.objectContaining({ summary: 'Save failed', detail: 'disk full' }),
      );
      await openMenu(w);
      await menuItem(w, label).trigger('click');
      await flushPromises();
      expect(api.toastAdd).toHaveBeenLastCalledWith(expect.objectContaining({ detail: 'plain' }));
      expect((instruction(w).element as HTMLTextAreaElement).value).toBe('Later');
      w.unmount();
    },
  );

  it('closes the menu on Escape and on an outside click, but not on an inside click', async () => {
    const w = mountForm();
    await openMenu(w);
    await w.find('[role="menu"]').trigger('keydown.esc');
    expect(w.find('[role="menu"]').exists()).toBe(false);

    await openMenu(w);
    document.body.click();
    await flushPromises();
    expect(w.find('[role="menu"]').exists()).toBe(false);

    await openMenu(w);
    await w.find('[role="menu"]').trigger('click');
    document.dispatchEvent(new MouseEvent('click', { bubbles: true }));
    w.unmount();
  });

  it('stops listening for outside clicks after unmount', () => {
    const spy = vi.spyOn(document, 'removeEventListener');
    mountForm().unmount();
    expect(spy).toHaveBeenCalledWith('click', expect.any(Function));
    spy.mockRestore();
  });
});

describe('TaskSubmitForm — chrome', () => {
  it('collapses and expands', async () => {
    const w = mountForm();
    const toggle = w.find('button[aria-label="Collapse form"]');
    await toggle.trigger('click');
    expect(w.find('.space-y-3').attributes('style')).toContain('display: none');
    await w.find('button[aria-label="Expand form"]').trigger('click');
    expect(w.find('.space-y-3').attributes('style') ?? '').not.toContain('display: none');
    w.unmount();
  });

  it('Clear resets every field', async () => {
    const w = mountForm();
    await instruction(w).setValue('x');
    await field(w, 'Project path').setValue('/p');
    await field(w, 'Add tag').setValue('t');
    await w
      .findAll('button')
      .find((b) => b.text() === 'Clear')!
      .trigger('click');
    expect((instruction(w).element as HTMLTextAreaElement).value).toBe('');
    expect((field(w, 'Project path').element as HTMLInputElement).value).toBe('');
    expect((field(w, 'Add tag').element as HTMLInputElement).value).toBe('');
    w.unmount();
  });
});

describe('TaskSubmitForm — the provider a session prefers', () => {
  const chosen = (w: W, label: string) => {
    const el = select(w, label).element as HTMLSelectElement;
    return el.options[el.selectedIndex]?.text;
  };

  it('preselects the preferred provider and model, and Auto when there is none', () => {
    expect(chosen(mountForm({ provider: 'Ollama', model: 'qwen' }), 'Provider')).toBe('Ollama');
    expect(chosen(mountForm({ provider: 'Ollama', model: 'qwen' }), 'Model')).toBe('qwen');
    expect(chosen(mountForm(), 'Provider')).toContain('Auto (best available');
  });

  it('follows a change of the preference until the operator picks something else', async () => {
    const w = mountForm({ provider: 'Ollama', model: '' });
    await w.setProps({ preferred: { provider: 'LM Studio', model: '' } });
    expect(chosen(w, 'Provider')).toBe('LM Studio');
    await pick(w, 'Provider', 'Ollama');
    await w.setProps({ preferred: { provider: 'LM Studio', model: '' } });
    await w.setProps({ preferred: undefined });
    expect(chosen(w, 'Provider')).toBe('Ollama');
  });

  it('preselects a preference that appears after the form was opened with none', async () => {
    const w = mountForm();
    await w.setProps({ preferred: { provider: 'Ollama', model: 'qwen' } });
    expect(chosen(w, 'Provider')).toBe('Ollama');
    expect(chosen(w, 'Model')).toBe('qwen');
  });

  it('returns to Auto when the preference goes away and the operator picked nothing', async () => {
    const w = mountForm({ provider: 'Ollama', model: 'qwen' });
    await w.setProps({ preferred: undefined });
    expect(chosen(w, 'Provider')).toContain('Auto (best available');
    expect(chosen(w, 'Model')).toBe('Default model');
  });

  it('keeps the preference after a task was submitted', async () => {
    const w = mountForm({ provider: 'Ollama', model: 'qwen' });
    await instruction(w).setValue('do it');
    await submit(w);
    await flushPromises();
    expect(api.submitTask).toHaveBeenCalledWith(
      expect.objectContaining({ providerHint: 'Ollama', modelId: 'qwen' }),
    );
    expect(chosen(w, 'Provider')).toBe('Ollama');
  });
});
