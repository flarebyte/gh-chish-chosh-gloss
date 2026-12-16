export type AdviceResult = {
  preferred: string;
  alternatives: string[];
  notes: string[];
};

// gh gloss advise "fetch user" --context ts --surface function --json
export const fetchUserAdvice: AdviceResult = {
  preferred: "fetchUser",
  alternatives: ["getUser"],
  notes: [
    "'fetch' is preferred when retrieval may trigger IO or remote access.",
    "'get' is reserved for local or already-available data.",
  ],
};

// gh gloss advise "get current user" --context ts --surface function --json
export const currentUserAdvice: AdviceResult = {
  preferred: "getCurrentUser",
  alternatives: [],
  notes: ["Use get for an already-available user."],
};

export type BatchAdviceInput = string[];
export type BatchAdviceResult = AdviceResult[];

// gh gloss advise-batch --context ts --surface function --json
export const batchInput: BatchAdviceInput = ["get user", "fetch user", "user name"];
export const batchAdvice: BatchAdviceResult = [
  { preferred: "getUser", alternatives: [], notes: [] },
  fetchUserAdvice,
  { preferred: "userName", alternatives: [], notes: [] },
];

export const emptyBatchInput: BatchAdviceInput = [];
export const emptyBatchResult: BatchAdviceResult = [];

// Proposed follow-up: gh gloss search "receive current user" --semantic --json
export type SemanticSearchSketch = {
  input: string;
  matches: { expression_id: string; similarity: number }[];
};

export const semanticSearch: SemanticSearchSketch = {
  input: "receive current user",
  matches: [
    { expression_id: "get_current_user", similarity: 0.92 },
    { expression_id: "fetch_current_user", similarity: 0.81 },
  ],
};

// Glossary maintenance payloads. Kind and ID are positional arguments.
type EntryMetadata = { meaning: string; deprecated?: boolean };

// Runtime validation also requires project IDs to be unique and nonblank.
type EntryScope = (
  | { global: true; projects?: never }
  | { global?: never; projects?: [string, ...string[]] }
) & { topics?: string[] };

export type GlossaryEntriesByKind = {
  atom: EntryMetadata & EntryScope & {
    kind: "verb" | "noun" | "adjective" | "qualifier";
  };
  compound: EntryMetadata & { parts: string[] };
  expression: EntryMetadata & {
    parts: string[];
    pattern: string[];
    allowed_surfaces: ("ts:function" | "api:route" | "sql:column")[];
  };
  concept: EntryMetadata & EntryScope & {
    aliases?: string[];
    preferred_expressions?: string[];
  };
};

export type GlossaryEntryPayload<K extends keyof GlossaryEntriesByKind> =
  GlossaryEntriesByKind[K];
export type GlossaryListResult = string[];

// gh gloss glossary update --input-format json atom user
export const updateUserAtom: GlossaryEntryPayload<"atom"> = {
  kind: "noun",
  meaning: "Person with access to the product.",
};

// gh gloss glossary get --json atom user (before the update)
export const readUserAtom: GlossaryEntryPayload<"atom"> = {
  kind: "noun",
  meaning: "Person using the product.",
};

// gh gloss glossary list --json atom
export const listUserAtoms: GlossaryListResult = ["user"];
export const emptyAtomList: GlossaryListResult = [];
