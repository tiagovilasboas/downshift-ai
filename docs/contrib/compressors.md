# Adding Compressors

When a new output compressor is worth adding, and how to try it. The steps to write one are in
[Adding a New Compressor](../../CONTRIBUTING.md#adding-a-new-compressor).

## When to Add

Add a compressor when:
- A command produces verbose, repetitive output
- The essential information can be summarized concisely
- `downshift learning suggestions` shows it as a candidate

## Testing Locally

```bash
# Build with your changes
make build

# Test compression of a clean run (without --exit 0 the text comes back unchanged)
./downshift context compress --exit 0 < your-output.txt
```
