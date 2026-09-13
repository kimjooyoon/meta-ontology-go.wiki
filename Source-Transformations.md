# Source transformations: change structure without inventing permission

Gooo aims to connect declared intent, a semantic model, generated code, and evidence about what that code does. One practical consequence is that **a proposed source transformation must explain what it preserves, not merely produce shorter code**.

This page explains that boundary. It is not a claim that Gooo can safely refactor every Go program.

## Start with a small example

Suppose a function collects observations and then publishes them:

```go
values := map[string]any{
    "first": observe("first"),
    "second": observe("second"),
}
publish(values)
```

There are two different jobs here: obtaining the observations and assembling a map.

Moving the whole block into another function can change the caller seen by `observe`. Publishing may also perform output or other effects. A compiler must not assume these calls are pure just because extracting the block would make a size indicator pass.

A narrower candidate keeps those calls in the original function:

```go
values := collect(observe("first"), observe("second"))
publish(values)
```

The helper only constructs the data:

```go
func collect(first, second any) map[string]any {
    return map[string]any{
        "first": first,
        "second": second,
    }
}
```

These are illustrative Go projections, not new Gooo syntax or a public refactoring command. The argument expressions still execute in the original caller before the helper is entered. The helper does not obtain observations or publish anything.

## What makes this a Gooo operation?

The repository's `ExtractFunction` operation is bound to the embedded Gooo operation-input contract. Its implementation consumes the contract's source digest, semantic digest, input/output entities, and provenance relations.

The same six obligations accompany the transformation:

| Obligation | The question it answers |
| --- | --- |
| Return shape | Are the relevant result types and returns preserved? |
| Control flow | Did a return, branch, deferred action, or concurrent action move? |
| Free bindings | Does each value still refer to the correct variable in the correct scope? |
| Callee effects | Which calls move, and what justifies moving them? |
| Rendered capacity | Do the actual generated units fit the existing limit? |
| Projected conformance | Does the resulting package type-check against its dependencies? |

The implementation bridge is [operation-input contract evidence](https://github.com/kimjooyoon/meta-ontology-go/blob/dev/internal/meta/generation/operation_input_contract.go). A nonempty digest is an identity binding, not a signature or a proof that the transformation is useful.

For the narrow map candidate, the callee-effects argument is **no original call moves into the constructor**. It is not a whitelist that declares unknown functions safe.

## Why can an extraction stop?

Three situations deserve different explanations:

| Situation | What the user should learn |
| --- | --- |
| An eligible candidate has evidence | Which candidate was generated, which obligations were checked, and where to inspect its output |
| A candidate violates a known boundary | What concrete constraint it violates; this does not mean the original program is invalid |
| Evidence is missing | Where the proof stopped, what information is missing, and the next operation that could resolve it |

For example, `CALLEE_EFFECTS_UNPROVEN` means the extractor could not establish the effects of a call it proposed to move. It does not mean the call is malicious, incorrect, or necessarily impossible to extract.

An alternative strategy may avoid moving that call. If so, retain the first strategy's failure alongside the successful alternative. Do not rewrite the historical failure into a success.

## A failed strategy is not a failed program

A compiler diagnostic should tell you **what the compiler tried to do**. A restriction on one transformation is not automatically a restriction on the input language.

Consider this illustrative Go projection:

```go
command := factory()
value, err := command.Run(argument())
if err != nil {
    panic(err)
}
```

A strategy that moves execution into a helper may reject the panic because its control-flow proof does not cover that move. That is a valid rejection of that strategy. It does not establish that the original program is wrong.

A different, caller-local candidate might combine only the first two statements:

```go
value, err := factory().Run(argument())
if err != nil {
    panic(err)
}
```

The factory, argument evaluation, method invocation and panic still belong to the original function. This is not a general license to inline variables: the experimental rule requires an adjacent, single-use, type-bound pointer receiver and rejects intervening effects, overlapping comments and effectful assignment targets. Its original/generated runtime comparison must still run.

The important distinction is the **scope of the missing or negative evidence**:

| What stopped? | What may happen next? |
| --- | --- |
| A particular strategy cannot preserve its required control-flow boundary | Reject that strategy; a different candidate must satisfy its own obligations under the same goal |
| The operation contract or required type evidence is missing | Restore that evidence; changing strategies does not supply it |
| The reason is unknown or merely resembles a familiar error message | Keep it unresolved; do not infer permission from wording |
| The candidate violates a shared acceptance criterion | Reject the candidate; do not lower the criterion to make it pass |

These boundaries are being implemented in [PR #844](https://github.com/kimjooyoon/meta-ontology-go/pull/844); they are not an accepted-release claim. The motivating CI failure occurred before the runtime comparison, so the proposed six runtime scenarios must not be described as six observed successes.

## Keep the unsuccessful attempt in the explanation

The successful explanation, when one exists, must not erase the earlier attempt:

```text
same input + operation contract + acceptance criteria
    -> attempt A: execution relocation
       rejected at control-flow admission
    -> attempt B: caller-local preparation
       independently checked, accepted or rejected
    -> actual generated output and later consumer execution
```

If attempt A stopped at control-flow admission, its record must not claim that callee-effect analysis ran and failed. Keep the actual stage, obligation, reason and original diagnostic. Record attempt B separately. An alternative candidate does not turn attempt A's rejection into a pass.

This is why Gooo connects operations to provenance rather than treating the final generated text as the whole result. A reader needs to recover both the artifact and the reasoning boundary that selected it, without reconstructing that boundary from a conversation.

See [Frozen Goal Selection](Frozen-Goal-Selection) for keeping the objective fixed, and [Reading Syntax Failures](Reading-Syntax-Failures) for reading a source-bound counterexample.


## UNKNOWN should tell you where to resume

An unresolved result needs all six fields:

| Field | Meaning |
| --- | --- |
| `stage` | The broad phase that could not complete |
| `step` | The particular operation within that phase |
| `reason` | A stable, searchable explanation code |
| `unknown_class` | Whether evidence is missing, blocked, stale, ambiguous, or unbounded |
| `next_operation` | The explicit next action, not an inferred suggestion |
| `blocked_by` | The known dependency frontier; an empty array is meaningful |

Do not substitute a green process exit, a hash match, or a smaller line count for the missing semantic evidence.

## A size limit is not the purpose

A function's source body may fit while its standalone generated unit does not. Imports, documentation, and the rendered helper belong to the actual measurement.

The extractor measures the existing 75-line rendered limit. During preparation, total overage must strictly decrease. Final generated units must close the remaining overage. An intermediate decrease is not a completed transformation.

The useful outcome is an independently checkable generated program. The size observation helps select and bound a candidate; it is not a language-quality score.

## What must be compared at runtime?

Type checking alone does not prove runtime behavior. A bounded comparison can inspect exact observations such as:

- The order and number of value-producing calls.
- The caller identity observed by those calls.
- Whether output happens before or after those calls.
- Whether nil and typed nil remain distinguishable.
- Whether panic occurs at the same point and prevents later output.

Original and generated programs should be compared against an explicit expected result, not only against one another. Two equally wrong outputs are not an acceptance argument.

See [Testing and Reuse](Testing-and-Reuse) for the distinction between declared tests, actual executions, and reusable evidence.

## Current implementation boundary

**As of 2026-09-14, [PR #842](https://github.com/kimjooyoon/meta-ontology-go/pull/842) is accepted in `dev` at `c85b7fa5a0e8b4f30510369e6c89eff64cc05546`. This is development-branch integration, not a release or a claim that every motivating workload is solved.**

The accepted head passed all seven documented contexts and its source-bound CI proof was `PASS`, with `BOUND` provenance. The [native run](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/34782499568) and [proof artifact](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/34782499568/artifacts/10326059235) record that decision. The then-current repository projection used the new strategy on zero subjects; generated-fixture tests are not evidence that the original consumer has already adopted it successfully.

The implemented scope is deliberately narrow: direct short declarations of `map[string]any`, distinct literal string keys, and no overlapping comments or package-level shadowing of the emitted built-in type names. The candidate must still make measured capacity progress and pass projected conformance.

It does not promise arbitrary map extraction, a chosen order for otherwise unspecified operand reads, identical allocation timing, lower memory use, or lower runtime. Performance improvement remains unknown without a comparable before/after pair.

The motivating consumer is [PR #841](https://github.com/kimjooyoon/meta-ontology-go/pull/841). Its source-bound failure recorded a rendered unit of 84 lines against a limit of 75. Its admission path had separate native evidence; its extraction failure did not disappear because that other path passed.

The accepted compiler was then consumed by that unchanged workload at `5fc111601fc5e75d462f10c9860c85ef542afc9c`. The [native projection result](https://github.com/kimjooyoon/meta-ontology-go/actions/runs/34785950586/artifacts/10326906038) records an intermediate function of 63 lines and a rendered helper of 76 lines, still above the unchanged 75-line limit. One unhandled input remains, with `UNKNOWN / CALLEE_EFFECTS_UNPROVEN`. The final extraction was not applied. This is evidence of a remaining boundary after real consumption, not a completed adoption or a performance improvement.

## Development is provenance too

The development record should make this path inspectable:

```text
observed consumer failure
    -> bounded transformation candidate
    -> original/generated comparison in CI
    -> accept or reject under unchanged criteria
    -> accepted compiler consumed by the original workload
```

Candidate generation, CI acceptance, development-branch integration, release, and later use are distinct events. Each should keep its own source identity and outcome.

The loop is not closed merely because a new strategy has a name, a PR exists, or a report says that it is promising. The original workload must actually consume the accepted result on its next execution.
