/** Project policy types, kept apart from domain.ts to keep both files small. */

/** A project's `.nexus/policy.json`: routing, token and rule settings (`GET/PUT /api/policy`). */
export interface ProjectPolicy {
  version?: number;
  verify?: string;
  maxFileLines?: number;
  testsFirst?: boolean;
  remember?: boolean;
  rules?: string[];
  /** Share (0 to 1) of a plan's allowance at which routing prefers the other providers. */
  quotaThreshold?: number;
  /** Models a role may use, cheapest first, as `provider/model` patterns. */
  ladder?: Record<string, string[]>;
  contextBudget?: number;
  historyBudget?: number;
  /** A task whose context files do not fit `contextBudget` fails instead of being trimmed. */
  contextStrict?: boolean;
  /** A task that names a provider runs only there and never falls back. */
  pinStrict?: boolean;
  /** Every task of the project runs on local providers only. */
  localOnly?: boolean;
  /** Daily token budget per provider name. */
  budgets?: Record<string, { dailyTokens: number }>;
  planFiles?: { plans?: string[]; tasks?: string[] };
}

/** The answer of `GET /api/policy`: the policy and whether the project has a policy file. */
export interface PolicyReply {
  found: boolean;
  policy: ProjectPolicy;
}
