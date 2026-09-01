# ACID-Compliant Relational Database Engine 

---

## What this project is

A third-semester academic project to design and build a **relational database management system from scratch**, implemented in **Go**. The goal is not just to produce a working system, but to genuinely understand how the core components of a DBMS come together — storage, indexing, transactions, and query processing — by building each one rather than using an existing engine.

**Core requirements:**
- Full **ACID compliance** (Atomicity, Consistency, Isolation, Durability)
- Ability to create relations (tables) via SQL
- Support basic SQL commands (`CREATE TABLE`, `INSERT`, `SELECT`, `UPDATE`, `DELETE`)
- **Disk-based persistence** (not just in-memory) — a real storage engine with paging
- Multi-client access over a **network protocol** (not just single-process/single-user)

**Highlighted components** (the two things the project is meant to showcase, per explicit agreement): **B+Tree indexing** and **ACID transaction guarantees** (WAL, recovery, concurrency control).

**Explicitly optional / stretch goals:** Sharding (may be dropped entirely if time doesn't allow), MVCC (as an alternative to lock-based concurrency control), joins/aggregates/subqueries in SQL.

**Timeline:** ~10-11 months total, including learning the concepts while implementing (not a from-scratch expert building this — genuinely new to DB internals, with some prior conceptual familiarity but not implementation-level readiness).

---

## Proposed project title

Formal/proposal-style options discussed:
- *"Design and Implementation of an ACID-Compliant Relational Database Management System with B+Tree Indexing"*
- *"A From-Scratch Relational Database Engine: Storage, Indexing, and Transactional Consistency"*
- *"Building a Disk-Based Relational DBMS in Go: Buffer Management, B+Tree Indexing, and ACID Transaction Guarantees"*

Recommendation: use one of the above for the formal title, optionally paired with a short internal project name for the repo/README (e.g., a one-word codename), following the convention of systems projects like SQLite/BoltDB.

---

## Architecture: Layered Design (agreed structure)

The system is organized into six layers, built bottom-up, where each layer depends only on the layer(s) below it:

1. **Disk / Storage Layer** — Disk Manager, page format (slotted pages), Buffer Pool (page cache with eviction policy, pin/unpin)
2. **Data Layer** — Record/tuple serialization, System Catalog (metadata), Table Heap (row storage/scan/insert/delete)
3. **Indexing Layer** — B+Tree (page-backed, not in-memory), Index Manager
4. **Transaction & Concurrency Layer** — Write-Ahead Log (WAL), Recovery Manager, Lock Manager (2PL), Transaction Manager (`BEGIN`/`COMMIT`/`ROLLBACK`) — this layer is cross-cutting, governing access to Layers 1–3 rather than sitting cleanly "on top"
5. **Query Processing Layer** — SQL Parser (text → AST), Query Planner/Executor (AST → execution plan → iterator-based execution)
6. **Network / Client Interface Layer** — TCP server (goroutine-per-connection in Go), wire protocol (line-based/text initially), session management (per-connection transaction state)

---

## Build order and time estimates (learning-adjusted)

Agreed sequential build order, with realistic estimates accounting for learning the concepts *while* implementing them (not just coding time for someone already expert):

| Phase | Component | Learning-adjusted estimate | Cumulative |
|---|---|---|---|
| 1 | Storage foundation (disk manager, pages, buffer pool) | 9–10 wks | ~9–10 wks |
| 2 | Data layer (records, catalog, table heap) | 5–6 wks | ~14–16 wks |
| 3 | SQL parser + executor | 6–7 wks | ~20–23 wks |
| 4 | Network layer (TCP server, protocol, sessions) | 3–4 wks | ~23–27 wks |
| 5 | B+Tree indexing | 5–7 wks (or deferred as stretch goal) | ~28–34 wks |
| 6 | WAL, recovery, locking, transaction manager | 13–16 wks | ~41–50 wks |
| 7 | Buffer / stretch goals (more SQL, MVCC, sharding) | remaining time | fills out to ~43–48 wks (10–11 months) |

**Key agreed adjustment:** the network layer was moved earlier (right after Phase 3, before indexing) rather than left to "polish" — multi-client access is what actually exercises concurrency control meaningfully, so building it early turns the transaction/locking layer into something testable against real concurrent load rather than just unit tests.

**Key risk areas identified** (where the 1.5–2x learning-time multiplier is concentrated): Buffer Pool/concurrency (Phase 1), B+Tree implementation against page-backed storage (Phase 5), and WAL/Recovery (Phase 6) — this last one is generally the most underestimated component in student DB projects.

---

## Milestones agreed

- **Milestone 1 (~Month 5–5.5):** Single-user relational database with disk persistence and basic SQL support (`CREATE TABLE`, `INSERT`, `SELECT`) — reached at the end of Phase 3, before the network layer or ACID guarantees exist. This is the "basic working prototype" checkpoint.
- **Milestone 2 (~Month 8–8.5):** Full ACID-compliant, multi-client SQL database (after Phase 6) — the core deliverable matching the project's highlighted components.
- **Remaining ~2–3 months:** Buffer/safety margin plus optional stretch goals.

**Scope-cutting agreement:** if time runs short, indexing (B+Tree) is the flex point — the project can ship as a complete, ACID-compliant DBMS using sequential scan only, with indexing added afterward if time remains, rather than compressing the ACID/recovery work (which is non-negotiable as a core deliverable).

---

## Resources agreed as most useful

**Courses:**
- CMU 15-445/645 Database Systems (lecture videos + BusTub reference codebase) — recommended as the primary resource for the indexing and ACID material specifically, watched phase-by-phase rather than as a full course upfront.

**Books:**
- *Database Internals* (Alex Petrov) — implementation-focused, best paired with the project's actual build phases
- *Database System Concepts* (Silberschatz, Korth, Sudarshan) — theoretical grounding, CMU's own course textbook
- *Designing Data-Intensive Applications* (Kleppmann) — big-picture understanding of how components relate

**Hands-on / build-along (closest analogs to a "Crafting Interpreters"-style guide, though none match its exact completeness):**
- **build-your-own.org/database** — already in use; the closest existing analog to Crafting Interpreters for databases
- *Let's Build a Simple Database* (Connor Stack / CoreDB blog series) — similar incremental, every-line-shown teaching style, though narrower in scope (no full ACID)
- SQLite's own file format / architecture documentation
- BoltDB / bbolt (Go) — read only *after* attempting your own B+Tree, as a comparison point
- Badger (Go, LSM-based) — useful contrast case during the indexing phase

**Papers (read just-in-time, at the relevant phase):**
- "ARIES: A Transaction Recovery Method" (Mohan et al.) — right before Phase 6
- "Architecture of a Database System" (Hellerstein, Stonebraker, Hamilton) — read once early for the big picture, and again near the end

**Agreed learning approach:** just-in-time learning tied to each build phase, rather than studying all concepts upfront — keeps learning time inside the phase estimates rather than stacking as a separate block before coding starts.
