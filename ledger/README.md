# decision ledger

the agent logs every judgment call. the human reads only this, not the 7.7K lines of code.

## v1 → v3
- **v1** (`v1-82/DECISIONS.md`): 82 entries + 23 surprises across the slice 1 port and 12 syncs. too many to review, and most weren't real choices
- **new definition** (now in `skill/SKILL.md`): a decision needs BOTH
  - 2+ options that are each consistent with the reference SDK and the taste rules
  - the choice changes the public API or behavior a user can observe
  - everything else is a **trace note** (`v3/TRACE.md`)
- **v3**: 27 decisions + 55 trace notes. 21 marked needs-human (`v3/CLASSIFY.md` has the per-entry reasoning)

## what review caught that the agent didn't
- **D5 option typing:** agent picked one shared `Option` type, so passing an option to the wrong call is only caught at runtime (pre-send). review pushback: that's a compile error you gave away to save ~8 exported types
- **D48 `map[string]any` for generated core types:** the agent followed rule 24 ("no generated types in public signatures") so literally it fell back to untyped maps. the rule was too strict → it needs loosening, not the code
- **D82 region limits:** the latest judge metrics only work in some regions. the agent documented it; review says pre-check the region and fail before sending
- **missing `Runs.Wait`:** no lifecycle helper for long-running runs, so the quickstart has a hand-rolled poll loop. same miss as A6 (no lifecycle types) in the gx pilot

## still broken
- **confidence calibration:** 20 of the 21 needs-human flags come from the agent rating itself below "high", not from the breaking-change clause. it's under-confident, so the review list is longer than it should be
