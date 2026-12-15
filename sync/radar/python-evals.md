# feature liveness as of 2026-12-14

- repo: `/tmp/pyhist` at `dc2ec5ef8`
- package `agentplatform/_genai, vertexai/_genai`: 297 focused commits in the last 12 months
- sweep = touches more than 20 files, or a chore/style/build/ci/docs/test commit

## batch_evaluate: **dormant**
- last focused commit: 2025-07-17 `a52198acf` feat: GenAI SDK client(evals) - Add async evaluate_instances method (17 months ago)
- focused commits in the last 12 months: 0
- touched since only by 4 sweep(s): 2026-05-13 feat: migrate Agent Engines, Evaluation, Prompt Management, ; 2025-08-27 chore: GenAI SDK client - remove remaining duplicate types a; 2025-08-22 chore: GenAI SDK client(evals) - Fix mypy errors for evals m

## evaluate_instances: **dormant**
- last focused commit: 2025-09-29 `bbbadbc8c` feat: GenAI Client(evals) - Add `get_evaluation_run` method to Vertex AI GenAI SDK evals (14 months ago)
- focused commits in the last 12 months: 0
- touched since only by 2 sweep(s): 2026-07-14 chore: GenAI Client(evals) - remove experimental (non-GA) wa; 2026-05-13 feat: migrate Agent Engines, Evaluation, Prompt Management, 

## get_evaluation_set: **dormant**
- last focused commit: 2025-10-06 `77578867f` feat: GenAI Client(evals) - Add `get_evaluation_set` and `get_evaluation_item` methods to Vertex AI GenAI SDK evals (14 months ago)
- focused commits in the last 12 months: 0
- touched since only by 2 sweep(s): 2026-07-14 chore: GenAI Client(evals) - remove experimental (non-GA) wa; 2026-05-13 feat: migrate Agent Engines, Evaluation, Prompt Management, 

## get_evaluation_item: **dormant**
- last focused commit: 2025-10-20 `83553a946` feat: GenAI Client(evals) - Add `create_evaluation_set` and `create_evaluation_item` methods to Vertex AI GenAI SDK evals (14 months ago)
- focused commits in the last 12 months: 0
- touched since only by 2 sweep(s): 2026-07-14 chore: GenAI Client(evals) - remove experimental (non-GA) wa; 2026-05-13 feat: migrate Agent Engines, Evaluation, Prompt Management, 

## get_evaluation_metric: **quiet**
- last focused commit: 2026-03-17 `f4b4244c9` feat: Add EvaluationMetric Create, Get and List methods to Vertex SDK GenAI evals (9 months ago)
- focused commits in the last 12 months: 1
- touched since only by 2 sweep(s): 2026-07-14 chore: GenAI Client(evals) - remove experimental (non-GA) wa; 2026-05-13 feat: migrate Agent Engines, Evaluation, Prompt Management, 

## generate_loss_clusters: **quiet**
- last focused commit: 2026-04-13 `9e7b2b92e` feat: GenAI Client(evals) - add rich HTML visualization for loss pattern analysis (8 months ago)
- focused commits in the last 12 months: 3
- touched since only by 2 sweep(s): 2026-07-14 chore: GenAI Client(evals) - remove experimental (non-GA) wa; 2026-05-13 feat: migrate Agent Engines, Evaluation, Prompt Management, 

## get_evaluation_run: **quiet**
- last focused commit: 2026-04-13 `eb1066bf4` feat: GenAI Client(evals) - support loss analysis in EvaluationRun SDK (8 months ago)
- focused commits in the last 12 months: 1
- touched since only by 2 sweep(s): 2026-07-14 chore: GenAI Client(evals) - remove experimental (non-GA) wa; 2026-05-13 feat: migrate Agent Engines, Evaluation, Prompt Management, 

## delete_evaluation_metric: **quiet**
- last focused commit: 2026-04-23 `6b63480d3` feat: Add delete_evaluation_metric to GenAI SDK (8 months ago)
- focused commits in the last 12 months: 1
- touched since only by 1 sweep(s): 2026-05-13 feat: migrate Agent Engines, Evaluation, Prompt Management, 

## list_evaluation_metrics: **quiet**
- last focused commit: 2026-04-23 `a7acc971c` feat: Add filter and order_by support to list_evaluation_metrics (8 months ago)
- focused commits in the last 12 months: 3
- touched since only by 2 sweep(s): 2026-07-14 chore: GenAI Client(evals) - remove experimental (non-GA) wa; 2026-05-13 feat: migrate Agent Engines, Evaluation, Prompt Management, 

## generate_rubrics: **quiet**
- last focused commit: 2026-05-01 `a1680d3a3` feat: GenAI Client(evals) - Support eval_cases with multi-turn agent_data in run_inference() (7 months ago)
- focused commits in the last 12 months: 3
- touched since only by 3 sweep(s): 2026-10-07 docs: update generated SDK docstring examples to use gemini-; 2026-07-14 chore: GenAI Client(evals) - remove experimental (non-GA) wa; 2026-05-13 feat: migrate Agent Engines, Evaluation, Prompt Management, 

## run_inference: **quiet**
- last focused commit: 2026-07-14 `852c546df` feat: GenAI Client(evals) - run_inference support for Gemini Agents API agents (5 months ago)
- focused commits in the last 12 months: 4
- touched since only by 2 sweep(s): 2026-10-07 docs: update generated SDK docstring examples to use gemini-; 2026-08-26 BREAKING_CHANGE(agentplatform): agent_engines module renamed

## generate_conversation_scenarios: **quiet**
- last focused commit: 2026-07-20 `ab757c7d8` feat: Delegate agent resolution to server via geminiAgentConfig (5 months ago)
- focused commits in the last 12 months: 4

## get_evaluation_experiment: **quiet**
- last focused commit: 2026-07-23 `52b1c24f5` feat: GenAI Client(evals) - add get/list EvaluationExperiment (5 months ago)
- focused commits in the last 12 months: 1

## list_evaluation_experiments: **quiet**
- last focused commit: 2026-07-23 `07ade2e23` feat: GenAI Client(evals) - add create EvaluationExperiment (5 months ago)
- focused commits in the last 12 months: 2

## create_evaluation_experiment: **quiet**
- last focused commit: 2026-07-27 `09e5a65c2` feat: GenAI Client(evals) - add delete/update EvaluationExperiment (5 months ago)
- focused commits in the last 12 months: 2

## delete_evaluation_experiment: **quiet**
- last focused commit: 2026-07-27 `09e5a65c2` feat: GenAI Client(evals) - add delete/update EvaluationExperiment (5 months ago)
- focused commits in the last 12 months: 1

## create_evaluation_item: **quiet**
- last focused commit: 2026-08-12 `c2244f9a9` feat: Add encryption_spec (CMEK) support to EvaluationSet resource (4 months ago)
- focused commits in the last 12 months: 1

## create_evaluation_metric: **quiet**
- last focused commit: 2026-08-12 `6dd3179fc` feat: Add encryption_spec (CMEK) support to EvaluationMetric SDK. (4 months ago)
- focused commits in the last 12 months: 3

## create_evaluation_set: **quiet**
- last focused commit: 2026-08-12 `c2244f9a9` feat: Add encryption_spec (CMEK) support to EvaluationSet resource (4 months ago)
- focused commits in the last 12 months: 2

## delete_evaluation_set: **quiet**
- last focused commit: 2026-08-13 `6ee088b4c` feat: GenAI Client(evals) - add list_evaluation_sets and delete_evaluation_set (4 months ago)
- focused commits in the last 12 months: 1

## list_evaluation_sets: **quiet**
- last focused commit: 2026-08-13 `6ee088b4c` feat: GenAI Client(evals) - add list_evaluation_sets and delete_evaluation_set (4 months ago)
- focused commits in the last 12 months: 1

## evaluate: **active**
- last focused commit: 2026-10-01 `5fa14552c` feat: Add per-step judges and cross-region routing to evals (2 months ago)
- focused commits in the last 12 months: 2

## get_import_evaluation_set_operation: **active**
- last focused commit: 2026-11-25 `5f33314b8` feat: GenAI Client(evals) - Add get_import_evaluation_set_operation to poll an evaluation set import (1 months ago)
- focused commits in the last 12 months: 1

## import_evaluation_set: **active**
- last focused commit: 2026-11-25 `bbeab40a5` feat: GenAI Client(evals) - Support Harbor datasets and import modes in import_evaluation_set (1 months ago)
- focused commits in the last 12 months: 2

## create_evaluation_run: **active**
- last focused commit: 2026-12-10 `39cecd9c2` feat: GenAI Client(evals) - Import a Harbor dataset in create_evaluation_run (0 months ago)
- focused commits in the last 12 months: 16

## update_evaluation_experiment: **active**
- last focused commit: 2026-12-10 `39cecd9c2` feat: GenAI Client(evals) - Import a Harbor dataset in create_evaluation_run (0 months ago)
- focused commits in the last 12 months: 2

