# agents/

One folder per agent. Each has:

| File | What |
|---|---|
| ROLE.md | Job, inputs, outputs, what it must never do |
| TASKS.md | Task list with status |
| VERIFICATION.md | How its work is verified |
| tests/ | Test specs, written before implementation |

The [supervisor](supervisor-agent/ROLE.md) checks every task against scope and the definition of done.
