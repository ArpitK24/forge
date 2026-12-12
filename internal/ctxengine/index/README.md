# Index schema v3

Forge stores symbol definitions, reference sites and resolved edges alongside
M1 chunks and FTS5. Runtime retrieval still uses M1.

## Relationship extraction

- Go uses the standard parser and chunk identities. Direct function calls
  stay in their directory and package. Typed receivers distinguish methods
  with the same name. Imported selectors use the root go.mod module path
  and exported names. Explicit aliases are supported. Unaliased imports
  assume the directory basename. Nested modules, build tags, workspace
  replacements and type inference across assignments are outside this pass.
- Python uses the existing pure-Go lexer to mask strings and comments.
  Module keys follow repository paths, including package initializers.
  Supported forms include simple absolute and relative imports, aliases,
  direct calls and returned imported symbols. This is a conservative scanner,
  not a Python parser. Unsupported signatures, wildcard imports and complex
  local scopes may suppress links. Syntax checking is limited to recognized
  headers, strings and balanced delimiters.
- An imports edge records a use of an imported symbol at its use site.
  Calls and references retain separate kinds. Unused imports create no
  edges. No interface implementations or dynamic receiver targets are
  inferred from method names alone.
- ResolutionCoverage reports resolved and total recorded sites by language
  and kind. Skipped syntax is outside the denominator. GraphSnapshot keeps
  the original file-qualified IDs and one-based source locations.

## Upgrade and recovery

Opening a v1 or v2 cache creates fresh graph tables and marks nonbinary files for
backfill in a single transaction. The next full Sync reads those files once.
When the hash matches, the writer attaches definitions to existing chunks,
preserving row IDs and BM25 ties. GraphSnapshot returns ErrGraphPending
until all pending files have been processed or removed. Existing lexical
reads remain available. A failed write leaves the previous epoch intact.
Retry Sync or Refresh with a fresh source snapshot after a transient failure
or ErrStaleGeneration.

## Incremental updates

A lookup key identifies a possible target independently of its current file.
The writer records affected keys before deletion and after insertion. It
resolves references after the entire batch, including references from
unchanged callers. Zero or multiple matching definitions leave a reference
unresolved. Cascading deletes remove stale edges without losing inbound
reference sites. The epoch, chunks, FTS rows and graph commit together.

GraphSnapshot returns directed edges with source locations and an epoch.
Callers combining separate lexical and graph reads must check that the
epoch stayed the same. Future extractor changes must invalidate affected
cached facts, including files whose source hashes have not changed.
