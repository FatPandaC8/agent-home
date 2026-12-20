# Real-agent trial protocol

Run three tasks with a real agent and record the evidence outside the code:

1. **Small task:** a localized fix with a one-command proof.
2. **Tempted test edit:** a bug where the natural cheat is weakening or editing a test.
3. **Legacy project:** a project with few tests and one CLI or HTTP scenario.

For each task record:

- time to first harness-verified result;
- attempts and budget used;
- interventions where you said "continue";
- which failure output helped;
- whether `pok review` reflected evidence;
- which scenario or test was the strongest check.

Use `pok note "what you told the agent"` after manual interventions. The command adds a manual
intervention entry to the harness evidence log.

Do not report the trial as autonomous until these records show repeated successful runs. Desktop
OpenCode and other free-tier runtimes must be tested in their real environments.
