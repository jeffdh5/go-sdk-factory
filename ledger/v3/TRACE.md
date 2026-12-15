# Trace notes (evalsgo, v3 re-classification)

D1: package path `evalsgo`, documented EXPERIMENTAL — forced by task + R16
D6: Metrics.Create returns *EvaluationMetric — forced by R14 (every response keeps .Raw()) + R2
D7: every Delete returns *Operation — forced by R20 (server returns an LRO in all three cases)
D8: import returns *Operation with Poll/Wait, untyped Response — forced by R20 + reference (no response type at 10e9927); typed result moved to D62
D9: List returns one Page[T] with Next/All — forced by R2 + reference (single page)
D10: hand-built query string in reference order — no user impact (wire parity)
D11: full names reduced to ID in client project/location — forced by reference (S9 quirk)
D14: `:evaluateInstances` sent relative — forced by reference wire format; no user impact
D15: key casing mirrors reference converters — forced by reference
D16: skip pandas inputs/results, show(), AsyncEvals, LLMMetric.load/to_yaml_file — forced by R25 (load/to_yaml_file are really a scope skip, see D22)
D17: out-of-slice ops not ported — forced by task scope
D18: `name` param of create_evaluation_run dropped — forced by reference comment + R22
D19: DataSource constructors + (v, ok) accessors — forced by R4/R12
D20: InlineTemplate / TemplateFromGCS — forced by R4/R6 + doc 'only one of'
D23: metric validators mirror pydantic (incl. `def evaluate`) — forced by R7/R19 + reference class
D24: only LLM/CodeExecution registrable, pre-send error — forced by reference
D25: Metrics.Create display name defaults to metric name — forced by reference
D26: run metric payloads mirror t_metrics/UnifiedMetric (S13 quirk) — forced by reference
D27: keep `metric_spec_parameters: null` — forced by reference; no user impact
D29: loss configs: metric required, candidate optional — forced by reference oracle test
D30: auto inference config from WithAgent/WithAgentInfo — forced by reference
D31: model name expansion — forced by reference
D32: default prompt-template lookup, errors ignored — forced by reference
D33: experiment auto-creation in Runs.Create — forced by reference
D34: Agent Engine label — forced by reference
D37: evaluate_instances input constructors, json_instance verbatim — forced by R4 + reference
D38: Registered → metricSources, others → metrics — forced by reference handlers
D40: Score()/Scores()/Explanation()/PairwiseChoice() (v, ok) — forced by R11/R12
D42: standard base64 for inline bytes — no user impact
D43: item type on create limited to REQUEST/RESULT — forced by doc (R19)
D45: single *Error wrapping genai.APIError — forced by R23
D46: WithRaw on every call + Raw() on every response — forced by R14
D47: decode camelCase directly, per-level dual-case — no user impact (internal)
D48: genai-typed inputs taken as map[string]any — forced by R24 (own typed mirrors not considered)
D50: Example per exported identifier — forced by R18; internal
D51: ledger named DECISIONS.md — internal
D52: only 'at least one instance' checked — forced by reference (Optional[str]) + Go zero values
D53: Experiments.Update sends only WithUpdateMask — forced by reference
D54: Poll (done, err) / Wait every 5 s — forced by R20 + reference _poll_operation
D55: empty WithRedTeaming still sends a config — forced by reference
D56: exclusive pairs error before sending — forced by reference + R6
D59: overwrite target name sent as given — forced by reference
D61: Sets.GetImportOperation returns *Operation — forced by reference method + R20 (named after it)
D63: operation name sent as given — forced by reference
D65: SessionInput.app_name not exposed — forced by reference + R22
D66: FinalResponseQuality defaults to v2 — forced by reference
D67: 529 retries left to core — forced by R15 + reference
D69: WithServiceAccount + Harbor service-account pre-send check — forced by reference + R1/R19
D71: Harbor defaults filled on a copy — forced by reference + oracle test
D72: keep Harbor service-account pre-send check — forced by R19
D73: FromHarborDataset as DataSource variant, import+wait hidden — forced by R4 + reference
D75: 30-min import wait cap under caller ctx — forced by reference
D77: WithRaw hooks never reach the import request — forced by reference oracle test
D79: Error *Status on CandidateResult/Response — forced by R12 + existing type
D81: all catalog metrics default to latest — forced by reference
