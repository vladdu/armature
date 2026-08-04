# Triage labels

The skills speak in terms of five canonical triage roles. This file maps those
roles to the label strings that actually exist in this repo's issue tracker.

| Role in the skills | Label in this repo | Meaning                                 |
| ------------------ | ------------------ | --------------------------------------- |
| `needs-triage`     | `needs-triage`     | Maintainer needs to evaluate this issue |
| `needs-info`       | `needs-info`       | Waiting on the reporter for information |
| `ready-for-agent`  | `ready-for-agent`  | Fully specified, ready for an AFK agent |
| `ready-for-human`  | `ready-for-human`  | Requires human implementation           |
| `wontfix`          | `wontfix`          | Will not be actioned                    |

The names match, so no translation is needed. When a skill mentions a role, for
example "apply the AFK-ready triage label", use the string in the middle
column.

`wontfix` comes with a new GitHub repo, from the default label set. The other
four are created for these skills, which an app derived from this template has
to do once in its own repo:

```sh
gh label create needs-triage    --description "Maintainer needs to evaluate"
gh label create needs-info      --description "Waiting on the reporter"
gh label create ready-for-agent --description "Fully specified, AFK-ready"
gh label create ready-for-human --description "Needs human implementation"
```

If the vocabulary ever diverges, edit the middle column rather than teaching
each skill a different name.
