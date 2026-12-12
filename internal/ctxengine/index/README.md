# Index schema v2

Forge stores symbol definitions, reference sites and resolved edges alongside
M1 chunks and FTS5. Retrieval still uses M1. The graph currently links direct
calls between top-level functions in the same Go directory and package.
Python and Go symbols retain their lexical IDs. Imports, receiver resolution,
Python references and build-specific package selection remain future work.

## Upgrade and recovery

Opening a v1 cache adds the graph tables and marks nonbinary files for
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
