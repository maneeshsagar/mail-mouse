# Copy-ready Codex prompts
## First session
Read AGENTS.md, README.md and all required context documents. Orient yourself in the extracted repository. Inspect existing files and git status; identify unknown prerequisites. Prepare a read-only plan for docs/tasks/day-01-project-setup.md including expected files, tests and learning questions. Wait for my approval. Do not deploy, install tools, spend money, or send email.

## Each new day
Read AGENTS.md and the required documents. Find the first incomplete task in docs/PROGRESS.md and open its task file. Summarize previous evidence, explain the topic from first principles and ask me the learning question. Propose a bounded implementation plan and tests. Wait for my approval.

## Execute approved task
Implement only the plan I approved. Add tests and explain protocol decisions. Run relevant local checks and update PROGRESS, LEARNING, EXPERIMENTS and DECISIONS as appropriate. Show exact verification results and unresolved risks. Stop before the next task.

## Coach instead of coding
Use today's task and prior decisions. Teach the concept using a concrete protocol transcript and a failure example. Give me a bounded exercise and hints but no solution until requested. Review my code and tests after I attempt it.

## Review or debug
Read the current task, diff and test evidence. Diagnose the smallest reproducible failure; do not make changes yet. Identify protocol, security and durability issues in priority order. Propose tests and a minimal fix for approval.

## Public experiment preparation (read-only)
Read SECURITY and DEPLOYMENT. Check the current task and existing local test evidence. List every missing gate, proposed public action, exact destination and expected result. Wait for separate approval for every live operation. Never send unsolicited mail or bypass controls.

## Resume in a new chat
Read AGENTS.md, PROGRESS.md, DECISIONS.md and the latest EXPERIMENTS.md entries. Summarize verified state vs assumptions, outstanding blockers and next task. Do not start implementing until I approve.
