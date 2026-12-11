/** One stage of the model ladder a project can assign a provider to. */
export interface TierDef {
  id: 'planner' | 'scout' | 'builder' | 'advisor';
  label: string;
  badge: string;
  desc: string;
  primaryRole: string;
  roles: string[];
}

/** The four tiers, each owning the roles it assigns. */
export const tiers: TierDef[] = [
  {
    id: 'planner',
    label: 'Planner',
    badge: 'architect',
    desc: 'Locks plan & task DAG',
    primaryRole: 'architect',
    roles: ['architect'],
  },
  {
    id: 'scout',
    label: 'Scout & Auditor',
    badge: 'scout/auditor',
    desc: 'Repo map, grep & diff audit',
    primaryRole: 'scout',
    roles: ['scout', 'auditor'],
  },
  {
    id: 'builder',
    label: 'Builder',
    badge: 'coder',
    desc: 'Writes code, tests & fixes',
    primaryRole: 'coder',
    roles: ['coder'],
  },
  {
    id: 'advisor',
    label: 'Advisor & Review',
    badge: 'advisor/review',
    desc: 'Error ×2 & final sign-off',
    primaryRole: 'advisor',
    roles: ['advisor', 'reviewer'],
  },
];

/** The stages of an Auto-Mode run, in order. */
export const pipelineSteps = [
  { id: 'syncing', label: '1. Brain Sync' },
  { id: 'planning', label: '2. Plan' },
  { id: 'executing', label: '3. Scout & Build' },
  { id: 'verifying', label: '4. Verify' },
  { id: 'repairing', label: '5. Repair' },
  { id: 'reviewing', label: '6. Audit & Sign-Off' },
  { id: 'learning', label: '7. Learn' },
];

/** Where the panel links to for the selected project. */
export const quickLinks = [
  { id: 'plans', label: 'Plans', to: '/projects/plans' },
  { id: 'backlog', label: 'Backlog', to: '/projects/backlog' },
  { id: 'brain', label: 'Brain', to: '/projects/brain' },
  { id: 'history', label: 'History', to: '/projects/history' },
];
