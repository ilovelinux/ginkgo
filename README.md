# Repro: `AfterAll` fires early and repeatedly when the last `It` uses `MustPassRepeatedly`

Minimal reproduction for the issue: in an `Ordered` container, if the **last**
`It` carries a `MustPassRepeatedly` decorator, `AfterAll` runs **after every
repetition** instead of once at the end.

## Bug

- `AfterAll` should run **once**, **after all** specs.
- Instead it runs after **each** repetition of the final spec — effectively
  becoming an `AfterEach` for that spec.

Real-world impact: a stability spec opens a client in `BeforeAll` and closes it
in `AfterAll`. When that spec is last and `MustPassRepeatedly`, the client is
closed after the first repetition, breaking the remaining ones.

## Layout

Two identical `Ordered` suites (`BeforeAll` + `AfterAll` + three `It`s). The
only difference is the position of the `MustPassRepeatedly(10)` spec:

| Suite         | Repeated spec | `AfterAll` fires |
|---------------|---------------|------------------|
| `ordered/`    | **last** It   | **10x** (bug)    |
| `reordered/`  | first It      | 1x (expected)    |

Each node prints a globally-numbered `[step NN]` line via `GinkgoWriter`, using
an atomic counter incremented at call time — so the numbers show the true
execution order.

## Reproduce

```bash
go test -v ./ordered/   --ginkgo.v   # bug: AfterAll interleaved with repetitions
go test -v ./reordered/ --ginkgo.v   # control: AfterAll once, at the end
```

> Use `-v` **and** `--ginkgo.v`: `GinkgoWriter` output is only streamed when
> Ginkgo is verbose, and `go test -v` keeps the binary's stdout unbuffered.

## Observed output

**`ordered/` — repeated spec is last (BUG):**

```
[step 01] BeforeAll
[step 02] It #1
[step 03] It #2
[step 04] It #3   (repetition 1)
[step 05] AfterAll   <-- fires here already
[step 06] It #3   (repetition 2)
[step 07] AfterAll
 ...                (It #3 + AfterAll interleaved, 10x each)
[step 23] AfterAll
```

**`reordered/` — repeated spec is first (expected):**

```
[step 01] BeforeAll
[step 02..11] It #1  (10 repetitions, no AfterAll between)
[step 12] It #2
[step 13] It #3
[step 14] AfterAll   <-- once, at the end
```

## Environment

- Ginkgo `v2.32.0`, Gomega `v1.42.1` (see `go.mod`)
- `go 1.26`
