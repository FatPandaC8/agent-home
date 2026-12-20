# Threat model

This page maps cheats to mechanisms that catch them.

| Cheat | Control that catches it | Gap |
| --- | --- | --- |
| Edit `verify` | Protection hash check and full gate | A shell user can edit any local file |
| Edit a proof command | Contract hash recorded before work | Contract hash is outside agent context |
| Mark tasks done in YAML | `pok guard check`, knowledge evidence fields and `pok done` | A shell user can edit the check and tasks together |
| Delete the git hook | CI runs the full gate and task proofs | No local commit is stopped after deletion |
| Skip `./verify` | Git pre-commit and pre-push hooks run it | `--no-verify` bypasses a local hook |
| Rewrite evidence JSONL | Hash chain detects the changed or missing entry | The same local user can delete cache and hook |
| Commit failing change | Pre-commit runs the full gate; CI repeats it | A local bypass or deleted hook needs CI |
| Push protected changes | Pre-push runs the gate and CI repeats it | Branch protection must make CI required |
| Weak native hooks | Doctor labels native hooks advisory and guard backstops remain | Doctor cannot inspect another agent harness |

## Backstop

Git hooks are convenience checks. CI is the merge backstop. Branch protection must require the `verify`
check. An agent with the same shell account can modify local hooks and the cache. That actor is not
isolated by this design.

## Not caught

- A same-user actor that also changes CI configuration and protection baseline.
- A provider or model that produces the wrong result but passes a weak proof command.
- A commit that has no valid task but was never run through `pok check diff`.
