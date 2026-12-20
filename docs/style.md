# Documentation style

This project uses short, direct rules for technical writing.
The rules are an independent project glossary and checker.
They do not copy or reproduce the ASD-STE100 specification or dictionary.

ASD owns the copyright and trademark for ASD-STE100.
This copyright covers the issue 9 specification.
We use the public name and general controlled-language ideas only.
Do not copy specification text or official dictionary entries into this repository.

## Config

[style/ste.yaml](../style/ste.yaml) holds the project rules.
It sets sentence and paragraph limits, banned words, replacements, allowed terms and passive-voice limits.
It also maps document types and lists rules that can fail the gate.

New rules start at `WARN`.
Add a rule name to `fail_rules` to promote it to `FAIL`.
Run `pok protect --update --reason "<reason>" .` to approve a new baseline.
An agent cannot update the baseline.

## Exemptions

Use `<!-- ste:exempt -->` before text that the style checker must skip.
Use `<!-- ste:end -->` after the exempt text.
Use `<!-- ste:doc-type:procedure -->` or `<!-- ste:doc-type:description -->` to set the document type.
Code fences, inline code and block quotes are also skipped.

## Checker limits

The checker proves that visible prose stays within configured sentence and paragraph lengths.
It proves that banned words do not appear outside the allowed technical glossary.
It proves that passive-voice text stays within the configured limit.
It proves that procedure sentences follow the one-instruction rule.

The checker does not prove correct word meaning.
It does not prove true clarity.
It does not replace review of facts, tone or reader needs.
