# Contributing to hcl

Thanks for helping! hcl is BinX's package for HCL, the language of Terraform, Packer and Nomad files.

## Reporting a problem or an idea

Questions and open-ended ideas go to the [discussions board](https://github.com/orgs/binx-lang/discussions), shared by every BinX repository. For a bug or a concrete change, use the issue forms: they ask for what's needed to act on it (the file, what you expected, `binx --version`). Search the issues first; it may already be there. A security problem (a file that takes endless time or memory, a crash, a sensitive value in a message) goes to GitHub's private [Report a vulnerability](https://github.com/binx-packages/hcl/security/advisories/new) form, never a public issue.

## Pull requests

Every change comes with a test, and `./test.sh` passes: it runs the tests and requires every line of the package to run. Format with `binx fmt`, and say what changed in the README.

- **HashiCorp's library decides** what a file means. `interop/run.sh` asks it the same questions as `tests/data`. Where we differ on purpose, the README says so.
- **Never copy code or test files** from HashiCorp's library or from OpenTofu: their licence is MPL-2.0. Write a case of your own.
- A new case is one line in `tests/data`. `binx run tools/answers.bx` writes the answers, and you read them in the diff.
- **A new function** is a case in `functions/builtin.bx`, its line in `signature`, its line in `functions/calling.bx`, and cases in `tests/data/functions.txt`. It needs nothing but its arguments: no files, no clock, no chance.
- What a function makes counts as work *before* it's made (`Asked.room`). `tests/strangers_test.bx` gives every function values that go wrong.
- A message says the place, what is wrong and what to do.
- A change that touches speed comes with the numbers of `bench/run.sh` before and after.

For anything bigger than a fix, open an issue first. One pull request per change.

Everything else (how to behave, what makes a good change) is in the [BinX contributing guide](https://github.com/binx-lang/compiler/blob/main/CONTRIBUTING.md).

## License of contributions

This repository is licensed under the [Apache License, Version 2.0](LICENSE). By sending a pull request, you agree that your contribution is licensed the same way (section 5 of the license), including its patent grant. Only send code you wrote yourself, or code whose license allows it.
