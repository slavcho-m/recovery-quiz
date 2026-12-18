import type { components } from './schema';

// Friendly names over the generated schema, so callers never import schema.d.ts.
type S = components['schemas'];
export type State = S['State'];
export type Step = S['Step'];
export type Option = S['Option'];
export type Answer = S['Answer'];
export type Result = S['Result'];
export type Problem = S['Problem'];
