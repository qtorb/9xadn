Canonical: https://9xadn.com/en/observatory/
Updated: 2026-12-20

# Autonomous life observatory

What we know about digital entities that explore, remember and change on their own. Each piece of evidence has a date, a source, how solid it is and which 9xADN decision it changed.

12

pieces of evidence

14

decisions touched

4

from our own lab

Updated on 2026-12-20

Proposal, not yet reviewed

## Latest changes

- 2026-12-20 — The observatory opens with 12 cards: 8 outside studies and 4 from the lab, all still proposals.

- 2026-12-20 — Twin test: own experience narrowly passes in one world and fails in another. Questions CTO12.

- 2026-12-19 — World v4: the engine beats chance in 30 of 30 seeds with the criterion fixed in advance.

- 2026-12-19 — World v3: the engine doesn’t beat chance on variety. The criterion changes (CTO24) and a new world is generated (CTO25).

By open question

## Can life arise from a simple system?

Whether a few simple rules are enough for something that copies and changes itself to appear.

PreprintHow solid: Moderate

### Random programs end up copying themselves

Agüera y Arcas, Alakuijala, Evans, Laurie, Mordvintsev, Niklasson, Randazzo, Versari · 2024 · [arXiv 2406.19108](https://arxiv.org/abs/2406.19108)

What it saysIn a soup of random interacting programs, with no reward for copying, self-replicating programs appear on their own and take over.

How solid

Moderate.

They repeat it across several programming languages, but it is a preprint and it all happens inside a simulation.

What it touched at 9xADN

- OpensMARCA7“Synthetic life” and its proofs: DNA, autonomous, evolves, offspringIf offspring can arise on its own, a Xen’s offspring need not be fully designed by hand. — Read afterwards: the decision was already made.

Peer-reviewed studyHow solid: Solid

### Digital evolution builds complex functions step by step

Lenski, Ofria, Pennock, Adami · Nature 423 · 2003 · [doi:10.1038/nature01568](https://doi.org/10.1038/nature01568)

What it saysDigital organisms that mutate and compete for resources (Avida) reach a complex logic function by adding simpler ones, and some intermediate steps were harmful.

How solid

Solid.

Published in Nature, with many independent populations and repeated by other teams for twenty years.

What it touched at 9xADN

- QuestionsMARCA7“Synthetic life” and its proofs: DNA, autonomous, evolves, offspringHere evolving means mutation and selection across many. A single Xen does not evolve like that: it changes with what it lives. We should say it in those words. — Read afterwards: the decision was already made.

## Does exploring without a goal go further?

Whether looking for what is new, rather than a fixed result, finds things a goal would miss.

Peer-reviewed studyHow solid: Solid

### Searching for novelty beats searching for the goal

Lehman, Stanley · Evolutionary Computation 19(2) · 2011 · [doi:10.1162/EVCO_a_00025](https://doi.org/10.1162/EVCO_a_00025)

What it saysIn deceptive problems, like a maze with dead ends, rewarding only new behaviour reaches the solution more often than rewarding progress toward the goal.

How solid

Solid.

Peer reviewed and replicated many times. But “new” is measured in a space the authors choose, and that matters a lot.

What it touched at 9xADN

- SupportsD10Autonomous discovery and serendipity at the corePutting autonomous discovery and serendipity at the core has grounds, not just intuition. — Read afterwards: the decision was already made.

- SupportsCTO19Novelty is measured against what the Xen has already foundAs here, the Xen measures novelty against what it has already found, not everything it has seen. — Read afterwards: the decision was already made.

Position paperHow solid: Weak

### Something is open-ended if it stays new and you can learn from it

Hughes, Dennis, Parker-Holder, Behbahani, Mavalankar, Shi, Schaul, Rocktäschel · ICML · 2024 · [arXiv 2406.04268](https://arxiv.org/abs/2406.04268)

What it saysThey propose a definition: a system is open-ended if, to whoever watches it, it keeps producing things that are new and also learnable. No observer, no open-endedness.

How solid

Weak.

It is a position paper at a major conference: it argues, it doesn’t measure.

What it touched at 9xADN

- SupportsD06 v2A singular path as the reason to stayA path only counts if the person finds new things in it they understand. That is what “singular path” means. — Read afterwards: the decision was already made.

- SupportsMARCA9North metric: unprompted returns with a new questionCounting returns with a new question measures “new and learnable” from the observer’s side. — Read afterwards: the decision was already made.

PreprintHow solid: Moderate

### An image model can judge which artificial life is interesting

Kumar, Lu, Kirsch, Tang, Stanley, Isola, Ha · 2024 · [arXiv 2412.17799](https://arxiv.org/abs/2412.17799)

What it saysThey use a model that understands images and text to search millions of artificial life simulations for those that do what is asked, or never stop doing new things.

How solid

Moderate.

It works across several well-known simulators, but it is a preprint and “interesting” depends on the model’s taste.

What it touched at 9xADN

- OpensD11Deterministic core, no generative AIThe Xen’s core stays AI-free. But a model like this could act as a judge in the lab, outside the Xen. — Read afterwards: the decision was already made.

9xADN labHow solid: Moderate

### The Xen finds more than chance, but varies a little less

Xen Lab · synthetic world v3 · 30 seeds × 3 anchors × 7 cycles · 2026 · Review of PR 31 (Internal project document)

What it saysAgainst an explorer that picks at random, the engine wins on finds (29 of 30) and relatedness (30 of 30), but not on variety of paths (0 of 30: 6.83 vs 6.98 kinds).

How solid

Moderate.

A repeatable measurement, but in a computer-made world. And we changed the criterion after seeing the result: that is why it was rerun in a new world.

What it touched at 9xADN

- ChangedCTO24In the test, variety must be no worse than chanceAsking the Xen to vary more than chance is asking it to have no judgement. Now it only has to vary no less.

- ChangedCTO25A new validation world, generated before looking at itBecause the criterion changed, a test world nobody had seen was needed.

9xADN labHow solid: Moderate

### In a new world, the Xen wins in 30 of 30 seeds

Xen Lab · synthetic world v4 (seed 20261223) · 30 seeds · 2026 · Builder · brief 07 (Internal project document)

What it saysWith the new criterion fixed in advance, the engine beats chance in all 30 seeds. Two different DNAs take very different paths (they share only 16% of what they visit).

How solid

Moderate.

A repeatable measurement, with the world generated before looking at it. But it is still a synthetic world, not Wikidata.

What it touched at 9xADN

- SupportsMARCA3DNA is drawn at random and never chosenIf DNA changes the path this much, drawing it at random and not letting anyone pick it is what makes each Xen unique.

- SupportsCTO25A new validation world, generated before looking at itThe new world confirmed the result without touching the engine.

## Can an entity remember and change with what it lives through?

Whether its own memory and what happens to it make it different over time, not just longer.

Peer-reviewed studyHow solid: Moderate

### Without memory and reflection, agents stop seeming believable

Park, O’Brien, Cai, Morris, Liang, Bernstein · UIST · 2023 · [arXiv 2304.03442](https://arxiv.org/abs/2304.03442)

What it says25 agents in a virtual town keep everything they live in a log, reflect on it and plan. Remove any of these parts and people find them less believable.

How solid

Moderate.

Peer reviewed with human evaluation, but it lasts two game days and relies on a language model.

What it touched at 9xADN

- SupportsCTO13The Xen’s journal (Trajectory) is frozen before the first real dayKeeping the Xen’s whole journal, not just its final state, is the part that matters most here. — Read afterwards: the decision was already made.

PreprintHow solid: Moderate

### An agent that keeps what it learns as skills goes further

Wang, Xie, Jiang, Mandlekar, Xiao, Zhu, Fan, Anandkumar · 2023 · [arXiv 2305.16291](https://arxiv.org/abs/2305.16291)

What it saysIn Minecraft, an agent that stores each new skill in a library and reuses it discovers more items and gets further than agents without one.

How solid

Moderate.

A preprint, in a single game and with a language model behind it.

What it touched at 9xADN

- SupportsCTO14Superpowers as modules with a shared contractSuperpowers as modules plugged into the Xen are the same idea: grow by adding abilities, without rebuilding it. — Read afterwards: the decision was already made.

PreprintHow solid: Moderate

### Memory can live outside the model

Packer, Wooders, Lin, Fang, Patil, Stoica, Gonzalez · 2023 · [arXiv 2310.08560](https://arxiv.org/abs/2310.08560)

What it saysA language model that manages its memory in tiers, like an operating system, remembers conversations and documents far longer than fit at once.

How solid

Moderate.

A preprint with concrete tests, not replicated outside the team.

What it touched at 9xADN

- SupportsD04Portable identity, optional and replaceable AIIf memory belongs to the Xen, not the model, the AI can be swapped without losing who it is. — Read afterwards: the decision was already made.

9xADN labHow solid: Weak

### Own experience works, but it depends on the world

Xen Lab · twin test · worlds v4 and twins-v2 · 2026 · Builder · brief 08 (Internal project document)

What it saysTwo twin Xens that live different things end up exploring differently. But the return to balance passes narrowly (27 of 30, 25 needed) in one world and fails in another (12 of 30).

How solid

Weak.

A repeatable measurement, but with a thin margin and results that change by world.

What it touched at 9xADN

- QuestionsCTO12Own evolution: the Xen adjusts how it explores from what it livesOwn evolution stays, but it must hold on real data before we say the Xen “evolves”.

## Does it work outside the lab?

Whether what happens in test worlds holds with real data, every day.

9xADN labHow solid: Pending

### Seven real days with Wikidata

Albert’s Xen · EU server · Wikidata and Wikipedia · 2026 · CTO36 · 7 real days (Internal project document)

What it saysThe first Xen explores Wikidata once a day for seven days, with the rules locked. If it doesn’t beat chance in at least 3 of 5 starting points, it stops and Albert decides.

How solid

Pending.

No result yet. It will be published here whether it goes well or not.

What it touched at 9xADN

- TestsCTO36First test on real Wikidata data, uncalibratedThis is the test that says whether what we saw in synthetic worlds is worth anything.

## How the observatory works

- Sources — Journals and preprints on artificial life, multi-agent systems and AI (arXiv cs.MA, cs.AI, cs.NE), and our own lab: every Xen Lab test and every real day.

- Sift — Each week new work is read and only what answers one of the open questions gets through. A word match is not evidence.

- Card — What it says in two sentences, how solid it is and why. Preprints and essays are marked as such. A result that hurts us is published all the same.

- Decision — Albert approves each card and its link to a decision. If evidence changes a decision, the new decision carries its number and links back here.

### How we rate solidity

- Solid — Peer reviewed and replicated, or a measurement anyone can repeat.

- Moderate — A serious experiment, but not replicated or only in lab conditions.

- Weak — A sound argument or a result with a thin margin. It guides, it doesn’t prove.

- Pending — The test is running. The result will appear here, whatever it is.

### The rules

- Nobody pays to be here, or to stay out.

- No card is ever deleted. If it changes, the change stays in the log with its date.

- If a card is wrong, write to hola@9xadn.com with the source that corrects it. It is fixed the same day.

- The data is in JSON and you can reuse it under CC BY 4.0, crediting 9xADN.

[Download the data (JSON) ](https://9xadn.com/dades/observatori.json)

## What it isn’t

- It isn’t a blog or a news digest.

- It doesn’t claim a Xen is alive or conscious.

- It isn’t a systematic review of all research.

---
When can I bring a Xen to life? https://9xadn.com/en/observatory/#llista · hola@9xadn.com
