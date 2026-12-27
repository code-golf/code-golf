# Repository instructions

## Dockerfile formatting

Preserve intentional alignment within each block. When replacing an aligned
block, carry its formatting over to the replacement.

- In a block of related shell-form `COPY` or `ADD` instructions, pad between
  the source and destination so the destination paths start in the same column.
  If an instruction spans several lines, indent additional sources under the
  first source and align the continuation backslashes with the destination
  column, including the destination after the final source.
- In multiline `RUN` instructions, keep the existing indentation of options,
  arguments, and shell operators such as `&&`. Where continuation backslashes
  are aligned, keep them in the same column.
- Match the block's existing columns when adding or changing lines. If a
  longer argument no longer fits, move the affected column just far enough to
  fit it and re-pad only that block. Leave unrelated whitespace alone; there is
  no fixed column across blocks or files.

For example, changing the stage name or adding a copy should not remove the
destination alignment:

```dockerfile
COPY --from=builder /lean-*-linux* /usr/local/lean/
COPY --from=builder /usr/bin/lean  /usr/bin/
COPY --from=builder /runtime/      /
```
