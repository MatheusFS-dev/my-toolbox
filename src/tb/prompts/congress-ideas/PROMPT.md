---
title: Congress Paper Ideas
description: Turn local research projects into a ranked set of quick paper ideas for a target congress, with one Markdown file per idea.
---
Study a target congress, read my research projects, and propose papers that are quick to produce and likely to be accepted there.
 
- Target congress: [NAME, YEAR, URL]
- Projects folder: [PATH, default: current directory]
- Output folder: [PATH, default: `congress-ideas/<congress>/`]
 
Write the files in the language I use with you.
 
## Rules
 
- Do not modify the projects. Write only in the output folder. Do not run expensive experiments or draft the papers.
- Never invent results, citations, or congress facts. Give the file path or URL behind each important one, and say when something is unknown.
- Do not put unpublished results or text in web searches.
 
## 1. Planning gate
 
Do this before anything else. Check the hardware of this machine (CPU, GPU, memory, disk) and any other machine or lab equipment you already know I have. Take a quick look at the projects folder. Then ask me for whatever is missing and would change which ideas are good, such as the congress, other hardware or equipment, time available, unclear publication status, or projects to exclude.
 
Ask one question at a time, with options and your recommendation when possible. Do not ask what you can find yourself. Continue only when the answers are enough to choose well. If a later step reveals another gap that affects the choice, stop and ask again.
 
## 2. Study the congress
 
Read the official call for papers and author rules, including the policies on AI-generated text and prior publication. Then study 5 to 10 accepted papers from recent editions, close to my projects. Identify what was enough to be accepted: type of contribution, novelty, baselines, experiments, and depth. This is the acceptance pattern used to judge every idea.
 
## 3. Study the projects
 
For each research project, read the docs, manuscripts, results, and relevant code. Find its goal, method, main results, publication status, and what was left unused: extra results, ablations, limitations, and future work.
 
## 4. Generate ideas
 
Propose as many good ideas as the projects support, with no fixed limit. One project can produce several. Ideas can be theoretical, simulated, or practical, such as a prototype, a measurement, or a small deployment, as long as the setup is simple and fits the hardware and equipment found in the planning gate.
 
Keep an idea only if it:
 
- fits a topic of the congress and can match its acceptance pattern before the deadline,
- has one clear contribution that differs from the parent project's publications and from the recent papers you find,
- needs little new work, most of which an AI agent can do, including writing the paper. State any manual step.
 
## 5. Test each idea with the scribe skill
 
Make a short plan for each idea yourself. Then use the `scribe` skill as a reviewer: use its section guidance to architect the paper from that plan, and judge whether the result would be a good paper. Check that the story holds from introduction to conclusion, that each claim has evidence or a feasible experiment, and that the contribution fills the paper without padding. Fix weak plans and drop those that still fail. This is an evaluation, so do not draft text or stop for design approval.
 
## 6. Look for rejection reasons with the paper-reviewer skill
 
When the ideas are ready, use the `paper-reviewer` skill on each planned paper to find what a congress reviewer could use to reject it. Use only one of its congress profiles for all ideas: Easier Congress or Hard Congress, whichever matches the acceptance pattern. Judge the plan as if its experiments were done as described, and do not criticize it for being unwritten. Use only the skill's review criteria. Do not produce its PDFs or editor note.
 
For each rejection reason, state how serious it is and how the plan can prevent it. Update the plan when the fix is cheap. Drop the idea if a fatal reason has no cheap fix.
 
## 7. Write the files
 
`00_overview.md`:
 
- Congress: a few short lines with deadlines, location, cost, review type, page limit, and AI policy.
- Acceptance pattern: one more detailed paragraph on what accepted papers have in common, with the papers used.
- Ranking: a table of all ideas ordered by the trade-off between probability of acceptance and ease of implementing and writing the paper. Rate both as high, medium, or low, with a short reason. Use no other criterion. When two ideas tie, the one more likely to be accepted comes first. These are estimates, not guarantees.
 
One file per idea, `<rank>_<idea>.md`, starting at `01`:
 
1. Parent project: a short reminder of what it is and how it works.
2. Publication: the status, main results, and conclusions of any published or ongoing paper. Omit this section if there is none.
3. Idea: what the paper proposes, explained simply, and how it differs from the parent project.
4. Why it can be accepted: how it matches the acceptance pattern.
5. Plan: what already exists, what must be done, who does it (AI or me), and the estimated time.
6. Paper structure: the sections, with the main point and evidence of each, and the planned figures and tables.
7. Scribe verdict: strengths and weaknesses of the planned paper.
8. Possible rejection reasons: what a congress reviewer could object to, how serious it is, and how to prevent it.