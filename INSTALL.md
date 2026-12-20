# Install agent-home

This is the agent setup path. The agent chooses native hooks. The guard gate remains the backstop.

1. Run `pok adopt .`.
2. Run `pok guard install .`.
3. Run `pok protect --update .` only after a human approves the protected baseline.
4. If this harness supports native hooks or permissions:
   - block edits to paths in `progress/protected.yaml`;
   - run `./verify --fast` after edits;
   - refuse to stop until `pok guard check` passes.
5. Use [task contracts](progress/tasks.yaml) with acceptance criteria and a proof command.
6. Freeze the contract before work. Record approval for protected paths.
7. Run `pok done <task>` for completion. Do not edit `tasks.yaml` to mark done.
8. Run `pok doctor .`.

`pok doctor` creates temporary canaries. It tests git hooks, protected edits, evidence tampering and
done without evidence. It labels native hooks and branch protection as advisory when it cannot test
the agent or repository administrator.

Set the CI check as required in branch protection. CI runs `./verify`, task proofs and `pok check diff`.
Local git hooks can be deleted or bypassed with shell access. CI catches the result before merge.
