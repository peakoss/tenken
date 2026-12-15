# Test Data

Four applications, each a module of its own that runs Tenken in `tests/arch`.

| Application                      | What It Is                                                                 |
| -------------------------------- | -------------------------------------------------------------------------- |
| [default](default)               | A blog, written as the Laravel Go docs write it. It follows `Strict`       |
| [action-pattern](action-pattern) | The same blog with the action pattern. It follows every rule               |
| [broken](broken)                 | The blog with mistakes, so that every rule reports at least once           |
| [skipped](skipped)               | An application with little in it, so that most rules have nothing to check |

Compare `handlers/posts/posts.go` of `default` with the one of `action-pattern` to see what the action pattern changes.

```console
mise run apps
mise run app broken
mise run app broken -v -run TestArch/handlers
```

[golden](golden) holds what the rules report. After a change to a rule or an application, run `mise run test:update` and review the diff of the golden files.
