---
name: re-bugs
description: Recreate a bug in a safe, isolated copy of the real environment, prove exactly why it happens, then work out how to solve it. Use when invoked as /re-bugs, or when a bug's cause is unknown, it happens only in production, CI or on one machine, it comes and goes, or an earlier fix did not hold.
---

# Re-bugs

Reproduce first, explain second, solve last. A cause that you did not switch on and off is a
guess. This skill ends with a proven cause and a tested proposal. It does not change the project.

## When

Use it when nobody can yet say why the bug happens. Skip it when the error already names the
faulty line and one test shows it.

## Safety rules

These rules apply to every step:

- Work in a copy. Never reproduce in production, in shared staging or in the user's working tree.
- Use no real credentials, and never print a secret. Before you open a configuration file, list
  only its variable names, for example with `cut -d= -f1`. If you find a secret in the repository
  or print one by accident, do not use it, and say so in the report.
- Use synthetic or anonymised data with the same shape as the real data. Ask before you copy
  real user data.
- Replace each outside service with a local instance or a stub that records calls. This covers
  databases, queues, email, payments and third-party APIs.
- Only read from the real environment, and only where the user gave you access.
- Set limits on time, memory and disk before you run a crash, a leak or a load problem.

If the bug cannot be reproduced within these rules, stop. Tell the user which rule blocks it
and what you need.

## Steps

1. **Pin down the symptom.** Write what was expected, what happened, the exact error text, the
   trigger, when it started and how often it happens. Take the facts from logs, the issue and
   the code. Ask the user only for facts that you cannot find. If nobody can answer, record the
   question and your assumption, and continue.
2. **Record the real environment.** Fill this table with what the failing system runs, not with
   what the documents say. Write `unknown` when you cannot find a value.

   | Factor | Real | Copy | Same? |
   | --- | --- | --- | --- |
   | Code: commit, build flags | | | |
   | Runtime, OS and architecture | | | |
   | Dependencies, from the lockfile | | | |
   | Configuration, feature flags, variable names | | | |
   | Services and their versions | | | |
   | Data: size, shape, encoding, odd values | | | |
   | Time zone, locale, clock | | | |
   | Load, concurrency, resource limits | | | |

3. **Build the safe copy.** Clone the project into a temporary directory and check out the
   failing commit. If that commit is unknown, use the latest one and write `unknown` in the table.
   Use the lightest isolation that matches the factors that matter: a plain directory, or the
   project's own container or CI image. Fill in the `Copy` column.
   - Before you run anything, list every host, path and account that the copy can reach, and
     confirm that none is real.
   - Then run the project's tests unchanged, so that you know which ones already fail.
4. **Reproduce the bug.** Write one script that sets up the state, triggers the bug, and gives
   a different exit code for each result: 0 for no bug, 1 for the original symptom, 2 for a broken
   run or another error. A different error is a different bug.
   - When time matters, control the clock in the script. Do not wait for the right hour.
   - For a bug that comes and goes, run the script many times and record the rate, such as
     7 of 50.
   - If it does not appear, remove one difference from the table at a time, most likely first,
     and record each result.
   - If no difference is left to remove, report "not reproduced". List what you tried and the
     one log, value or dump that would settle it. Do not continue with a guess.
5. **Shrink it.** Remove data, configuration and code paths while the bug still appears. Stop
   when every part that remains is necessary. Keep the full, realistic case too: step 6 needs it.
6. **Prove the cause.** List the possible causes. For each one, write a prediction that would be
   false if the cause is wrong, then test it. Change one thing at a time. Use `git bisect` when an
   older version works. Follow the bad value back to the first place where the state is wrong.
   - Switch the suspected cause off: the bug must disappear. Switch it on again: the bug must
     return. For a bug that comes and goes, compare the rates over enough runs.
   - Go back to the full, realistic case. The cause must explain the whole symptom: its direction,
     size, frequency and start date. If it explains only a part, report "partly reproduced" and
     look for a second cause.
   - Separate three answers: the defect (what is wrong), the trigger (why it appears now or
     only there), and the gap (why no check caught it).
7. **Think about the solution.** Only now, compare two or three ways to solve it. Include one
   that makes the bad state impossible, not only handled.
   - For each way, write what it changes, what it can break and what it leaves unsolved.
   - Search the code for the same defect in other places.
   - Try the recommended way in the copy. The reproduction script must pass on the
     small case and the full case. The project's own tests must give no new failure.
8. **Report and clean up.** Give the user the report below. Keep the reproduction script and
   the copy that it needs, outside the project, because the script becomes the regression test.
   Remove the other containers and files that you made, and nothing else.
   Apply the solution only when the user asks, through the project's task workflow.

## Report

- **Result:** reproduced, partly reproduced or not reproduced.
- **Cause:** one sentence, then the defect, the trigger and the gap.
- **Proof:** the path of the script, the command that reproduces the bug, and the results with the
  cause on and off. Add the causes that you ruled out, with the evidence.
- **Copy and reality:** the filled table, and whether each remaining difference can change the
  conclusion.
- **Solution:** the recommended way, its risks, the other ways and why they lost, and the result
  of the trial in the copy.
- **Unknown:** what is still not proven, the questions nobody answered, and any exposed secret.

## Done when

- One command reproduces the original symptom in the copy, or the report says "partly
  reproduced" or "not reproduced" and names the missing evidence.
- The bug disappears when the cause is off and returns when it is on, and it explains the whole
  symptom or the report says which part it does not explain.
- If a cause is proven, the recommended solution passes the reproduction script in the copy and
  adds no test failure.
- The project's working tree and every real system are unchanged.
