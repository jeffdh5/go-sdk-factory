# feature liveness as of 2026-11-30

- repo: `/tmp/gk` at `4e3b9fc00`
- package `js/ai/src`: 38 focused commits in the last 12 months
- sweep = touches more than 20 files, or a chore/style/build/ci/docs/test commit

## extract: **dormant**
- last focused commit: 2024-10-28 `3b4cbd4e3` [JS] Adds base format implementations. #708 (part 1) (#1125) (25 months ago)
- focused commits in the last 12 months: 0
- touched since only by 2 sweep(s): 2025-05-30 fix(js): linter errors about typed imports in the editor (#2; 2024-12-17 docs: jsdocs and typedoc cleanup (#1526)
- sample/test-app commits touching its usage in the last 12 months: 0

## reranker: **dormant**
- last focused commit: 2025-03-27 `b7cf08046` fix: make customOptions consistent in action metadata (#2465) (20 months ago)
- focused commits in the last 12 months: 0
- touched since only by 4 sweep(s): 2026-05-19 docs(js): add JSDoc comments to exported types/schemas and p; 2025-11-25 refactor(js): moved parts into a separate file to share betw; 2025-08-15 refactor(js): refactored dynamic action variants of models, 
- sample/test-app commits touching its usage in the last 12 months: 0

## message: **dormant**
- last focused commit: 2025-05-21 `469707b9a` feat(js): added reasoning part type and implemented for googleai and vertexai (#2945) (18 months ago)
- focused commits in the last 12 months: 0
- touched since only by 2 sweep(s): 2026-05-25 fix(js): rewrite all relative .js imports to .mjs in ESM bui; 2025-05-30 fix(js): linter errors about typed imports in the editor (#2
- sample/test-app commits touching its usage in the last 12 months: 0

## retriever: **dormant**
- last focused commit: 2025-08-24 `2b9652c9d` fix(js/ai): fixed action type typo in defineIndexer (#3472) (15 months ago)
- focused commits in the last 12 months: 0
- touched since only by 2 sweep(s): 2026-05-19 docs(js): add JSDoc comments to exported types/schemas and p; 2025-11-25 refactor(js): moved parts into a separate file to share betw
- sample/test-app commits touching its usage in the last 12 months: 0

## resource: **dormant**
- last focused commit: 2025-12-02 `5533de4f2` fix(js/ai): fixed dynamic tools/resources becoming non-dynamic once registered (#3828) (12 months ago)
- focused commits in the last 12 months: 1
- touched since only by 1 sweep(s): 2026-11-18 build(deps-dev): bump prettier to ^3.9.10 and format (#7259)
- sample/test-app commits touching its usage in the last 12 months: 0
- 2 deprecation mention(s) on sub-items (fields/options), not the feature itself

## evaluator: **quiet**
- last focused commit: 2026-03-06 `86af831e4` fix(evals): Use cast instead of parse, fix batch spans (#4890) (9 months ago)
- focused commits in the last 12 months: 1
- touched since only by 4 sweep(s): 2026-11-18 build(deps-dev): bump prettier to ^3.9.10 and format (#7259); 2026-11-11 feat(js): enable noImplicitAny in root tsconfig (#7113); 2026-10-08 refactor(js): introduce pluggable instrumentation provider s
- sample/test-app commits touching its usage in the last 12 months: 0

## document: **quiet**
- last focused commit: 2026-03-13 `f84d2191d` feat(js/plugins/google-genai): Support for googleai multimodal embedder (#4905) (9 months ago)
- focused commits in the last 12 months: 1
- touched since only by 1 sweep(s): 2026-05-19 docs(js): add JSDoc comments to exported types/schemas and p
- sample/test-app commits touching its usage in the last 12 months: 4

## tool: **quiet**
- last focused commit: 2026-06-09 `ab61ee78e` feat(js): mark interrupt tools as non-restartable and preserve tool metadata (#5414) (6 months ago)
- focused commits in the last 12 months: 7
- sample/test-app commits touching its usage in the last 12 months: 13
- 2 deprecation mention(s) on sub-items (fields/options), not the feature itself

## embedder: **stable**
- last focused commit: 2025-08-22 `83a945544` fix(plugins/compat-oai): correctly set the namespace on modelRef (#3468) (15 months ago)
- focused commits in the last 12 months: 0
- touched since only by 1 sweep(s): 2026-05-19 docs(js): add JSDoc comments to exported types/schemas and p
- sample/test-app commits touching its usage in the last 12 months: 4

## operation: **new**
- last focused commit: never
- focused commits in the last 12 months: 0
- touched since only by 1 sweep(s): 2026-08-10 fix(js/plugins/google-genai): Do not persist clientOptions i
- sample/test-app commits touching its usage in the last 12 months: 7

## model: **active**
- last focused commit: 2026-08-07 `9b9784e3c` feat(js): Allow options for checkOperation and cancelOperation (#5972) (4 months ago)
- focused commits in the last 12 months: 3
- touched since only by 2 sweep(s): 2026-11-18 build(deps-dev): bump prettier to ^3.9.10 and format (#7259); 2026-11-11 feat(js): enable noImplicitAny in root tsconfig (#7113)
- sample/test-app commits touching its usage in the last 12 months: 0
- 4 deprecation mention(s) on sub-items (fields/options), not the feature itself

## prompt: **active**
- last focused commit: 2026-10-12 `7d8575b06` fix(go/ai,js/ai,py): name nested dotprompt files by their subdirectory (#5410) (2 months ago)
- focused commits in the last 12 months: 4
- touched since only by 1 sweep(s): 2026-11-11 feat(js): enable noImplicitAny in root tsconfig (#7113)
- sample/test-app commits touching its usage in the last 12 months: 2

## session: **active**
- last focused commit: 2026-10-20 `90540b388` feat(js/plugins/middleware): add `continue_task` and `metadataOnly` snapshot reads (#6693) (1 months ago)
- focused commits in the last 12 months: 2
- sample/test-app commits touching its usage in the last 12 months: 7

## agent: **active**
- last focused commit: 2026-10-20 `90540b388` feat(js/plugins/middleware): add `continue_task` and `metadataOnly` snapshot reads (#6693) (1 months ago)
- focused commits in the last 12 months: 9
- touched since only by 1 sweep(s): 2026-11-18 build(deps-dev): bump prettier to ^3.9.10 and format (#7259)
- sample/test-app commits touching its usage in the last 12 months: 5

## generate: **active**
- last focused commit: 2026-10-20 `54b579795` feat(js/ai): add `throwOnError` to generate and hand back partial responses (#6359) (1 months ago)
- focused commits in the last 12 months: 7
- touched since only by 1 sweep(s): 2026-11-18 build(deps-dev): bump prettier to ^3.9.10 and format (#7259)
- sample/test-app commits touching its usage in the last 12 months: 62
- 1 deprecation mention(s) on sub-items (fields/options), not the feature itself

