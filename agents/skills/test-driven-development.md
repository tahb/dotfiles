---
name: test-driven-development
description: Use when implementing any feature or bugfix, before writing implementation code
---

# Test-Driven Development (TDD)

Write the test first, watch it fail, then write the minimum code to pass. A test you never
saw fail may not test the thing you think it does.

## When to use

New features, bug fixes, refactors and behaviour changes. For a bug, first write a test that
reproduces it; that test proves the fix and guards against regression.

Skip for throwaway prototypes, generated code and config files, after checking with your
human partner.

If production code already exists before its test, delete it and re-implement from the
test. Keeping it "as reference" lets it shape the test, which defeats the point.

## Red, green, refactor

### RED: one failing test

Write one test for one behaviour, with a name that describes it and real code rather than
mocks where possible.

```go
func TestRetry_SucceedsOnThirdAttempt(t *testing.T) {
	attempts := 0
	op := func() (string, error) {
		attempts++
		if attempts < 3 {
			return "", errors.New("fail")
		}
		return "ok", nil
	}

	got, err := Retry(t.Context(), op)

	require.NoError(t, err)
	require.Equal(t, "ok", got)
	require.Equal(t, 3, attempts)
}
```

A vague name (`TestRetryWorks`) or a test that only asserts mock call counts checks the
mock, not the code.

Run it and confirm it fails because the feature is missing, not because of a compile error
or typo. If it passes, it covers existing behaviour: fix the test. If it errors, fix the
error and re-run until it fails for the right reason.

### GREEN: minimum code

Write the simplest code that passes. Adding options, backoff or other unrequested features
here is speculative and untested.

```go
func Retry[T any](ctx context.Context, op func() (T, error)) (T, error) {
	var zero T
	var err error
	for range 3 {
		var v T
		if v, err = op(); err == nil {
			return v, nil
		}
	}
	return zero, err
}
```

Re-run: the test passes, other tests still pass, and the output has no warnings. If a test
fails, fix the code, not the test.

### REFACTOR

Only once green: remove duplication, improve names, extract helpers. Keep tests green and
add no behaviour.

## Good tests

- **One behaviour.** An "and" in the name means split it.
- **Clear name.** It says what should happen, so a failure reads as a spec.
- **Real code.** Mock only what you can't run, and assert behaviour, not mock calls. Don't
  add test-only methods to production types.

## Before calling it done

- Every new function has a test that you watched fail for the expected reason.
- Each test got only the minimum code needed.
- All tests pass with clean output.
- Edge cases and error paths are covered.

If you can't tick all of these, go back to the first test you skipped.

## When stuck

| Problem | Try |
|---|---|
| Don't know how to test it | Write the API you wish existed, then the assertion. Ask your human partner. |
| Test is too complicated | The design is too complicated. Simplify the interface. |
| Must mock everything | Code is too coupled. Inject dependencies. |
| Test setup is huge | Extract helpers. If still huge, simplify the design. |
